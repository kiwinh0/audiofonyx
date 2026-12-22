package httpapi

import (
	"crypto/md5" // Wire compatibility with legacy Subsonic token auth.
	"encoding/hex"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/playback"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

func TestRevocableOpenSubsonicDeviceUsesVerifiedAccountAndKeepsLegacySeparate(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	opts.Playback = playback.New()
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "key"))
	if err != nil {
		t.Fatal(err)
	}
	opts.SubsonicCredentials = subsonic.NewCredentialStore(settings.New(db.DB), keyring).WithAccountDB(db.DB)
	opts.Subsonic = subsonic.NewHandler(opts.Library, opts.SubsonicCredentials, "test", nil, opts.Playback)
	if err := opts.SubsonicCredentials.Set(ctx, "legacy", "legacy-fixture-password"); err != nil {
		t.Fatal(err)
	}
	a := personalFixtureSession(t, opts.Auth, "compat-owner", auth.RoleListener)
	b := personalFixtureSession(t, opts.Auth, "compat-other", auth.RoleAdmin)
	handler := New(opts)
	const prefix = "/api/v1/auth/subsonic-credentials"
	call := func(cookie, method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return personalFixtureCall(t, handler, cookie, method, prefix+path, body, want)
	}
	type issued struct {
		Row      subsonic.DeviceCredential `json:"credential"`
		Password string                    `json:"password"`
	}
	create := func(cookie string) issued {
		t.Helper()
		w := call(cookie, "POST", "", `{"label":"QA player","password":"synthetic-strong-password"}`, 201)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("one-time credential response can be cached")
		}
		result := decodePersonalFixture[issued](t, w)
		if len(result.Password) < 40 || result.Row.Username == "" || result.Password == "synthetic-strong-password" {
			t.Fatal("protocol credential is not independent")
		}
		return result
	}
	call(a, "POST", "", `{"label":"Player","password":"wrong-fixture-password"}`, 401)
	first, second := create(a), create(b)
	if first.Password == second.Password || first.Row.Username == second.Row.Username {
		t.Fatal("device identifiers not unique")
	}
	var encrypted string
	if err := db.QueryRowContext(ctx, `SELECT encrypted_password FROM subsonic_device_credentials WHERE id=?`, first.Row.ID).Scan(&encrypted); err != nil || encrypted == "" || encrypted == first.Password {
		t.Fatal("device credential not encrypted at rest")
	}
	if w := call(a, "GET", "", "", 200); strings.Contains(w.Body.String(), first.Password) || strings.Contains(w.Body.String(), second.Row.Username) {
		t.Fatal("device list exposed credentials or foreign rows")
	}
	call(b, "DELETE", "/"+first.Row.ID, "", 404)
	wire := func(user, password, route string, salted bool, extra ...string) map[string]any {
		t.Helper()
		values := url.Values{"u": {user}, "v": {"1.16.1"}, "c": {"fixture"}, "f": {"json"}}
		if salted {
			const salt = "fixture-salt"
			hash := md5.Sum([]byte(password + salt))
			values.Set("t", hex.EncodeToString(hash[:]))
			values.Set("s", salt)
		} else {
			values.Set("p", password)
		}
		for i := 0; i < len(extra); i += 2 {
			values.Add(extra[i], extra[i+1])
		}
		w := personalFixtureCall(t, handler, "", "GET", "/rest/"+route+".view?"+values.Encode(), "", 200)
		return decodePersonalFixture[map[string]map[string]any](t, w)["subsonic-response"]
	}
	wantStatus := func(result map[string]any, status string) {
		t.Helper()
		if result["status"] != status {
			t.Fatalf("unexpected protocol response status for fixture: %v", result["status"])
		}
	}
	wantStatus(wire(first.Row.Username, first.Password, "ping", true), "ok")
	wantStatus(wire(second.Row.Username, second.Password, "ping", false), "ok")
	wantStatus(wire(first.Row.Username, second.Password, "ping", true), "failed")
	wantStatus(wire("legacy", "legacy-fixture-password", "ping", true), "ok")
	wantStatus(wire(second.Row.Username, second.Password, "startScan", false), "failed")
	wantStatus(wire(first.Row.Username, first.Password, "savePlayQueue", true, "id", "fixture-a", "current", "fixture-a", "position", "1234"), "ok")
	queue := func(user, password string) map[string]any {
		t.Helper()
		response := wire(user, password, "getPlayQueue", true)
		wantStatus(response, "ok")
		return response["playQueue"].(map[string]any)
	}
	if got := queue(first.Row.Username, first.Password); got["current"] != "fixture-a" || got["position"] != float64(1234) {
		t.Fatalf("device queue incorrect: %v", got)
	}
	if got := queue(second.Row.Username, second.Password); got["current"] != "" {
		t.Fatal("foreign queue leaked")
	}
	if got := queue("legacy", "legacy-fixture-password"); got["current"] != "" {
		t.Fatal("native device queue leaked to legacy slot")
	}
	if got := decodePersonalFixture[playback.State](t, personalFixtureCall(t, handler, a, "GET", "/api/v1/playback/queue", "", 200)); got.CurrentID != "" {
		t.Fatal("device queue changed native default")
	}
	call(a, "DELETE", "/"+first.Row.ID, "", 200)
	wantStatus(wire(first.Row.Username, first.Password, "ping", true), "failed")
	wantStatus(wire(second.Row.Username, second.Password, "ping", true), "ok")
	wantStatus(wire("legacy", "legacy-fixture-password", "ping", true), "ok")
}
