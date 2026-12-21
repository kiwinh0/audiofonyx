package podcast

import (
	"context"
	"errors"
	"net/http"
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
