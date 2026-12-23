package updater

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

// published serves signed releases for the given tags. A tag that ends in
// "!wrong" is signed for the other channel.
func published(t *testing.T, current string, tags ...string) *Service {
	t.Helper()
	return publishedPayload(t, current, []byte("synthetic release bytes"), tags...)
}

func publishedPayload(t *testing.T, current string, payload []byte, tags ...string) *Service {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	asset := Asset{SHA: fmt.Sprintf("%x", sha256.Sum256(payload)), Size: int64(len(payload))}
	replies := map[string][]byte{}
	var list []map[string]any
	for _, tag := range tags {
		tag, wrong := strings.CutSuffix(tag, "!wrong")
		channel := map[bool]string{true: "beta", false: "stable"}[strings.Contains(tag, "-beta.") != wrong]
		signed, err := json.Marshal(manifest{Schema: 1, Version: tag, Channel: channel, Assets: map[string]Asset{
			"audiofonyx-linux-amd64.tar.gz": asset, "audiofonyx-linux-arm64.tar.gz": asset,
		}})
		if err != nil {
			t.Fatal(err)
		}
		replies[downloadURL(tag, manifestName)] = signed
		replies[downloadURL(tag, manifestName+".sig")] = ed25519.Sign(key, signed)
		replies[downloadURL(tag, "audiofonyx-linux-amd64.tar.gz")] = payload
		list = append(list, map[string]any{"tag_name": tag, "prerelease": strings.Contains(tag, "-beta."), "body": "notes of " + tag})
	}
	if replies[releaseAPI+"?per_page=50&page=1"], err = json.Marshal(list); err != nil {
		t.Fatal(err)
	}
	s := New(pub, current, t.TempDir(), false, true)
	s.canStage = true
	s.assetName = "audiofonyx-linux-amd64.tar.gz"
	s.client = &http.Client{Transport: roundtrip(func(r *http.Request) (*http.Response, error) {
		data, ok := replies[r.URL.String()]
		if !ok {
			return nil, fmt.Errorf("unexpected official request: %s", r.URL)
		}
		return &http.Response{StatusCode: 200, ContentLength: int64(len(data)), Body: io.NopCloser(bytes.NewReader(data)), Header: make(http.Header)}, nil
	})}
	migrationFixture(s, strings.Repeat("a", 64), "")
	return s.WithStableApply(true)
}

func TestOfferedVersionFollowsTheBetaPreference(t *testing.T) {
	for _, tc := range []struct {
		name, current string
		betas         bool
		tags          []string
		want          string
	}{
		{"beta to the stable that closes it", "v0.1.0-beta.6", true, []string{"v0.1.0-beta.6", "v0.1.0"}, "v0.1.0"},
		{"beta to a newer beta", "v0.1.0-beta.6", true, []string{"v0.1.0-beta.7"}, "v0.1.0-beta.7"},
		{"newest of both", "v0.1.0-beta.6", true, []string{"v0.2.0-beta.1", "v0.1.0"}, "v0.2.0-beta.1"},
		{"beta without betas", "v0.1.0-beta.6", false, []string{"v0.2.0-beta.1", "v0.1.0"}, "v0.1.0"},
		{"beta without betas or stable", "v0.1.0-beta.6", false, []string{"v0.1.0-beta.7"}, ""},
		{"stable to stable", "v0.1.0", false, []string{"v0.2.0-beta.1", "v0.1.1"}, "v0.1.1"},
		{"stable ignores betas", "v0.1.0", false, []string{"v0.2.0-beta.1", "v0.1.0"}, ""},
		{"stable with betas", "v0.1.0", true, []string{"v0.2.0-beta.1", "v0.1.1"}, "v0.2.0-beta.1"},
		{"no way back to an older beta", "v0.1.0", true, []string{"v0.1.0-beta.9", "v0.1.0"}, ""},
		{"numeric order", "v0.9.0", false, []string{"v0.10.0", "v0.9.1"}, "v0.10.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := published(t, tc.current, tc.tags...)
			if err := s.SetBetas(t.Context(), tc.betas); err != nil {
				t.Fatal(err)
			}
			got, err := s.Check(t.Context())
			if tc.want == "" {
				if !errors.Is(err, ErrNotNew) || got.Version != "" {
					t.Fatalf("offered %q: %v", got.Version, err)
				}
				return
			}
			if err != nil || got.Version != tc.want || !got.CanApply || got.LauncherOutdated || got.Betas != tc.betas {
				t.Fatalf("got %+v, want %s: %v", got, tc.want, err)
			}
			staged, err := s.Stage(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			queued, err := s.ScheduleApply(t.Context(), staged.Version)
			if err != nil || queued.QueuedVersion != tc.want || s.Status().QueuedVersion != tc.want {
				t.Fatalf("queue: %+v %v", queued, err)
			}
		})
	}
}

