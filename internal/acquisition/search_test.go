package acquisition

import (
	"context"
	"errors"
	"testing"
)

func TestSearchRemoteReturnsProviderCandidates(t *testing.T) {
	manager := &Manager{providers: []SearchProvider{
		&fakeProvider{name: "ytmusic", candidates: []Candidate{
			{URL: "https://music.youtube.com/watch?v=one", Title: "One", Artist: "Artist"},
		}},
		&fakeProvider{name: "soundcloud", candidates: []Candidate{
			{URL: "https://soundcloud.com/one", Title: "Other", Artist: "Artist"},
		}},
	}}
	candidates, err := manager.SearchRemote(context.Background(), "ytmusic", " one ")
	if err != nil {
		t.Fatalf("SearchRemote: %v", err)
	}
	if len(candidates) != 1 || candidates[0].URL != "https://music.youtube.com/watch?v=one" ||
		candidates[0].Provider != "ytmusic" {
		t.Fatalf("candidates = %+v", candidates)
	}
	if _, err := manager.SearchRemote(context.Background(), "unknown", "one"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown source error = %v", err)
	}
	if _, err := manager.SearchRemote(context.Background(), "ytmusic", "  "); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("empty query error = %v", err)
	}
}
