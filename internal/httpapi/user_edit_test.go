package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestAdminUserEditAndDelete(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	handler := New(opts)
	call := func(method, id, body, session string, status int, code string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/users/"+id, strings.NewReader(body))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s got %d: %s", method, id, res.Code, res.Body)
		}
		if code != "" {
			var envelope struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil || envelope.Error.Code != code {
				t.Fatalf("want %s, got %s (%v)", code, res.Body, err)
			}
		}
		return res
	}
	call("PUT", "missing", `{"username":"fixture"}`, "", 401, "unauthenticated")
	call("DELETE", "missing", "", "", 401, "unauthenticated")
	create := func(name, role string) (auth.User, string) {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, name, "fixture-password-123", role)
		if err != nil {
			t.Fatal(err)
		}
		session, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return user, session
	}
	admin, adminSession := create("fixture-admin", auth.RoleAdmin)
	listener, listenSession := create("fixture-listener", auth.RoleListener)
	apiToken, _, err := opts.Auth.CreateAPIToken(ctx, listener.ID, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	call("PUT", listener.ID, `{"role":"admin"}`, "", 401, "unauthenticated")
	call("PUT", listener.ID, `{"role":"admin"}`, listenSession, 403, "forbidden")
	call("PUT", admin.ID, `{"role":"listener"}`, adminSession, 400, "cannot_edit_self")
	call("DELETE", admin.ID, "", adminSession, 400, "cannot_delete_self")
	call("PUT", "missing", `{"role":"listener"}`, adminSession, 404, "not_found")
	call("PUT", listener.ID, `{"role":"root"}`, adminSession, 400, "invalid_input")
	call("PUT", listener.ID, `{"username":"invalid name"}`, adminSession, 400, "invalid_input")
	call("PUT", listener.ID, `{"username":"FIXTURE-ADMIN"}`, adminSession, 409, "already_exists")
	call("PUT", listener.ID, `{"password":"blocked"}`, adminSession, 400, "invalid_json")
	call("PUT", listener.ID, `{}`, adminSession, 400, "invalid_input")
	res := call("PUT", listener.ID, `{"username":"new-listener"}`, adminSession, 200, "")
	var edited auth.User
	if err := json.Unmarshal(res.Body.Bytes(), &edited); err != nil || edited.ID != listener.ID || edited.Username != "new-listener" || edited.Role != auth.RoleListener || !edited.CreatedAt.Equal(listener.CreatedAt) {
		t.Fatalf("unexpected edited user %+v: %v", edited, err)
	}
	if _, err := opts.Auth.Authenticate(ctx, "new-listener", "fixture-password-123"); err != nil {
		t.Fatal(err)
	}
	call("PUT", listener.ID, `{"role":"admin"}`, adminSession, 200, "")
	call("PUT", listener.ID, `{"role":"listener"}`, adminSession, 200, "")
	if user, err := opts.Auth.UserBySession(ctx, listenSession); err != nil || user.Role != auth.RoleListener || user.Username != "new-listener" {
		t.Fatalf("stale role or identity: %+v %v", user, err)
	}
	call("DELETE", listener.ID, "", listenSession, 403, "forbidden")
	call("DELETE", listener.ID, "", adminSession, 200, "")
	if _, err := opts.Auth.UserBySession(ctx, listenSession); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("deleted session survived: %v", err)
	}
	if _, err := opts.Auth.UserByAPIToken(ctx, apiToken); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("deleted token survived: %v", err)
	}
	if _, err := opts.Auth.User(ctx, admin.ID); err != nil {
		t.Fatal(err)
	}
	call("DELETE", listener.ID, "", adminSession, 404, "not_found")
}
