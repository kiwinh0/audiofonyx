package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestScopedMediaTokensPreserveLegacyUseButNotManagement(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	admin := personalFixtureSession(t, opts.Auth, "device-admin", auth.RoleAdmin)
	member := personalFixtureSession(t, opts.Auth, "device-member", auth.RoleListener)
	handler := New(opts)
	const path = "/api/v1/auth/tokens"
	type issued struct {
		Token string        `json:"token"`
		Info  auth.APIToken `json:"token_info"`
	}
	browser := func(cookie, method, suffix, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return personalFixtureCall(t, handler, cookie, method, path+suffix, body, want)
	}
	withToken := func(token, method, route, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+route, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: %d != %d: %s", method, route, w.Code, want, w.Body)
		}
		return w
	}
	browser(admin, "POST", "", `{"label":"No reauthentication"}`, 401)
	browser(admin, "POST", "", `{"label":"No legacy reauthentication","scope":"legacy"}`, 401)
	legacy := decodePersonalFixture[issued](t, browser(admin, "POST", "", `{"label":"Legacy fixture","scope":"legacy","password":"synthetic-strong-password"}`, 201))
	if legacy.Info.Scope != auth.TokenScopeLegacy || legacy.Info.ExpiresAt != nil {
		t.Fatal("legacy creation changed")
	}
	mediaBody := `{"label":"Scoped fixture","password":"synthetic-strong-password","expires_in_days":1}`
	media := decodePersonalFixture[issued](t, browser(admin, "POST", "", mediaBody, 201))
	if media.Info.Scope != auth.TokenScopeMedia || media.Info.ExpiresAt == nil || !media.Info.ExpiresAt.After(time.Now()) {
		t.Fatal("missing or expired media scope")
	}
	browser(admin, "POST", "", `{"label":"Bad fixture","scope":"media","password":"incorrect-synthetic-password"}`, 401)
	withToken(legacy.Token, "GET", "/users", "", 200)
	withToken(legacy.Token, "POST", "/auth/tokens", `{"label":"No credential chaining"}`, 401)
	withToken(legacy.Token, "GET", "/auth/tokens", "", 401)
	withToken(legacy.Token, "DELETE", "/auth/tokens/"+media.Info.ID, "", 401)
	withToken(media.Token, "GET", "/library/tracks", "", 200)
	withToken(media.Token, "GET", "/library/starred", "", 200)
	withToken(media.Token, "POST", "/playback/queue", `{"device_id":"test","track_ids":["some-track"],"current_id":"some-track"}`, 200)
	withToken(media.Token, "POST", "/playlists", `{"name":"Private fixture"}`, 201)
	withToken(media.Token, "GET", "/users", "", 403)
	withToken(media.Token, "POST", "/library/scan", "", 403)
	withToken(media.Token, "POST", "/auth/tokens", mediaBody, 403)
	withToken(media.Token, "POST", "/settings/updates/apply", "", 403)
	browser(member, "DELETE", "/"+media.Info.ID, "", 404)
	if _, err := db.ExecContext(t.Context(), `UPDATE api_tokens SET expires_at=? WHERE id=?`, time.Now().UTC().Add(-1*time.Hour).Format(time.RFC3339Nano), media.Info.ID); err != nil {
		t.Fatal(err)
	}
	withToken(media.Token, "GET", "/library/tracks", "", 401)
	newMedia := decodePersonalFixture[issued](t, browser(admin, "POST", "", mediaBody, 201))
	browser(admin, "DELETE", "/"+newMedia.Info.ID, "", 200)
	withToken(newMedia.Token, "GET", "/library/tracks", "", 401)
	withToken(legacy.Token, "GET", "/library/tracks", "", 200)
}
