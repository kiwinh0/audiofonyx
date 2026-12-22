package httpapi

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestExplicitHTTPSProxyBrowserCompatibility(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	const password = "fixture-password-123"
	owner, err := opts.Auth.CreateUser(ctx, "fixture-admin", password, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := opts.Auth.CreateUser(ctx, "fixture-listener", password, auth.RoleListener)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err = opts.Auth.SetTOTPSecret(ctx, listener.ID, secret); err != nil {
		t.Fatal(err)
	}
	if err = opts.Auth.EnableTOTP(ctx, listener.ID); err != nil {
		t.Fatal(err)
	}

	// A real PCM fixture makes this a transport/range test without relying on a
	// user library, installed media tools or browser decoders.
	media := filepath.Join(t.TempDir(), "fixture.wav")
	wave := make([]byte, 44+16000)
	put16 := binary.LittleEndian.PutUint16
	put32 := binary.LittleEndian.PutUint32
	copy(wave, "RIFF")
	put32(wave[4:], uint32(len(wave)-8))
	copy(wave[8:], "WAVEfmt ")
	put32(wave[16:], 16)
	put16(wave[20:], 1)
	put16(wave[22:], 1)
	put32(wave[24:], 8000)
	put32(wave[28:], 16000)
	put16(wave[32:], 2)
	put16(wave[34:], 16)
	copy(wave[36:], "data")
	put32(wave[40:], 16000)
	if err = os.WriteFile(media, wave, 0600); err != nil {
		t.Fatal(err)
	}
	metadata := stubInspector{metadata: map[string]library.AudioMetadata{media: {Title: "Local test", Artist: "Fixture", Album: "Test audio", DurationMs: 1000, Codec: "pcm_s16le"}}}
	trackID, err := library.NewScanner(db.DB, metadata).IndexFile(ctx, media)
	if err != nil {
		t.Fatal(err)
	}
	opts.Library = library.NewStore(db.DB)

	edge := httptest.NewUnstartedServer(nil)
	defer edge.Close()
	backend := httptest.NewServer(New(opts))
	defer backend.Close()
	upstream, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	privateProxy := &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(upstream)
		p.Out.Host = p.In.Host
		p.SetXForwarded() // server-derived metadata from this isolated TLS edge
	}}
	edge.Config.Handler = privateProxy
	edge.StartTLS()
	browser := func() *http.Client {
		t.Helper()
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Client{Transport: edge.Client().Transport, Jar: jar, Timeout: 3 * time.Second}
	}
	first, second, member := browser(), browser(), browser()

	type answer struct {
		hdr     http.Header
		body    []byte
		cookies []*http.Cookie
	}
	call := func(c *http.Client, method, path, body, rng string, want int) answer {
		t.Helper()
		r, err := http.NewRequestWithContext(ctx, method, edge.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if method != http.MethodGet {
			r.Header.Set("Origin", edge.URL)
			r.Header.Set("Sec-Fetch-Site", "same-origin")
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if rng != "" {
			r.Header.Set("Range", rng)
		}
		reply, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer reply.Body.Close()
		payload, err := io.ReadAll(reply.Body)
		if err != nil {
			t.Fatal(err)
		}
		if reply.StatusCode != want {
			t.Fatalf("%s %s => %d (want %d)", method, path, reply.StatusCode, want)
		}
		if strings.HasPrefix(path, "/api/v1/auth/") && reply.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("auth response was not marked no-store")
		}
		return answer{hdr: reply.Header, body: payload, cookies: reply.Cookies()}
	}
	authCookie := func(result answer, retired bool) {
		t.Helper()
		if len(result.cookies) != 1 {
			t.Fatal("expected a single session cookie")
		}
		c := result.cookies[0]
		if c.Name != sessionCookieName || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Domain != "" {
			t.Fatal("HTTPS edge did not preserve session flags")
		}
		if retired && (c.MaxAge >= 0 || c.Value != "") {
			t.Fatal("session cookie was not expired")
		}
	}
	loginBody := func(username, totp string) string {
		return fmt.Sprintf(`{"username":%q,"password":%q,"totp_code":%q}`, username, password, totp)
	}
	call(first, "GET", "/healthz", "", "", 200)
	authCookie(call(first, "POST", "/api/v1/auth/login", loginBody(owner.Username, ""), "", 200), false)
	authCookie(call(second, "POST", "/api/v1/auth/login", loginBody(owner.Username, ""), "", 200), false)
	otp := call(member, "POST", "/api/v1/auth/login", loginBody(listener.Username, ""), "", 401)
	if !strings.Contains(string(otp.body), "totp_required") || len(otp.cookies) != 0 {
		t.Fatal("second factor did not gate the proxied session")
	}
	pin, err := auth.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	authCookie(call(member, "POST", "/api/v1/auth/login", loginBody(listener.Username, pin), "", 200), false)

	const sessions = "/api/v1/auth/sessions"
	var list struct {
		Sessions []auth.BrowserSession `json:"sessions"`
	}
	if err = json.Unmarshal(call(second, "GET", sessions, "", "", 200).body, &list); err != nil {
		t.Fatal(err)
	}
	secondID := ""
	for _, session := range list.Sessions {
		if session.Current {
			secondID = session.ID
			break
		}
	}
	if secondID == "" {
		t.Fatal("no current session in second browser")
	}
	clip := call(first, "GET", "/api/v1/library/tracks/"+url.PathEscape(trackID)+"/stream", "", "bytes=0-43", 206)
	if clip.hdr.Get("Content-Range") != "bytes 0-43/16044" || !bytes.Equal(clip.body, wave[:44]) {
		t.Fatal("authenticated PCM range changed through proxy")
	}
	call(first, "DELETE", sessions+"/"+secondID, "", "", 200)
	call(second, "GET", sessions, "", "", 401)
	call(first, "GET", sessions, "", "", 200)
	call(member, "GET", sessions, "", "", 200)
	authCookie(call(first, "POST", "/api/v1/auth/logout", "", "", 200), true)
	call(first, "GET", sessions, "", "", 401)
	call(member, "GET", sessions, "", "", 200)
}

