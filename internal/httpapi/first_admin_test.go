package httpapi

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/config"
)

func TestFirstAdminBrowserFlowOnLocalListener(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	server := httptest.NewServer(New(opts))
	defer server.Close()
	client := server.Client()
	var err error
	client.Jar, err = cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	const credentials = `{"username":"fixture-admin","password":"fixture-password-123"}`
	call := func(method, path, data, from string, want int) {
		t.Helper()
		r, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if from != "" {
			r.Header.Set("Origin", from)
		}
		if data != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %s => %d, want %d", method, path, resp.StatusCode, want)
		}
	}
	call("GET", "/api/v1/auth/status", "", "", http.StatusOK)
	call("GET", "/api/v1/settings/system-metrics", "", "", http.StatusUnauthorized)
	call("POST", "/api/v1/auth/setup", credentials, "https://different.example.test", http.StatusForbidden)
	call("POST", "/api/v1/auth/setup", credentials, server.URL, http.StatusCreated)
	call("POST", "/api/v1/auth/setup", credentials, server.URL, http.StatusConflict)
	call("POST", "/api/v1/auth/logout", "", server.URL, http.StatusOK)
	// The new administrator can use the normal existing-account login.
	call("POST", "/api/v1/auth/login", credentials, server.URL, http.StatusOK)
}

func TestFirstAdminStatusNeedsNoNetworkOrCodeFlags(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	h := New(opts)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/auth/status", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	get := w.Body.String()
	if w.Code != 200 || !strings.Contains(get, `"setup_required":true`) || strings.Contains(get, "setup_transport_allowed") || strings.Contains(get, "setup_code") {
		t.Fatalf("unexpected first-run status: %d %s", w.Code, get)
	}
}

func TestProtectedNativeSetupRequiresOneTimeCode(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	const code = "Ab_-Ab_-Ab_-Ab_-Ab_-Ab_-Ab_-Ab_-"
	opts.SetupCode = code
	consumed := 0
	opts.OnFirstAdminCreated = func() { consumed++ }
	h := New(opts)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://audio.example.test"+path, strings.NewReader(body))
		r.Header.Set("Origin", "http://audio.example.test")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	status := call(http.MethodGet, "/api/v1/auth/status", "")
	if status.Code != 200 || !strings.Contains(status.Body.String(), `"setup_code_required":true`) || strings.Contains(status.Body.String(), code) {
		t.Fatalf("setup status must indicate protection without leaking code: %s", status.Body.String())
	}
	const credentials = `"username":"fixture-admin","password":"fixture-password-123"`
	for _, body := range []string{"{" + credentials + "}", "{" + credentials + `,"setup_code":"invalid"}`} {
		response := call(http.MethodPost, "/api/v1/auth/setup", body)
		if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), "setup_code_invalid") {
			t.Fatalf("unexpected setup response: %d %s", response.Code, response.Body.String())
		}
	}
	response := call(http.MethodPost, "/api/v1/auth/setup", "{"+credentials+`,"setup_code":"`+code+`"}`)
	if response.Code != http.StatusCreated || consumed != 1 {
		t.Fatalf("valid link did not create administrator: %d %s", response.Code, response.Body.String())
	}
	response = call(http.MethodPost, "/api/v1/auth/setup", "{"+credentials+`,"setup_code":"`+code+`"}`)
	if response.Code != http.StatusConflict || consumed != 1 {
		t.Fatalf("consumed code reopened setup: %d %s", response.Code, response.Body.String())
	}
	status = call(http.MethodGet, "/api/v1/auth/status", "")
	if strings.Contains(status.Body.String(), "setup_code_required") {
		t.Fatalf("configured server still advertises code: %s", status.Body.String())
	}
}

func TestFirstAdminUsesSameOriginWithTerminatedTLS(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.BrowserProxy = config.BrowserProxy{Origin: "https://audio.example.test", PeerIP: "192.0.2.7"}
	h := New(opts)
	const body = `{"username":"fixture-admin","password":"fixture-password-123"}`
	// The request shape mirrors a browser behind a local HTTPS reverse proxy;
	// no external listener or public network is used.
	r := httptest.NewRequest(http.MethodPost, "http://audio.example.test/api/v1/auth/setup", strings.NewReader(body))
	r.RemoteAddr = "192.0.2.7:12000"
	r.Header.Set("Origin", "https://audio.example.test")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("HTTPS browser origin not accepted through reverse proxy: %d %s", w.Code, w.Body)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure {
		t.Fatal("proxied first admin did not receive a Secure session")
	}
}

func TestFirstAdminThrottleRecovers(t *testing.T) {
	now := time.Now()
	s := newFirstAdminSetup()
	for i := 0; i < 15; i++ {
		if ok, _ := s.permit("local", now); !ok {
			t.Fatal("setup was limited too soon")
		}
	}
	if ok, wait := s.permit("local", now); ok || wait <= 0 {
		t.Fatal("setup limit was not enforced")
	}
	if ok, _ := s.permit("local", now.Add(time.Minute)); !ok {
		t.Fatal("setup limit did not reset")
	}
}
