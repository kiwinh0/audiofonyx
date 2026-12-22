package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScannerKeepsPodcastIdentityAcrossMusicRootMove(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	podcastDir := filepath.Join(root, "Podcasts")
	episode := filepath.Join(podcastDir, "episode.mp3")
	moved := filepath.Join(root, "renamed.mp3")
	writeTestFile(t, episode, "synthetic episode")
	metadata := AudioMetadata{Title: "Test episode", Artist: "Host", Album: "Show", Genre: "Spoken", Year: "2026"}
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{episode: metadata, moved: metadata}})
	roots := []Directory{{Path: root, Kind: DirectoryMusic}, {Path: podcastDir, Kind: DirectoryPodcasts}}
	if report, err := scanner.ScanDirectories(ctx, roots); err != nil || report.Added != 1 {
		t.Fatalf("initial scan: %+v %v", report, err)
	}
	var id string
	if err := store.db.QueryRowContext(ctx, "SELECT id FROM tracks WHERE file_path = ?", episode).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if track, err := store.Track(ctx, id); err != nil || track.MediaKind != "podcast" {
		t.Fatalf("classification: %+v %v", track, err)
	}
	if err := store.AddTrackSource(ctx, id, "podcast", "guid", "https://fixture.invalid"); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(episode, moved); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		report, err := scanner.ScanDirectories(ctx, roots)
		if err != nil || report.Added != 0 || report.Missing != 0 || report.Failed != 0 {
			t.Fatalf("scan %d: %+v %v", i, report, err)
		}
	}
	track, err := store.Track(ctx, id)
	if err != nil || track.MediaKind != "podcast" || track.FilePath != moved {
		t.Fatalf("moved track: %+v %v", track, err)
	}
	if facets, err := store.Facets(ctx); err != nil || len(facets.Genres) != 0 || len(facets.Years) != 0 {
		t.Fatalf("podcast leaked into facets: %+v %v", facets, err)
	}
	if tracks, err := store.RandomTracks(ctx, "", 0, 0, 10); err != nil || len(tracks) != 0 {
		t.Fatalf("podcast leaked into random songs: %+v %v", tracks, err)
	}
}

func TestRemoveMusicGroupPreservesEpisodesWithSharedTags(t *testing.T) {
	for _, byArtist := range []bool{false, true} {
		ctx := context.Background()
		store, _ := openTestDB(t)
		song := filepath.Join(t.TempDir(), "song.mp3")
		episode := filepath.Join(t.TempDir(), "episode.mp3")
		writeTestFile(t, song, "music")
		writeTestFile(t, episode, "spoken")
		meta := AudioMetadata{Title: "Shared tags", Artist: "Host", Album: "Show"}
		scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{song: meta, episode: meta}})
		songID, err := scanner.IndexFile(ctx, song)
		if err != nil {
			t.Fatal(err)
		}
		episodeID, err := scanner.IndexPodcastFile(ctx, episode)
		if err != nil {
			t.Fatal(err)
		}
		row, err := store.Track(ctx, songID)
		if err != nil {
			t.Fatal(err)
		}
		remove := store.RemoveAlbum
		id := row.AlbumID
		if byArtist {
			remove, id = store.RemoveArtist, row.ArtistID
		}
		paths, err := remove(ctx, id)
		if err != nil || len(paths) != 1 || paths[0] != song {
			t.Fatalf("group removal targeted %v: %v", paths, err)
		}
		if track, err := store.Track(ctx, episodeID); err != nil || track.FilePath != episode || track.MediaKind != "podcast" {
			t.Fatalf("episode lost after group removal: %+v %v", track, err)
		}
	}
}
