package httpapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/kiwinho/audiofonyx/internal/auth"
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
	call(begin, "POST", "", "", "{}", 403)
	call(begin, "POST", "https://different.example.test", "", "{}", 403)
	call(begin, "POST", "http://audio.example.test", "", "{}", 403)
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
	store := passkeys.NewStore(db.DB, "audio.example.test")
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

func TestPasskeyAddress(t *testing.T) {
	for _, tc := range []struct{ host, forwardedHost, forwardedProto, rpID, origin string }{
		{"music.example.test", "", "https", "music.example.test", "https://music.example.test"},
		{"10.0.0.5:8080", "Music.example.test, inner", "https, http", "music.example.test", "https://music.example.test"},
		{"music.example.test:8443", "", "https", "music.example.test", "https://music.example.test:8443"},
		{"music.example.test:443", "", "https", "music.example.test", "https://music.example.test"},
		{"localhost:8080", "", "", "localhost", "http://localhost:8080"},
		{"music.localhost", "", "", "music.localhost", "http://music.localhost"},
		{"music.example.test", "", "", "", ""},
		{"notlocalhost", "", "", "", ""},
		{"192.168.1.10:8080", "", "https", "", ""},
		{"[::1]:8080", "", "https", "", ""},
		{"[::1]", "", "https", "", ""},
		{"", "", "https", "", ""},
	} {
		r := httptest.NewRequest(http.MethodGet, "http://placeholder/", nil)
		r.Host = tc.host
		r.Header.Set("X-Forwarded-Host", tc.forwardedHost)
		r.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
		rpID, origin, ok := passkeyAddress(r)
		if rpID != tc.rpID || origin != tc.origin || ok != (tc.rpID != "") {
			t.Errorf("%+v => %q %q %v", tc, rpID, origin, ok)
		}
	}
}

// A software authenticator adds a passkey and signs in with it through a tunnel
// that rewrites Host, with nothing configured on the server.
func TestPasskeySignInThroughATunnel(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	const site, other = "music.example.test", "other.example.test"
	const password = "local-test-password"
	user, err := opts.Auth.CreateUser(t.Context(), "owner", password, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	session, err := opts.Auth.CreateSession(t.Context(), user.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	call := func(host, method, path, body string, want int, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://10.0.0.5:8080"+path, strings.NewReader(body))
		r.Header.Set("X-Forwarded-Host", host)
		r.Header.Set("X-Forwarded-Proto", "https")
		if method != http.MethodGet {
			r.Header.Set("Origin", "https://"+host)
		}
		for _, c := range cookies {
			r.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Fatalf("%s %s at %s = %d, want %d: %s", method, path, host, rec.Code, want, rec.Body)
		}
		return rec
	}
	if status := call(site, "GET", "/api/v1/auth/status", "", 200); !strings.Contains(status.Body.String(), `"passkey_origin":"https://`+site+`"`) {
		t.Fatalf("status does not offer passkeys: %s", status.Body)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	point, err := key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	id := []byte("software-credential")
	b64 := base64.RawURLEncoding.EncodeToString
	encode := func(v any) []byte {
		t.Helper()
		out, err := webauthncbor.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	authData := func(flags byte, more ...byte) []byte {
		hash := sha256.Sum256([]byte(site))
		return append(append(hash[:], flags, 0, 0, 0, 0), more...)
	}
	clientData := func(kind, challenge string) []byte {
		return []byte(`{"type":"webauthn.` + kind + `","challenge":"` + challenge + `","origin":"https://` + site + `"}`)
	}
	read := func(rec *httptest.ResponseRecorder) (challenge, handle, rpID string) {
		t.Helper()
		var options struct {
			PublicKey struct {
				Challenge string
				RpID      string
				Rp, User  struct{ ID string }
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &options); err != nil {
			t.Fatal(err)
		}
		return options.PublicKey.Challenge, options.PublicKey.User.ID, options.PublicKey.Rp.ID + options.PublicKey.RpID
	}

	signedIn := &http.Cookie{Name: sessionCookieName, Value: session}
	register := func() (string, *http.Cookie, string) {
		begin := call(site, "POST", passkeyPath+"/register/begin", `{"password":"`+password+`","label":"Laptop"}`, 200, signedIn)
		challenge, handle, rpID := read(begin)
		if rpID != site {
			t.Fatalf("registration is for %q", rpID)
		}
		cose := encode(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
		attested := append(append(make([]byte, 16), 0, byte(len(id))), append(id, cose...)...)
		object := encode(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authData(0x45, attested...)})
		body, _ := json.Marshal(map[string]any{"id": b64(id), "rawId": b64(id), "type": "public-key",
			"response": map[string]string{"clientDataJSON": b64(clientData("create", challenge)), "attestationObject": b64(object)}})
		return string(body), begin.Result().Cookies()[0], handle
	}
	// Begun at one address, it cannot be stored under another.
	body, ceremony, _ := register()
	call(other, "POST", passkeyPath+"/register/finish", body, 400, signedIn, ceremony)
	body, ceremony, handle := register()
	call(site, "POST", passkeyPath+"/register/finish", body, 201, signedIn, ceremony)

	login := func(host string, want int) *httptest.ResponseRecorder {
		t.Helper()
		begin := call(host, "POST", passkeyPath+"/login/begin", "{}", 200)
		challenge, _, rpID := read(begin)
		if rpID != host {
			t.Fatalf("sign-in at %s is for %q", host, rpID)
		}
		data, signed := clientData("get", challenge), authData(0x05)
		dataHash := sha256.Sum256(data)
		digest := sha256.Sum256(append(append([]byte{}, signed...), dataHash[:]...))
		signature, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		body, _ := json.Marshal(map[string]any{"credential": map[string]any{"id": b64(id), "rawId": b64(id), "type": "public-key",
			"response": map[string]string{"clientDataJSON": b64(data), "authenticatorData": b64(signed), "signature": b64(signature), "userHandle": handle}}})
		return call(host, "POST", passkeyPath+"/login/finish", string(body), want, begin.Result().Cookies()[0])
	}
	var browser *http.Cookie
	for _, c := range login(site, 200).Result().Cookies() {
		if c.Name == sessionCookieName {
			browser = c
		}
	}
	if browser == nil || !browser.Secure {
		t.Fatalf("session cookie = %v", browser)
	}
	if list := call(site, "GET", passkeyPath, "", 200, browser); !strings.Contains(list.Body.String(), "Laptop") {
		t.Fatalf("list = %s", list.Body)
	}
	// The same key, for a name it was not added at.
	login(other, 401)
	// A bare IP address cannot have passkeys, and the sign-in page is told so.
	call("192.168.1.10", "POST", passkeyPath+"/login/begin", "{}", 403)
	if status := call("192.168.1.10", "GET", "/api/v1/auth/status", "", 200); strings.Contains(status.Body.String(), "passkey_origin") {
		t.Fatalf("status offers passkeys on an IP address: %s", status.Body)
	}
}
