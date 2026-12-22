package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/updater"
)

func TestReleaseUpdateRequiresAdminAndDoesNotApplyWithoutLauncher(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Updater = updater.New(nil, "v0.1.0-beta.1", t.TempDir(), false, false)
	ctx := t.Context()
	session := func(role string) string {
		user, err := opts.Auth.CreateUser(ctx, "fixture-"+role, "fixture-test-password", role)
		if err != nil {
			t.Fatal(err)
		}
		token, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	admin, user := session(auth.RoleAdmin), session(auth.RoleListener)
	h := New(opts)
	check := func(method, path, cookie string, want int) string {
		req := httptest.NewRequest(method, "http://localhost/api/v1/settings/updates"+path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
		}
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s = %d, want %d", method, path, out.Code, want)
		}
		return out.Body.String()
	}
	for _, route := range []struct{ method, path string }{
		{"GET", ""}, {"POST", "/check"}, {"POST", "/stage"}, {"POST", "/apply"}, {"PUT", "/betas"},
	} {
		check(route.method, route.path, "", http.StatusUnauthorized)
		check(route.method, route.path, user, http.StatusForbidden)
	}
	if body := check("GET", "", admin, http.StatusOK); !strings.Contains(body, `"configured":false`) {
		t.Fatal(body)
	}
	send := func(body string, want int) string {
		req := httptest.NewRequest(http.MethodPut, "http://localhost/api/v1/settings/updates/betas", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: admin})
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("PUT %s = %d, want %d", body, out.Code, want)
		}
		return out.Body.String()
	}
	send("{}", http.StatusBadRequest)
	for _, value := range []string{"false", "true"} {
		send(`{"enabled":`+value+`}`, http.StatusOK)
		if body := check("GET", "", admin, http.StatusOK); !strings.Contains(body, `"betas":`+value) {
			t.Fatal(body)
		}
	}
	check("POST", "/check", admin, http.StatusConflict)
	check("POST", "/stage", admin, http.StatusConflict)
	check("POST", "/apply", admin, http.StatusConflict)
	r := httptest.NewRequest(http.MethodPost, "http://localhost/api/v1/settings/updates/apply", strings.NewReader(`{"version":"v0.1.0-beta.2"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "http://different.invalid")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: admin})
	out := httptest.NewRecorder()
	h.ServeHTTP(out, r)
	if out.Code != http.StatusForbidden {
		t.Fatalf("cross-origin browser apply = %d", out.Code)
	}
}
