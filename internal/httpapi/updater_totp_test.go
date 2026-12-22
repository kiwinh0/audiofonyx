package httpapi

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/updater"
)

func TestManagedSchemaUpdateRequiresBrowserReauthenticationWithTOTP(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	const password = "only-a-synthetic-password"
	const target = "v0.1.0-beta.12"
	opts.Auth = auth.NewStore(db.DB)
	key, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	installedDigest := strings.Repeat("a", 64)
	opts.Updater = updater.New(key, "v0.1.0-beta.11", data, true, true).
		WithSchemaMigration(true).WithMigrationIdentity(26, installedDigest)
	if !opts.Updater.Status().CanMigrate {
		t.Skip("requires native Linux outside Docker")
	}
	user, err := opts.Auth.CreateUser(ctx, "synthetic-admin", password, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := opts.Auth.SetTOTPSecret(ctx, user.ID, secret); err != nil {
		t.Fatal(err)
	}
	if err := opts.Auth.EnableTOTP(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	token, _, err := opts.Auth.CreateAPIToken(ctx, user.ID, "synthetic bearer")
	if err != nil {
		t.Fatal(err)
	}

	// The production preflight authenticates the exact tarball before
	// asking the candidate for its digest and installed-schema prefix.
	var compressed bytes.Buffer
	gzipWriter := gzip.NewWriter(&compressed)
	archive := tar.NewWriter(gzipWriter)
	probe := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\n--migration-digest) printf '%%s\\n' '%s';;\nmigration-prefix-digest) test \"$2\" = 26 && printf '%%s\\n' '%s';;\n*) exit 1;;\nesac\n",
		strings.Repeat("b", 64), installedDigest)
	for _, entry := range []struct {
		name, body string
		mode       int64
	}{{"audiofonyx", probe, 0755}, {"LICENSE", "Synthetic test fixture", 0644}} {
		if err := archive.WriteHeader(&tar.Header{Name: entry.name, Mode: entry.mode, Size: int64(len(entry.body)), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write([]byte(entry.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	payload := compressed.Bytes()
	asset := updater.Asset{SHA: fmt.Sprintf("%x", sha256.Sum256(payload)), Size: int64(len(payload))}
	manifest, err := json.Marshal(map[string]any{"schema": 1, "version": target, "channel": "beta", "assets": map[string]updater.Asset{
		"audiofonyx-linux-amd64.tar.gz": asset, "audiofonyx-linux-arm64.tar.gz": asset,
	}})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(data, "updates", target)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{
		"audiofonyx-linux-amd64.tar.gz": payload, "audiofonyx-linux-arm64.tar.gz": payload,
		"audiofonyx-release.json": manifest, "audiofonyx-release.json.sig": ed25519.Sign(private, manifest),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}

	server := httptest.NewServer(New(opts))
	defer server.Close()
	call := func(path, origin string, fields map[string]any, cookie *http.Cookie, bearer string, code int, want string) *http.Response {
		t.Helper()
		encoded, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+path, bytes.NewReader(encoded))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var result json.RawMessage
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != code || !strings.Contains(string(result), want) {
			t.Fatalf("status %d, want %d %q: %s", res.StatusCode, code, want, result)
		}
		return res
	}
	currentCode := func() string {
		t.Helper()
		code, err := auth.TOTPCode(secret, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return code
	}
	login := call("/api/v1/auth/login", server.URL, map[string]any{"username": user.Username, "password": password, "totp_code": currentCode()}, nil, "", 200, "")
	var cookie *http.Cookie
	for _, c := range login.Cookies() {
		if c.Name == sessionCookieName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("login did not return browser session")
	}

	const apply = "/api/v1/settings/updates/apply"
	fields := map[string]any{"version": target, "allow_schema_migration": true, "acknowledge_recovery": true, "password": password}
	call(apply, server.URL, fields, nil, token, 401, "browser_session_required")
	call(apply, "https://unrelated.invalid", fields, cookie, "", 403, "origin_invalid")
	fields["acknowledge_recovery"] = false
	call(apply, server.URL, fields, cookie, "", 409, "updates_migration_unavailable")
	fields["acknowledge_recovery"] = true
	call(apply, server.URL, fields, cookie, "", 401, "totp_required")
	fields["totp_code"] = "not-a-code"
	call(apply, server.URL, fields, cookie, "", 401, "invalid_credentials")
	marker := filepath.Join(data, "updates", "apply-pending.json")
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("rejected attempt created a queue marker: %v", err)
	}
	fields["password"] = "wrong-password"
	fields["totp_code"] = currentCode()
	call(apply, server.URL, fields, cookie, "", 401, "invalid_credentials")
	fields["password"] = password
	fields["totp_code"] = currentCode()
	call(apply, server.URL, fields, cookie, "", 202, target)
	queued, err := os.ReadFile(marker)
	if err != nil || string(queued) != "{\"schema\":2,\"version\":\""+target+"\"}\n" {
		t.Fatalf("invalid queued request: %q, %v", queued, err)
	}
}
