package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestInstanceIDOnlyAppearsInAuthenticatedStatus(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	const instanceID = "1935764b-c032-4a2d-b6f8-0c92a7a26528"
	opts.InstanceID = instanceID
	handler := New(opts)
	get := func(path, token, session string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	assertAbsent := func(rec *httptest.ResponseRecorder) {
		t.Helper()
		if rec.Code != 200 || strings.Contains(rec.Body.String(), "instance_id") || strings.Contains(rec.Body.String(), instanceID) {
			t.Fatalf("unwanted instance ID: HTTP %d %s", rec.Code, rec.Body.String())
		}
	}
	const status = "/api/v1/auth/status"
	assertAbsent(get(status, "", ""))
	user, err := opts.Auth.CreateUser(t.Context(), "identity-user", "synthetic-strong-password", auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := opts.Auth.CreateAPIToken(t.Context(), user.ID, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	session, err := opts.Auth.CreateSession(t.Context(), user.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	assertAbsent(get(status, "", ""))
	assertAbsent(get(status, "bad-token", ""))
	assertAbsent(get("/api/v1/system/info", token, ""))
	for _, rec := range []*httptest.ResponseRecorder{get(status, token, ""), get(status, "", session)} {
		body := decodeBody[struct {
			Authenticated bool   `json:"authenticated"`
			InstanceID    string `json:"instance_id"`
		}](t, rec)
		if rec.Code != 200 || !body.Authenticated || body.InstanceID != instanceID || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected authenticated response: %d %s", rec.Code, rec.Body.String())
		}
	}
}
