package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/catalog"
)

func TestCatalogSearchTwoHTTPClientsAndAuthorization(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	user, err := opts.Auth.CreateUser(ctx, "fixture-admin", "only-a-test-password", auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	var sessions [2]string
	for i := range sessions {
		sessions[i], err = opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	calls := map[string]int{}
	firstUpstream := make(chan struct{})
	continueUpstream := make(chan struct{})
	var release sync.Once
	unblock := func() { release.Do(func() { close(continueUpstream) }) }

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls[r.URL.Path]++
		first := r.URL.Path == "/search/artist" && calls[r.URL.Path] == 1
		mu.Unlock()
		if first {
			close(firstUpstream)
			select {
			case <-continueUpstream:
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/search/artist" {
			fmt.Fprint(w, `{"data":[{"id":10,"name":"Fixture Artist"}]}`)
			return
		}
		fmt.Fprint(w, `{"data":[]}`)
	}))
	defer upstream.Close()

	arrivals := make(chan struct{}, 2)
	opts.Catalog = catalog.NewClientWithCache(upstream.URL, upstream.Client(), catalog.NewResponseCache(db.DB))
	handler := New(opts)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie(sessionCookieName); err == nil {
			arrivals <- struct{}{}
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	defer unblock()
	query := server.URL + "/api/v1/catalog/search?q=Fixture%20Artist"
	unauthenticated := func() {
		t.Helper()
		res, err := server.Client().Get(query)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("anonymous search got HTTP %d", res.StatusCode)
		}
	}
	unauthenticated()
	mu.Lock()
	preAuthCalls := len(calls)
	mu.Unlock()
	if preAuthCalls != 0 {
		t.Fatal("anonymous search unexpectedly contacted the provider")
	}

	type response struct {
		result catalog.SearchResults
		err    error
	}
	results := make(chan response, 2)
	testCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, session := range sessions {
		go func() {
			client := &http.Client{Transport: &http.Transport{}, Timeout: 5 * time.Second}
			defer client.CloseIdleConnections()
			req, err := http.NewRequestWithContext(testCtx, http.MethodGet, query, nil)
			if err != nil {
				results <- response{err: err}
				return
			}
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
			res, err := client.Do(req)
			if err != nil {
				results <- response{err: err}
				return
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK {
				results <- response{err: fmt.Errorf("authenticated HTTP %d", res.StatusCode)}
				return
			}
			var result catalog.SearchResults
			err = json.NewDecoder(res.Body).Decode(&result)
			results <- response{result, err}
		}()
	}
	for i := 0; i < len(sessions); i++ {
		select {
		case <-arrivals:
		case <-testCtx.Done():
			t.Fatal("two HTTP requests did not reach Audiofonyx")
		}
	}
	select {
	case <-firstUpstream:
	case <-testCtx.Done():
		t.Fatal("upstream request did not start")
	}
	unblock()
	for i := 0; i < len(sessions); i++ {
		select {
		case r := <-results:
			if r.err != nil || len(r.result.Artists) != 1 || r.result.Artists[0].Name != "Fixture Artist" || len(r.result.Partial)+len(r.result.Stale) != 0 {
				t.Fatalf("search result = %+v, error = %v", r.result, r.err)
			}
		case <-testCtx.Done():
			t.Fatal("search response did not arrive")
		}
	}
	unauthenticated() // A warm cache must not change authorization.
	mu.Lock()
	defer mu.Unlock()
	for _, path := range []string{"/search/artist", "/search/album", "/search/track"} {
		if calls[path] != 1 {
			t.Fatalf("upstream %s got %d calls, want 1", path, calls[path])
		}
	}
}
