package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestBrowserOriginGuardHonorsExplicitTokenClients(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	opts.Directories = library.NewDirectoryStore(settings.New(db.DB))
	account, err := opts.Auth.CreateUser(ctx, "fixture-admin", "fixture-password-123", auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := opts.Auth.CreateAPIToken(ctx, account.ID, "Fixture native client")
	if err != nil {
		t.Fatal(err)
	}
	browser, err := opts.Auth.CreateSession(ctx, account.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	h := New(opts)
	for _, tc := range []struct {
		name, origin, credential string
		status                   int
	}{
		{"browser on its own origin", "http://localhost:8080", "cookie", 200},
		{"browser on another origin", "https://other.example.test", "cookie", 403},
		{"mixed browser credentials on their origin", "http://localhost:8080", "mixed", 200},
		{"native bearer", "", "bearer", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPut, "http://localhost:8080/api/v1/settings/library", strings.NewReader(`{"directories":[]}`))
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			if tc.credential == "cookie" || tc.credential == "mixed" {
				r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: browser})
			}
			if tc.credential == "bearer" || tc.credential == "mixed" {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status: %d want %d %s", w.Code, tc.status, w.Body)
			}
		})
	}
}

func TestPublicAuthUsesBrowserFetchMetadataPolicy(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	h := New(opts)
	r := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/v1/auth/logout", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 || !strings.Contains(w.Body.String(), "origin_invalid") {
		t.Fatal("unexpected browser-origin policy decision")
	}
}

func TestBrowserShellHeadersRestrictEmbeddingWithoutRestrictingMedia(t *testing.T) {
	opts, _ := testOptions(t)
	h := New(opts)
	r := httptest.NewRequest(http.MethodGet, "http://localhost:8080/login", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("login shell: %d", w.Code)
	}
	if policy := w.Header().Get("Content-Security-Policy"); policy != "frame-ancestors 'none'; object-src 'none'; base-uri 'self'" {
		t.Fatalf("unexpected document policy: %s", policy)
	}
	if w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Strict-Transport-Security") != "" {
		t.Fatal("existing headers changed or app took over TLS transport policy")
	}
}
