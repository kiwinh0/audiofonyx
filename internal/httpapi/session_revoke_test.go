package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestRevokeIndividualBrowserSession(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	handler := New(opts)
	create := func(name, role string) auth.User {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, name, "fixture-strong-password", role)
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	browser := func(user auth.User) string {
		t.Helper()
		value, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	admin := create("session-admin", auth.RoleAdmin)
	member := create("session-member", auth.RoleListener)
	current, remote, sibling, foreign := browser(admin), browser(admin), browser(admin), browser(member)
	const route = "/api/v1/auth/sessions"
	call := func(method, path, cookie, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
		}
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, r)
		if out.Code != want {
			t.Fatalf("%s %s: %d != %d, %s", method, path, out.Code, want, out.Body)
		}
		return out
	}
	list := func(cookie string) []auth.BrowserSession {
		t.Helper()
		out := call("GET", route, cookie, "", 200)
		var result struct {
			Sessions []auth.BrowserSession `json:"sessions"`
		}
		if err := json.Unmarshal(out.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Sessions
	}
	getID := func(cookie string) string {
		t.Helper()
		for _, s := range list(cookie) {
			if s.Current {
				return s.ID
			}
		}
		t.Fatal("no current session")
		return ""
	}
	currentID, remoteID, siblingID, foreignID := getID(current), getID(remote), getID(sibling), getID(foreign)
	if currentID == remoteID || remoteID == siblingID || currentID == foreignID || currentID == "" {
		t.Fatal("sessions should have distinct IDs")
	}
	tok, _, err := opts.Auth.CreateAPIToken(ctx, admin.ID, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	call("DELETE", route+"/"+remoteID, "", "", 401)
	call("DELETE", route+"/"+remoteID, "", tok, 401)
	call("DELETE", route+"/"+remoteID, foreign, tok, 401)
	out := call("DELETE", route+"/"+currentID, current, "", 400)
	if !strings.Contains(out.Body.String(), "cannot_revoke_current") {
		t.Fatalf("wrong current guard: %s", out.Body)
	}
	foreignResult := call("DELETE", route+"/"+foreignID, current, "", 200)
	done := call("DELETE", route+"/"+remoteID, current, "", 200)
	repeat := call("DELETE", route+"/"+remoteID, current, "", 200)
	if foreignResult.Body.String() != done.Body.String() || done.Body.String() != repeat.Body.String() || !strings.Contains(done.Body.String(), `"deleted":true`) {
		t.Fatal("other owners and absent sessions should be indistinguishable")
	}
	call("GET", route, remote, "", 401)
	for _, still := range []string{current, sibling, foreign} {
		call("GET", route, still, "", 200)
	}
	if remaining := list(current); len(remaining) != 2 {
		t.Fatalf("remaining own sessions=%d, want 2", len(remaining))
	}
}