func TestTagAndPrereleaseMarkMustAgree(t *testing.T) {
	s := published(t, "v0.1.0-beta.1")
	s.client = &http.Client{Transport: roundtrip(func(*http.Request) (*http.Response, error) {
		body := `[{"tag_name":"v0.3.0","prerelease":true},{"tag_name":"v0.2.0-beta.1","prerelease":false},{"tag_name":"v0.4.0","draft":true},{"tag_name":"v0.5.0-rc.1","prerelease":true},{"tag_name":"v0.6.0+x","prerelease":false}]`
		return &http.Response{StatusCode: 200, ContentLength: -1, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	if got, err := s.Check(t.Context()); !errors.Is(err, ErrNotNew) {
		t.Fatalf("offered %+v: %v", got, err)
	}
}

func TestManifestOfTheOtherChannelIsRejected(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.2.0-beta.1"} {
		s := published(t, "v0.1.0-beta.1", tag+"!wrong")
		if got, err := s.Stage(t.Context()); err == nil || errors.Is(err, ErrNotNew) || got.Version != "" {
			t.Fatalf("%s: accepted %+v %v", tag, got, err)
		}
	}
}

func TestOldLauncherIsToldBeforeAStable(t *testing.T) {
	s := published(t, "v0.1.0-beta.6", "v0.1.0")
	if _, err := s.Stage(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.WithStableApply(false)
	got, err := s.Check(t.Context())
	if err != nil || got.Version != "v0.1.0" || !got.LauncherOutdated || got.CanStage || got.CanApply || got.CanMigrate {
		t.Fatalf("check: %+v %v", got, err)
	}
	if _, err := s.Stage(t.Context()); !errors.Is(err, ErrLauncherOutdated) {
		t.Fatalf("stage: %v", err)
	}
	if _, err := s.ScheduleApply(t.Context(), "v0.1.0"); !errors.Is(err, ErrLauncherOutdated) {
		t.Fatalf("apply: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.dataDir, "updates", pendingApplyMarker)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("queued a request that the launcher would drop")
	}
	// Betas keep working with that launcher.
	s = published(t, "v0.1.0-beta.6", "v0.1.0-beta.7").WithStableApply(false)
	if got, err := s.Check(t.Context()); err != nil || !got.CanApply || got.LauncherOutdated {
		t.Fatalf("beta: %+v %v", got, err)
	}
}

func TestPreparedBetaCannotBeAppliedAfterTurningBetasOff(t *testing.T) {
	s := published(t, "v0.1.0-beta.6", "v0.1.0-beta.7")
	if _, err := s.Stage(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := s.SetBetas(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScheduleApply(t.Context(), "v0.1.0-beta.7"); !errors.Is(err, ErrInvalidApplyVersion) {
		t.Fatal(err)
	}
}

func TestBetaPreferenceStartsFromTheInstalledVersionAndIsKept(t *testing.T) {
	ctx := t.Context()
	open := func() *settings.Store {
		db, err := database.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return settings.New(db.DB)
	}
	start := func(store *settings.Store, version string) *Service {
		s := New(nil, version, "", false, false)
		if err := s.UseSettings(ctx, store); err != nil {
			t.Fatal(err)
		}
		return s
	}
	tester := open()
	if !start(tester, "v0.1.0-beta.6").Status().Betas {
		t.Fatal("a beta installation lost its betas")
	}
	if !start(tester, "v0.1.0").Status().Betas {
		t.Fatal("taking a stable turned betas off")
	}
	if err := start(tester, "v0.1.0").SetBetas(ctx, false); err != nil {
		t.Fatal(err)
	}
	if start(tester, "v0.2.0-beta.1").Status().Betas {
		t.Fatal("the saved choice was not kept")
	}
	if start(open(), "v0.1.0").Status().Betas {
		t.Fatal("a stable installation started with betas")
	}
	unversioned := open()
	if start(unversioned, "dev").Status().Betas {
		t.Fatal("a development build started with betas")
	}
	if _, saved, err := unversioned.Get(ctx, betasSetting); err != nil || saved {
		t.Fatalf("a development build saved a preference: %v", err)
	}
}

func TestCheckTellsTheNotesOfTheVersionOnOffer(t *testing.T) {
	s := published(t, "v0.1.0", "v0.2.0", "v0.3.0", "v0.2.5")
	if out, err := s.Check(t.Context()); err != nil || out.Version != "v0.3.0" || out.Notes != "notes of v0.3.0" {
		t.Fatalf("check = %+v, %v", out, err)
	}
	s = published(t, "v0.1.0", "v0.2.0!wrong")
	if out, err := s.Check(t.Context()); !errors.Is(err, ErrUntrusted) || out.Notes != "" {
		t.Fatalf("untrusted = %+v, %v", out, err)
	}
}

func TestStageSaysWhatItIsDoing(t *testing.T) {
	s := published(t, "v0.1.0", "v0.2.0")
	next, steps := s.client.Transport, []string{}
	s.client.Transport = roundtrip(func(r *http.Request) (*http.Response, error) {
		if step := s.Status().Step; len(steps) == 0 || steps[len(steps)-1] != step {
			steps = append(steps, step)
		}
		return next.RoundTrip(r)
	})
	out, err := s.Stage(t.Context())
	if err != nil || out.Step != "" || s.Status().Step != "" {
		t.Fatalf("stage = %+v, %v, left %q", out, err, s.Status().Step)
	}
	if strings.Join(steps, " ") != stepSignature+" "+stepDownload {
		t.Fatalf("steps = %v", steps)
	}
}
