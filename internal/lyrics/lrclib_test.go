package lyrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchLyrics(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("track_name") != "From The Start" {
			t.Errorf("track_name = %q", r.URL.Query().Get("track_name"))
		}
		_, _ = w.Write([]byte(`{"plainLyrics":"Don't you notice how...","syncedLyrics":"[00:00.00] Don't you notice"}`))
	}))
	t.Cleanup(server.Close)
	client := newClient(server.URL, server.Client())
	lyrics, err := client.Fetch(context.Background(), "From The Start", "Laufey", "Bewitched", 214000)
	if err != nil {
		t.Fatal(err)
	}
	if lyrics.Source != "lrclib" || lyrics.Plain == "" || lyrics.Synced == "" {
		t.Fatalf("lyrics = %+v", lyrics)
	}
}

func TestFetchLyricsNotFound(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	client := newClient(server.URL, server.Client())
	lyrics, err := client.Fetch(context.Background(), "No Such Song", "Nobody", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if lyrics.Source != "" || lyrics.Plain != "" {
		t.Fatalf("lyrics = %+v", lyrics)
	}
}