// A tunnel is opened from any address and nothing about it is configured.
func TestLoginThroughAnyProxyOrTunnel(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	if _, err := opts.Auth.CreateUser(t.Context(), "fixture-admin", "fixture-password-123", auth.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	for name, test := range map[string]struct {
		host    string
		headers map[string]string
		code    int
		secure  bool
	}{
		"local network":              {"192.168.1.20:8080", map[string]string{"Origin": "http://192.168.1.20:8080"}, 200, false},
		"host kept":                  {"audio.example.test", map[string]string{"Origin": "https://audio.example.test", "Sec-Fetch-Site": "same-origin", "X-Forwarded-Proto": "https"}, 200, true},
		"chain of proxies":           {"audio.example.test", map[string]string{"Origin": "https://audio.example.test", "Sec-Fetch-Site": "same-origin", "X-Forwarded-Proto": "https, http"}, 200, true},
		"host rewritten":             {"10.0.0.5:8080", map[string]string{"Origin": "https://audio.example.test", "Sec-Fetch-Site": "same-origin", "X-Forwarded-Proto": "https"}, 200, true},
		"host rewritten, old client": {"10.0.0.5:8080", map[string]string{"Origin": "https://audio.example.test", "X-Forwarded-Host": "audio.example.test", "X-Forwarded-Proto": "https"}, 200, true},
		"proxy without headers":      {"audio.example.test", map[string]string{"Origin": "https://audio.example.test", "Sec-Fetch-Site": "same-origin"}, 200, false},
		"another site":               {"audio.example.test", map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site", "X-Forwarded-Host": "evil.example"}, 403, false},
		"another site, old client":   {"audio.example.test", map[string]string{"Origin": "https://evil.example", "X-Forwarded-Host": "audio.example.test"}, 403, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "http://"+test.host+"/api/v1/auth/login", strings.NewReader(`{"username":"fixture-admin","password":"fixture-password-123"}`))
			r.Header.Set("Content-Type", "application/json")
			for key, value := range test.headers {
				r.Header.Set(key, value)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != test.code {
				t.Fatalf("login = %d %s, want %d", w.Code, w.Body, test.code)
			}
			if cookies := w.Result().Cookies(); test.code == 200 && (len(cookies) != 1 || cookies[0].Secure != test.secure) {
				t.Fatalf("session cookie = %v, want secure %v", cookies, test.secure)
			}
		})
	}
}

func TestExplicitProxyLogoutReportsRealPersistenceFailure(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	account, err := opts.Auth.CreateUser(ctx, "fixture-admin", "fixture-password-123", auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	token, err := opts.Auth.CreateSession(ctx, account.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `CREATE TRIGGER forbid_logout_fixture BEFORE DELETE ON sessions BEGIN SELECT RAISE(ABORT,'fixture revoke failure'); END`); err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	logout := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost:8080/api/v1/auth/logout", nil)
		r.Header.Set("Origin", "http://localhost:8080")
		r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	blocked := logout()
	if blocked.Code != 500 || len(blocked.Result().Cookies()) != 0 || blocked.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("logout should report failure and permit retry")
	}
	if _, err = db.ExecContext(ctx, `DROP TRIGGER forbid_logout_fixture`); err != nil {
		t.Fatal(err)
	}
	success := logout()
	cookies := success.Result().Cookies()
	if success.Code != 200 || len(cookies) != 1 || cookies[0].MaxAge >= 0 || cookies[0].Value != "" {
		t.Fatal("logout did not remove the browser cookie")
	}
	if _, err = opts.Auth.UserBySession(ctx, token); err != auth.ErrNotFound {
		t.Fatal("server session should be revoked")
	}
}

func TestExplicitProxyPolicyPreservesDirectTLS(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	if _, err := opts.Auth.CreateUser(t.Context(), "fixture-admin", "fixture-password-123", auth.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	h := New(opts)
	check := func(path, body, token string) *http.Cookie {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "https://audio.example.test"+path, strings.NewReader(body))
		r.Header.Set("Origin", "https://audio.example.test")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		cookies := w.Result().Cookies()
		if w.Code != 200 || len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Fatalf("unexpected TLS-result status or flags at %s: %d", path, w.Code)
		}
		return cookies[0]
	}
	session := check("/api/v1/auth/login", `{"username":"fixture-admin","password":"fixture-password-123"}`, "")
	retired := check("/api/v1/auth/logout", "", session.Value)
	if retired.MaxAge >= 0 || retired.Value != "" {
		t.Fatal("logout did not remove the secure cookie")
	}
}
