package catalog

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
)

type providerTransport func(*http.Request) (*http.Response, error)

func (f providerTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func providerResponse(status int, body, retry string) *http.Response {
	h := make(http.Header)
	if retry != "" {
		h.Set("Retry-After", retry)
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body))}
}

func TestProviderSharesAnInFlightRequestAndOneCancellationIsIsolated(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		start := make(chan struct{})
		release := make(chan struct{})
		var calls atomic.Int32
		client := &http.Client{Transport: providerTransport(func(req *http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				close(start)
			}
			select {
			case <-req.Context().Done():
				return nil, req.Context().Err()
			case <-release:
				return providerResponse(200, `{"ok":true}`, ""), nil
			}
		})}
		p := newProviderHTTP("fixture", "https://fixture.invalid", "test", client, nil, time.Second)
		first := make(chan error, 1)
		second := make(chan error, 1)
		go func() { _, err := p.get(ctx, "/same", time.Hour, nil); first <- err }()
		<-start
		go func() { _, err := p.get(context.Background(), "/same", time.Hour, nil); second <- err }()
		synctest.Wait()
		cancel()
		if err := <-first; !errors.Is(err, context.Canceled) {
			t.Fatalf("first observer: %v", err)
		}
		close(release)
		if err := <-second; err != nil {
			t.Fatalf("second observer: %v", err)
		}
		if n := calls.Load(); n != 1 {
			t.Fatalf("upstream calls = %d, want 1", n)
		}
	})
}

func TestProviderRateAndRetryDeadlineApplyToDifferentPaths(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		header func(time.Time) string
	}{
		{"429 delta seconds", 429, func(time.Time) string { return "90" }},
		{"503 HTTP date", 503, func(now time.Time) string { return now.Add(90 * time.Second).UTC().Format(http.TimeFormat) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var starts []time.Time
				client := &http.Client{Transport: providerTransport(func(req *http.Request) (*http.Response, error) {
					starts = append(starts, time.Now())
					if req.URL.Path == "/reject" {
						return providerResponse(test.status, "", test.header(time.Now())), nil
					}
					return providerResponse(200, `{}`, ""), nil
				})}
				p := newProviderHTTP("fixture", "https://fixture.invalid", "test", client, nil, 1050*time.Millisecond)
				ctx := context.Background()
				for _, path := range []string{"/one", "/two"} {
					if _, err := p.get(ctx, path, time.Hour, nil); err != nil {
						t.Fatal(err)
					}
				}
				if delta := starts[1].Sub(starts[0]); delta < 1050*time.Millisecond {
					t.Fatalf("provider started too soon: %v", delta)
				}
				if _, err := p.get(ctx, "/reject", time.Hour, nil); !errors.Is(err, ErrUpstream) {
					t.Fatalf("first provider error: %v", err)
				}
				time.Sleep(89 * time.Second)
				if _, err := p.get(ctx, "/other", time.Hour, nil); !errors.Is(err, ErrUpstream) {
					t.Fatalf("cooldown error: %v", err)
				}
				if len(starts) != 3 {
					t.Fatalf("contacted provider during cooldown: %v", starts)
				}
				time.Sleep(2 * time.Second)
				if _, err := p.get(ctx, "/other", time.Hour, nil); err != nil {
					t.Fatal(err)
				}
				if len(starts) != 4 {
					t.Fatalf("did not resume provider: %v", starts)
				}
			})
		})
	}
}

