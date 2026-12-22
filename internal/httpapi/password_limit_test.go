package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

// A stolen browser session must not allow unlimited guesses of the password.
func TestSignedInPasswordChecksAreLimited(t *testing.T) {
	const password = "fixture-password-123"
	for name, test := range map[string]struct {
		path, body string
		wrong      int
	}{
		"change password": {"/api/v1/auth/password", `{"current_password":"PASSWORD","new_password":"another-password-456"}`, http.StatusBadRequest},
		"disable totp":    {"/api/v1/auth/totp/disable", `{"password":"PASSWORD"}`, http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			opts, db := testOptions(t)
			opts.Auth = auth.NewStore(db.DB)
			user, err := opts.Auth.CreateUser(t.Context(), "Owner", password, auth.RoleAdmin)
			if err != nil {
				t.Fatal(err)
			}
			session, err := opts.Auth.CreateSession(t.Context(), user.ID, time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			handler := New(opts)
			send := func(path, body string) *httptest.ResponseRecorder {
				r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, r)
				return rec
			}
			try := func(password string) *httptest.ResponseRecorder {
				return send(test.path, strings.Replace(test.body, "PASSWORD", password, 1))
			}
			// Four mistakes and a success start the count again.
			for range 4 {
				if rec := try("wrong-password"); rec.Code != test.wrong {
					t.Fatalf("wrong password = %d %s", rec.Code, rec.Body)
				}
			}
			if rec := send("/api/v1/auth/login", `{"username":"owner","password":"`+password+`"}`); rec.Code != http.StatusOK {
				t.Fatalf("login = %d %s", rec.Code, rec.Body)
			}
			for i := range 5 {
				if rec := try("wrong-password"); rec.Code != test.wrong {
					t.Fatalf("wrong password %d after the reset = %d %s", i, rec.Code, rec.Body)
				}
			}
			if rec := try(password); rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
				t.Fatalf("after five mistakes = %d %s", rec.Code, rec.Body)
			}
		})
	}
}
