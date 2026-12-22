package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/passkeys"
)

// A database problem must not look like a missing session, a wrong password or
// an unknown passkey: people would be signed out, or blocked after five tries.
func TestStorageErrorsAreNotAuthenticationFailures(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	const origin, password = "https://audio.example.test", "fixture-password-123"
	opts.PasskeyConfig = config.Passkeys{RPID: "audio.example.test", Origin: origin}
	var err error
	if opts.PasskeyLibrary, err = passkeys.New(opts.PasskeyConfig); err != nil {
		t.Fatal(err)
	}
	user, err := opts.Auth.CreateUser(t.Context(), "owner", password, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	session, err := opts.Auth.CreateSession(t.Context(), user.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := opts.Auth.CreateAPIToken(t.Context(), user.ID, "phone")
	if err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	send := func(method, path, body string, prepare func(*http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		if prepare != nil {
			prepare(r)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec
	}
	cookie := func(r *http.Request) { r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session}) }
	badCookie := func(r *http.Request) { r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "unknown"}) }
	bearer := func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }
	passkeyLogin := func() *httptest.ResponseRecorder {
		begin := send(http.MethodPost, passkeyPath+"/login/begin", "{}", nil)
		if begin.Code != http.StatusOK {
			t.Fatalf("passkey begin = %d %s", begin.Code, begin.Body)
		}
		encode := base64.RawURLEncoding.EncodeToString
		body := fmt.Sprintf(`{"credential":{"id":%[1]q,"rawId":%[1]q,"type":"public-key","response":{
			"clientDataJSON":%[2]q,"authenticatorData":%[3]q,"signature":%[1]q,"userHandle":%[1]q}}}`,
			encode([]byte("unknown")), encode([]byte(`{"type":"webauthn.get","challenge":"AAAA","origin":"`+origin+`"}`)),
			encode(append(make([]byte, 32), 5, 0, 0, 0, 0)))
		return send(http.MethodPost, passkeyPath+"/login/finish", body, func(r *http.Request) {
			r.AddCookie(begin.Result().Cookies()[0])
		})
	}
	login := `{"username":"owner","password":"` + password + `"}`

	// With a working database, only wrong credentials are refused.
	for name, check := range map[string]struct {
		got  *httptest.ResponseRecorder
		want int
	}{
		"cookie":          {send(http.MethodGet, "/api/v1/auth/sessions", "", cookie), http.StatusOK},
		"unknown cookie":  {send(http.MethodGet, "/api/v1/auth/sessions", "", badCookie), http.StatusUnauthorized},
		"token":           {send(http.MethodGet, "/api/v1/library/stream-capabilities", "", bearer), http.StatusOK},
		"unknown passkey": {passkeyLogin(), http.StatusUnauthorized},
	} {
		if check.got.Code != check.want {
			t.Fatalf("%s = %d %s, want %d", name, check.got.Code, check.got.Body, check.want)
		}
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]*httptest.ResponseRecorder{
		"cookie":  send(http.MethodGet, "/api/v1/auth/sessions", "", cookie),
		"token":   send(http.MethodGet, "/api/v1/library/stream-capabilities", "", bearer),
		"passkey": passkeyLogin(),
	} {
		if got.Code != http.StatusInternalServerError {
			t.Errorf("%s without database = %d %s", name, got.Code, got.Body)
		}
	}
	for i := range 6 {
		if got := send(http.MethodPost, "/api/v1/auth/login", login, nil); got.Code != http.StatusInternalServerError {
			t.Fatalf("login %d without database = %d %s", i, got.Code, got.Body)
		}
	}

	// These checks run again after the middleware has accepted the session.
	a := &api{auth: opts.Auth, logger: slog.New(slog.DiscardHandler), loginLimit: newLoginLimiter()}
	for name, check := range map[string]func(http.ResponseWriter, *http.Request) bool{
		"device": func(w http.ResponseWriter, r *http.Request) bool {
			_, ok := a.browserDeviceUser(w, r)
			return ok
		},
		"passkey identity": func(w http.ResponseWriter, r *http.Request) bool {
			_, _, ok := a.passkeyIdentity(w, r)
			return ok
		},
		"passkey password": func(w http.ResponseWriter, r *http.Request) bool {
			_, ok := a.passkeyReauth(w, r, user)
			return ok
		},
	} {
		r := httptest.NewRequest(http.MethodPost, origin, strings.NewReader(`{"password":"`+password+`"}`))
		r.Header.Set("Content-Type", "application/json")
		cookie(r)
		rec := httptest.NewRecorder()
		if check(rec, r.WithContext(context.WithValue(r.Context(), authContextKey{}, user))) || rec.Code != http.StatusInternalServerError {
			t.Errorf("%s without database = %d %s", name, rec.Code, rec.Body)
		}
	}
}

func TestInternalErrorIgnoresClientsThatLeft(t *testing.T) {
	var logged bytes.Buffer
	a := &api{logger: slog.New(slog.NewTextHandler(&logged, nil))}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	a.internalError(httptest.NewRecorder(), r.WithContext(ctx), "read", fmt.Errorf("query: %w", context.Canceled))
	if logged.Len() != 0 {
		t.Fatalf("a cancelled request was logged: %s", &logged)
	}
	a.internalError(httptest.NewRecorder(), r.WithContext(ctx), "read", errors.New("disk I/O error"))
	a.internalError(httptest.NewRecorder(), r, "read", context.Canceled)
	if got := strings.Count(logged.String(), "level=ERROR"); got != 2 {
		t.Fatalf("logged errors = %d: %s", got, &logged)
	}
}
