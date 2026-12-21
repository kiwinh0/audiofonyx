package updater

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundtrip func(*http.Request) (*http.Response, error)

func (f roundtrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fixture(t *testing.T, tamperManifest, tamperAsset bool) (*Service, map[string][]byte) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("synthetic release bytes")
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	tag := "v0.1.0-beta.12"
	asset := Asset{SHA: hash, Size: int64(len(payload))}
	signed, err := json.Marshal(manifest{Schema: 1, Version: tag, Channel: "beta", Assets: map[string]Asset{
		"audiofonyx-linux-amd64.tar.gz": asset, "audiofonyx-linux-arm64.tar.gz": asset,
	}})
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(key, signed)
	if tamperManifest {
		signed = append(signed, ' ')
	}
	if tamperAsset {
		payload[0] = 'X'
	}
	replies := map[string][]byte{
		releaseAPI + "?per_page=50&page=1": []byte(`[{"tag_name":"v0.1.0-beta.2","prerelease":true},{"tag_name":"v0.1.0-beta.12","prerelease":true},{"tag_name":"v0.2.0-beta.1","prerelease":true,"draft":true},{"tag_name":"v0.3.0","prerelease":false},{"tag_name":"v0.1.0-beta.99","prerelease":false}]`),
		downloadURL(tag, manifestName):     signed, downloadURL(tag, manifestName+".sig"): sig,
		downloadURL(tag, "audiofonyx-linux-amd64.tar.gz"): payload,
	}
	s := New(pub, "v0.1.0-beta.1", t.TempDir(), false, false)
	s.canStage = true
	s.assetName = "audiofonyx-linux-amd64.tar.gz"
	s.client = &http.Client{Transport: roundtrip(func(r *http.Request) (*http.Response, error) {
		data, ok := replies[r.URL.String()]
		if !ok {
			t.Fatalf("unexpected official request: %s", r.URL)
		}
		return &http.Response{StatusCode: 200, ContentLength: int64(len(data)), Body: io.NopCloser(bytes.NewReader(data)), Header: make(http.Header)}, nil
	})}
	return s, replies
}
func TestVerifyAndStageAuthenticBeta(t *testing.T) {
	s, replies := fixture(t, false, false)
	checked, err := s.Check(t.Context())
	if err != nil || checked.Version != "v0.1.0-beta.12" || checked.StagedFile != "" {
		t.Fatalf("check: %+v %v", checked, err)
	}
	if _, err := os.Stat(filepath.Join(s.dataDir, "updates")); !os.IsNotExist(err) {
		t.Fatal("check made changes to disk")
	}
	staged, err := s.Stage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if staged.StagedFile != "v0.1.0-beta.12/audiofonyx-linux-amd64.tar.gz" {
		t.Fatal(staged.StagedFile)
	}
	for _, name := range []string{manifestName, manifestName + ".sig", s.assetName} {
		data, err := os.ReadFile(filepath.Join(s.dataDir, "updates", staged.Version, name))
		if err != nil || !bytes.Equal(data, replies[downloadURL(staged.Version, name)]) {
			t.Fatalf("staging handoff %s: %v", name, err)
		}
	}
}
func TestVerificationAndAssetFailuresDoNotPublish(t *testing.T) {
	for _, tc := range []struct {
		name            string
		manifest, asset bool
	}{{"manifest", true, false}, {"asset", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fixture(t, tc.manifest, tc.asset)
			if _, err := s.Stage(t.Context()); err == nil {
				t.Fatal("stage accepted invalid data")
			}
			entries, err := os.ReadDir(filepath.Join(s.dataDir, "updates"))
			if !os.IsNotExist(err) && (err != nil || len(entries) != 0) {
				t.Fatalf("stage leaked files: %v %v", entries, err)
			}
		})
	}
}
func TestNoDowngradeNoStagingInNoticeMode(t *testing.T) {
	s, _ := fixture(t, false, false)
	s.canStage = false
	if _, err := s.Stage(t.Context()); err != ErrStageUnavailable {
		t.Fatal(err)
	}
	s.current = "v0.1.0"
	if _, err := s.Check(t.Context()); err != ErrNotNew {
		t.Fatal(err)
	}
	if strings.Contains(s.Status().URL, "http") {
		t.Fatal("unchecked release link")
	}
}

func TestExistingStagingIsRecheckedBeforeReportingReady(t *testing.T) {
	s, _ := fixture(t, false, false)
	first, err := s.Stage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Stage(t.Context())
	if err != nil || second.StagedFile != first.StagedFile {
		t.Fatalf("reuse validated staging: %+v %v", second, err)
	}
	path := filepath.Join(s.dataDir, "updates", first.StagedFile)
	if err := os.WriteFile(path, []byte("synthetic release byteX"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := s.Stage(t.Context())
	if err == nil || out.StagedFile != "" {
		t.Fatalf("stale staged data reported as prepared: %+v %v", out, err)
	}
}

func TestWorkflowBetaBuildRange(t *testing.T) {
	for _, tag := range []string{"v0.1.0-beta.0", "v0.1.0-beta.01", "v0.1.0-beta.1000000000"} {
		if _, ok := parseVersion(tag); ok {
			t.Fatalf("unsupported workflow tag accepted: %s", tag)
		}
	}
	if _, ok := parseVersion("v0.1.0-beta.999999999"); !ok {
		t.Fatal("highest supported beta build was rejected")
	}
}
