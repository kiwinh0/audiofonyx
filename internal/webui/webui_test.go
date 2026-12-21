package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testHandler() http.Handler {
	return newHandler(fstest.MapFS{
		"index.html":                   {Data: []byte("<!doctype html><title>Audiofonyx</title>")},
		"_app/immutable/app-abc123.js": {Data: []byte("console.log('audiofonyx');")},
		"favicon.svg":                  {Data: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>")},
	})
}

func TestServesIndexAtRoot(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Audiofonyx") {
		t.Fatalf("body = %q, want index.html", rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", got)
	}
}

func TestFallsBackToIndexForClientRoutes(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/library", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Audiofonyx") {
		t.Fatalf("body = %q, want index.html", rec.Body.String())
	}
}

func TestServesImmutableAssetsWithLongCache(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_app/immutable/app-abc123.js", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", got)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("Content-Type = %q, want text/javascript", ct)
	}
}

func TestMissingFileIs404(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_app/missing.js", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestRejectsNonReadMethods(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q, want GET, HEAD", got)
	}
}

func TestMissingIndexReturns503(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	newHandler(fstest.MapFS{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestManifestServedWithExplicitMIMETypeAndNoStaleCache(t *testing.T) {
	t.Parallel()
	const manifest = `{"id":"./","start_url":"./","scope":"./","display":"standalone"}`
	server := newHandler(fstest.MapFS{"manifest.webmanifest": {Data: []byte(manifest)}})
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != manifest ||
		rec.Header().Get("Content-Type") != "application/manifest+json; charset=utf-8" ||
		rec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("manifest served as status=%d headers=%+v body=%q", rec.Code, rec.Header(), rec.Body.String())
	}
}
