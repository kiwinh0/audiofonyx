package podcast

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestValidateRemoteURLBlocksLocalDestinations(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1/feed.xml",
		"http://localhost:8080/feed.xml",
		"http://[::1]/feed.xml",
		"http://10.1.2.3/feed.xml",
		"http://192.168.1.1/feed.xml",
		"http://169.254.169.254/latest/meta-data",
		"http://100.64.0.1/feed.xml",
		"http://224.0.0.1/feed.xml",
	}
	for _, rawURL := range blocked {
		if err := validateRemoteURL(context.Background(), rawURL, false); !errors.Is(err, ErrBlockedHost) {
			t.Errorf("validateRemoteURL(%q) = %v, want ErrBlockedHost", rawURL, err)
		}
	}
	if err := validateRemoteURL(context.Background(), "http://127.0.0.1/feed.xml", true); err != nil {
		t.Fatalf("private URL with allowPrivate: %v", err)
	}
	if err := validateRemoteURL(context.Background(), "http://8.8.8.8/feed.xml", false); err != nil {
		t.Fatalf("public URL: %v", err)
	}
	if err := validateRemoteURL(context.Background(), "file:///etc/passwd", false); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("file URL error = %v, want ErrInvalidInput", err)
	}
}

func TestGuardedClientBlocksRedirectToPrivateHost(t *testing.T) {
	client := guardHTTPClient(&http.Client{}, false)
	redirect, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/private", nil)
	if err := client.CheckRedirect(redirect, []*http.Request{redirect}); !errors.Is(err, ErrBlockedHost) {
		t.Fatalf("redirect error = %v, want ErrBlockedHost", err)
	}
}

func TestPodcastRedirectPolicy(t *testing.T) {
	client := guardHTTPClient(&http.Client{}, true)
	request := func(raw string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	origin := request("https://publisher.example/feed")
	cdn := request("https://cdn.publisher.example/audio")
	for _, via := range [][]*http.Request{{origin}, {origin, cdn}} {
		target := request("https://cdn.publisher.example/chunk")
		for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Cookie2", "Referer"} {
			target.Header.Set(name, "synthetic")
		}
		target.Header.Set("Accept", "audio/*")
		if err := client.CheckRedirect(target, via); err != nil {
			t.Fatalf("public CDN redirect: %v", err)
		}
		if want := (http.Header{"Accept": {"audio/*"}}); !reflect.DeepEqual(target.Header, want) {
			t.Fatalf("destination must only receive public request headers: %#v", target.Header)
		}
	}
	same := request("https://publisher.example:443/episode")
	same.Header.Set("Authorization", "synthetic")
	if err := client.CheckRedirect(same, []*http.Request{origin}); err != nil || same.Header.Get("Authorization") == "" {
		t.Fatalf("same-origin headers changed, err=%v", err)
	}
	for i, url := range []string{"http://publisher.example/audio", "https://user@publisher.example/audio"} {
		want := []error{errInsecureRedirect, ErrInvalidInput}[i]
		if err := client.CheckRedirect(request(url), []*http.Request{origin}); !errors.Is(err, want) {
			t.Fatalf("redirect policy error=%v want=%v", err, want)
		}
	}
}

func TestPodcastLoopbackTLSStillRequiresTrust(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Fixture</title></channel></rss>`)
	}))
	defer s.Close()
	if _, err := fetchFeed(t.Context(), guardHTTPClient(&http.Client{}, true), s.URL, true); !errors.Is(err, ErrFeed) {
		t.Fatalf("untrusted certificate must fail: %v", err)
	}
	if feed, err := fetchFeed(t.Context(), guardHTTPClient(s.Client(), true), s.URL, true); err != nil || feed.Title != "Fixture" {
		t.Fatalf("trusted fixture should succeed: title=%q err=%v", feed.Title, err)
	}
}
