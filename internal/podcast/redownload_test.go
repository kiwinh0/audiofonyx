package podcast

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestEpisodeThatLeftTheLibraryCanBeDownloadedAgain(t *testing.T) {
	env := newPodcastTestEnv(t)
	ctx := env.ctx
	detail, err := env.manager.AddSubscription(ctx, env.server.URL+"/feed.xml")
	if err != nil {
		t.Fatal(err)
	}
	id := detail.Episodes[0].ID
	download := func() Episode {
		t.Helper()
		if _, err := env.manager.DownloadEpisode(ctx, id); err != nil {
			t.Fatalf("DownloadEpisode: %v", err)
		}
		return eventPollEpisode(t, env.store, id, StateReady)
	}
	scan := func() {
		t.Helper()
		if _, err := env.manager.scanner.ScanDirectories(ctx, []library.Directory{{Path: env.root, Kind: library.DirectoryPodcasts}}); err != nil {
			t.Fatal(err)
		}
	}
	gone := func(when string) {
		t.Helper()
		got, err := env.store.GetPodcast(ctx, detail.ID)
		if err != nil {
			t.Fatal(err)
		}
		if episode := got.Episodes[0]; episode.State != StateNew || episode.TrackID != "" || episode.Progress != 0 || got.ReadyCount != 0 {
			t.Fatalf("%s: %+v, %d ready", when, episode, got.ReadyCount)
		}
	}
	// Another file keeps the folder from looking like an unmounted drive.
	if err := os.WriteFile(filepath.Join(env.root, "other.mp3"), []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}

	first := download()
	if err := os.Remove(first.FilePath); err != nil {
		t.Fatal(err)
	}
	scan()
	gone("file deleted")
	second := download()
	if second.TrackID != first.TrackID {
		t.Fatalf("track identity changed: %s, %s", first.TrackID, second.TrackID)
	}

	paths, err := env.tracks.RemoveTrack(ctx, second.TrackID)
	if err != nil {
		t.Fatal(err)
	}
	if err := env.tracks.ExcludePaths(ctx, paths); err != nil {
		t.Fatal(err)
	}
	gone("removed keeping the file")
	if err := os.Remove(second.FilePath); err != nil {
		t.Fatal(err)
	}
	third := download()
	scan()
	if episode, err := env.store.GetEpisode(ctx, id); err != nil || episode.State != StateReady || episode.TrackID != third.TrackID {
		t.Fatalf("after download and scan: %+v, %v", episode, err)
	}
}

func TestParseFeedReadsWesternEncodings(t *testing.T) {
	for _, charset := range []string{"ISO-8859-1", "windows-1252"} {
		feed, err := ParseFeed([]byte(`<?xml version="1.0" encoding="` + charset + `"?><rss><channel><title>Canci` + "\xf3n \x93a\xf1o\x94 \x80" + `</title></channel></rss>`))
		if err != nil || feed.Title != "Canción “año” €" {
			t.Errorf("%s: %q, %v", charset, feed.Title, err)
		}
	}
	if _, err := ParseFeed([]byte(`<?xml version="1.0" encoding="koi8-r"?><rss/>`)); err == nil {
		t.Error("an unknown encoding was read as if it were known")
	}
	if len([]rune(windows1252)) != 32 || strings.ContainsRune(windows1252, 0xFFFD) {
		t.Error("the windows-1252 table must hold 32 characters")
	}
}
