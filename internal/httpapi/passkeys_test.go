package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/passkeys"
)

func TestPasskeyOwnershipOriginAndPasswordTOTP(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	const origin = "https://audio.example.test"
	const password = "local-test-password"
	create := func(n, role string) (auth.User, string) {
		t.Helper()
		u, err := opts.Auth.CreateUser(ctx, n, password, role)
		if err != nil {
			t.Fatal(err)
		}
		s, err := opts.Auth.CreateSession(ctx, u.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return u, s
	}
	owner, session := create("passkey-owner", auth.RoleAdmin)
	_, other := create("unrelated-user", auth.RoleListener)
	handler := New(opts)
	call := func(path, method, from, token, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		if from != "" {
			req.Header.Set("Origin", from)
		}
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s => %d, want %d: %s", method, path, out.Code, want, out.Body.String())
		}
		return out
	}
	begin := passkeyPath + "/login/begin"
	call(begin, "POST", origin, "", "{}", 404)
	opts.PasskeyConfig = config.Passkeys{RPID: "audio.example.test", Origin: origin}
	var err error
	opts.PasskeyLibrary, err = passkeys.New(opts.PasskeyConfig)
	if err != nil {
		t.Fatal(err)
	}
	handler = New(opts)
	call(begin, "POST", "", "", "{}", 403)
	call(begin, "POST", "https://different.example.test", "", "{}", 403)
	options := call(begin, "POST", origin, "", "{}", 200)
	cookies := options.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || !strings.HasPrefix(cookies[0].Name, "__Host-") {
		t.Fatal("login ceremony must stay in a private secure cookie")
	}
	if strings.Contains(options.Body.String(), "passkey-owner") {
		t.Fatal("login options should not disclose the owner")
	}
	call(passkeyPath+"/register/begin", "POST", origin, "", `{"password":"local-test-password","label":"Test device"}`, 401)
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err = opts.Auth.SetTOTPSecret(ctx, owner.ID, secret); err != nil {
		t.Fatal(err)
	}
	if err = opts.Auth.EnableTOTP(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
	call(passkeyPath+"/register/begin", "POST", origin, session, `{"password":"local-test-password","label":"Test device"}`, 401)
	otp, err := auth.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	beginBody := `{"password":"local-test-password","label":"Test device","totp_code":"` + otp + `"}`
	creation := call(passkeyPath+"/register/begin", "POST", origin, session, beginBody, 200)
	if !strings.Contains(creation.Body.String(), `"residentKey":"required"`) || !strings.Contains(creation.Body.String(), `"userVerification":"required"`) {
		t.Fatalf("missing discoverability or verification requirement: %s", creation.Body)
	}

	// A metadata-only fixture exercises persistence, listings and revocation without
	// touching an authenticator or providing an assertion to a verification operation.
	store := passkeys.NewStore(db.DB, opts.PasskeyConfig.RPID)
	if err = store.Add(ctx, owner.ID, "Test device", &webauthn.Credential{ID: []byte("synthetic-store-id")}); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List(ctx, owner.ID)
	if err != nil || len(entries) != 1 {
		t.Fatalf("list: %v %v", entries, err)
	}
	remove := passkeyPath + "/" + entries[0].ID + "/remove"
	call(remove, "POST", origin, other, `{"password":"local-test-password"}`, 404)
	call(remove, "POST", origin, session, `{"password":"local-test-password"}`, 401)
	call(remove, "POST", origin, session, `{"password":"local-test-password","totp_code":"`+otp+`"}`, 204)
	call(passkeyPath, "GET", "", session, "", 200)
	entries, err = store.List(ctx, owner.ID)
	if err != nil || len(entries) != 0 {
		t.Fatalf("remove: %v %v", entries, err)
	}
}