func TestResponseCachePersistsAndEvicts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "catalog.db")
	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	c := NewResponseCache(db.DB)
	now := time.Now().Truncate(time.Millisecond)
	for i := 0; i <= maxCachedProviderEntries; i++ {
		c.put(ctx, "Fixture", fmt.Sprint(i), []byte(`{}`), now.Add(time.Duration(i)*time.Millisecond), time.Hour)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c = NewResponseCache(db.DB)
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM catalog_response_cache WHERE provider = 'Fixture'`).Scan(&count); err != nil || count != maxCachedProviderEntries {
		t.Fatalf("stored entries = %d, err = %v", count, err)
	}
	if old := c.get(ctx, "Fixture", "0", now); old != nil {
		t.Fatal("oldest entry was not evicted")
	}
	if last := c.get(ctx, "Fixture", fmt.Sprint(maxCachedProviderEntries), now); string(last) != "{}" {
		t.Fatalf("persisted value: %q", last)
	}
	if stale := c.get(ctx, "Fixture", fmt.Sprint(maxCachedProviderEntries), now.Add(2*time.Hour)); stale != nil {
		t.Fatal("served expired entry")
	}
}

func TestDeezerSearchKeepsSuccessfulCategoriesOnCooldown(t *testing.T) {
	var seen []string
	httpClient := &http.Client{Transport: providerTransport(func(req *http.Request) (*http.Response, error) {
		seen = append(seen, req.URL.Path)
		switch req.URL.Path {
		case "/search/artist":
			return providerResponse(200, `{"data":[{"id":10,"name":"Fixture Artist"}]}`, ""), nil
		case "/search/album":
			return providerResponse(429, "", "90"), nil
		default:
			return nil, fmt.Errorf("unexpected upstream path: %s", req.URL.Path)
		}
	})}
	client := NewClient("https://fixture.invalid", httpClient)
	client.provider.interval = 0
	results, err := client.Search(context.Background(), "Fixture", 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Artists) != 1 || results.Artists[0].Name != "Fixture Artist" ||
		strings.Join(results.Partial, ",") != "albums,tracks" || len(seen) != 2 {
		t.Fatalf("result = %+v, upstream = %v", results, seen)
	}
}

func TestDeezerSearchStaleFallbackIsExplicitAndBounded(t *testing.T) {
	ctx := t.Context()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cache := NewResponseCache(db.DB)
	storedAt := time.Now().Truncate(time.Millisecond)
	const fixtureURL = "https://fixture.invalid"
	for _, tc := range []struct {
		name      string
		age       time.Duration
		status    int
		body      string
		netErr    error
		cancel    bool
		wantStale bool
		wantFresh bool
	}{
		{name: "fresh cache wins without refresh", age: time.Minute, status: 503, wantFresh: true},
		{name: "fresh network wins after expiry", age: time.Hour, status: 200, body: `{"data":[]}`},
		{name: "429 and cooldown", age: time.Hour, status: 429, wantStale: true},
		{name: "503 and cooldown", age: time.Hour, status: 503, wantStale: true},
		{name: "network failure", age: time.Hour, netErr: io.ErrClosedPipe, wantStale: true},
		{name: "outside grace", age: providerStaleGrace + time.Hour, status: 503},
		{name: "not found", age: time.Hour, status: 404},
		{name: "malformed JSON", age: time.Hour, status: 200, body: `{`},
		{name: "malformed data", age: time.Hour, status: 200, body: `{"data":[12]}`},
		{name: "provider error envelope", age: time.Hour, status: 200, body: `{"error":{"code":800}}`},
		{name: "canceled", age: time.Hour, status: 503, cancel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := fmt.Sprintf("Fixture-%d", strings.Index(tc.name, " ")) + strings.ReplaceAll(tc.name, " ", "-")
			var seen atomic.Int32
			httpClient := &http.Client{Transport: providerTransport(func(*http.Request) (*http.Response, error) {
				seen.Add(1)
				if tc.netErr != nil {
					return nil, tc.netErr
				}
				return providerResponse(tc.status, tc.body, "90"), nil
			})}
			client := NewClientWithCache(fixtureURL, httpClient, cache)
			now := storedAt.Add(tc.age)
			client.provider.interval = 0
			client.provider.now = func() time.Time { return now }
			for _, kind := range []string{"artist", "album", "track"} {
				key := fixtureURL + "/search/" + kind + "?limit=12&q=" + query
				cache.put(ctx, client.provider.name, key, []byte(fmt.Sprintf(`{"data":[{"id":123,"name":%q}]}`, query)), storedAt, 30*time.Minute)
			}
			testCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			if tc.cancel {
				cancel()
			}
			result, err := client.Search(testCtx, query, 12)
			switch {
			case tc.wantStale:
				if err != nil || strings.Join(result.Stale, ",") != "artists,albums,tracks" || len(result.Artists) != 1 || result.Artists[0].Name != query || len(result.Partial) != 0 {
					t.Fatalf("stale result = %+v; err = %v", result, err)
				}
				if tc.status != 0 && seen.Load() != 1 {
					t.Fatalf("provider calls during cooldown = %d, want 1", seen.Load())
				}
			case tc.wantFresh:
				if err != nil || len(result.Stale) != 0 || len(result.Artists) != 1 || seen.Load() != 0 {
					t.Fatalf("fresh cache result = %+v; err = %v; calls = %d", result, err, seen.Load())
				}
			case tc.body == `{"data":[]}`:
				if err != nil || len(result.Stale) != 0 || len(result.Artists) != 0 || seen.Load() != 3 {
					t.Fatalf("fresh network result = %+v; err = %v; calls = %d", result, err, seen.Load())
				}
			default:
				if err == nil || len(result.Stale) != 0 {
					t.Fatalf("expected hard failure without fallback; result = %+v; err = %v", result, err)
				}
			}
		})
	}
}
