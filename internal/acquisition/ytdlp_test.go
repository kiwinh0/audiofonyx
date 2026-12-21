package acquisition

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSoundCloudProviderMapsSearchEntries(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "yt-dlp")
	script := "#!/bin/sh\n" +
		"if [ \"$5\" != \"scsearch6:Song Artist\" ]; then echo unexpected-query >&2; exit 1; fi\n" +
		"echo '{\"id\":\"123\",\"title\":\"Song\",\"duration\":200.5,\"uploader\":\"Artist\",\"webpage_url\":\"https://soundcloud.com/artist/song\"}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Skipf("cannot create shell script on this platform: %v", err)
	}
	provider := NewSoundCloudProvider(NewYTDLP(bin))
	candidates, err := provider.Search(context.Background(), Query{Title: "Song", Artist: "Artist"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("candidates = %+v", candidates)
	}
	candidate := candidates[0]
	if candidate.Provider != "soundcloud" || candidate.ProviderID != "123" ||
		candidate.Title != "Song" || candidate.Artist != "Artist" ||
		candidate.DurationMs != 200500 ||
		candidate.URL != "https://soundcloud.com/artist/song" {
		t.Fatalf("candidate = %+v", candidate)
	}
}

func TestProviderFromURLRecognisesAdditionalSites(t *testing.T) {
	cases := map[string]string{
		"https://music.youtube.com/watch?v=x":      "ytmusic",
		"https://www.youtube.com/watch?v=x":        "youtube",
		"https://youtu.be/x":                       "youtube",
		"https://soundcloud.com/artist/song":       "soundcloud",
		"https://artist.bandcamp.com/album/record": "bandcamp",
		"https://archive.org/details/recording":    "archive-org",
		"https://example.com/audio.mp3":            "direct",
	}
	for rawURL, want := range cases {
		if got := providerFromURL(rawURL); got != want {
			t.Errorf("providerFromURL(%q) = %q, want %q", rawURL, got, want)
		}
	}
}

func TestAcquisitionAcceptsCredentialFreeMediaURLs(t *testing.T) {
	for _, raw := range []string{"https://media.example/clip.mp3?opaque=fixture", "http://127.0.0.1:8123/clip.mp3"} {
		if _, err := normalizeInput(Input{SourceURL: raw}); err != nil {
			t.Fatalf("supported source format refused: %v", err)
		}
	}
	for _, raw := range []string{"https://user@media.example/clip.mp3", "ftp://media.example/clip.mp3"} {
		if _, err := normalizeInput(Input{SourceURL: raw}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("unsupported source format should be refused: %v", err)
		}
	}
}
