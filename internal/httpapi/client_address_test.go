package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestClientAddress(t *testing.T) {
	for name, test := range map[string]struct {
		remote    string
		hops      int
		forwarded []string
		want      string
	}{
		"direct":                    {remote: "198.51.100.4:9000", want: "198.51.100.4"},
		"header without proxy":      {remote: "198.51.100.4:9000", forwarded: []string{"203.0.113.9"}, want: "198.51.100.4"},
		"two proxies":               {remote: "192.0.2.7:9000", hops: 2, forwarded: []string{"1.1.1.1, 203.0.113.9, 198.51.100.8"}, want: "203.0.113.9"},
		"fewer than declared":       {remote: "192.0.2.7:9000", hops: 2, forwarded: []string{"203.0.113.9"}, want: "192.0.2.7"},
		"trusted proxy":             {remote: "192.0.2.7:9000", hops: 1, forwarded: []string{"203.0.113.9"}, want: "203.0.113.9"},
		"mapped proxy and client":   {remote: "[::ffff:192.0.2.7]:9000", hops: 1, forwarded: []string{"::ffff:203.0.113.9"}, want: "203.0.113.9"},
		"client-supplied prefix":    {remote: "192.0.2.7:9000", hops: 1, forwarded: []string{"1.1.1.1, 203.0.113.9"}, want: "203.0.113.9"},
		"client-supplied header":    {remote: "192.0.2.7:9000", hops: 1, forwarded: []string{"1.1.1.1", "203.0.113.9"}, want: "203.0.113.9"},
		"proxy without the header":  {remote: "192.0.2.7:9000", hops: 1, want: "192.0.2.7"},
		"proxy with a broken value": {remote: "192.0.2.7:9000", hops: 1, forwarded: []string{"203.0.113.9, unknown"}, want: "192.0.2.7"},
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.RemoteAddr = test.remote
			for _, value := range test.forwarded {
				r.Header.Add("X-Forwarded-For", value)
			}
			if got := clientAddress(r, test.hops); got != test.want {
				t.Fatalf("clientAddress = %q, want %q", got, test.want)
			}
		})
	}
}

func TestLoginLimitSeparatesClientsBehindTheProxy(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.ProxyHops = 1
	const password = "fixture-password-123"
	if _, err := opts.Auth.CreateUser(t.Context(), "owner", password, auth.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	login := func(client, username, password string) int {
		r := httptest.NewRequest(http.MethodPost, "https://audio.example.net/api/v1/auth/login",
			strings.NewReader(`{"username":"`+username+`","password":"`+password+`"}`))
		r.TLS = nil
		r.RemoteAddr = "192.0.2.7:9000"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Forwarded-Proto", "https")
		r.Header.Set("X-Forwarded-For", client)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec.Code
	}
	for i := range 5 {
		if code := login("203.0.113.9", "guess-"+string(rune('a'+i)), "wrong"); code != http.StatusUnauthorized {
			t.Fatalf("failed login %d = %d", i, code)
		}
	}
	if code := login("203.0.113.9", "owner", password); code != http.StatusTooManyRequests {
		t.Fatalf("the failing client = %d, want 429", code)
	}
	if code := login("203.0.113.50", "owner", password); code != http.StatusOK {
		t.Fatalf("another client = %d, want 200", code)
	}
}

func TestLoginLimiterForgetsExpiredEntries(t *testing.T) {
	limiter := newLoginLimiter(5)
	start := time.Now()
	failLogin(t, limiter, "old", start)
	for range limiter.maxFails {
		failLogin(t, limiter, "blocked", start)
	}
	failLogin(t, limiter, "recent", start.Add(limiter.block-time.Second))
	if len(limiter.entries) != 3 {
		t.Fatalf("entries before expiry = %d", len(limiter.entries))
	}
	failLogin(t, limiter, "new", start.Add(limiter.window+time.Second))
	if _, ok := limiter.entries["recent"]; !ok || len(limiter.entries) != 2 {
		t.Fatalf("entries after expiry = %v", limiter.entries)
	}
}
