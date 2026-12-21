package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeInspector struct {
	metadata map[string]AudioMetadata
	failures map[string]bool
}

func (f fakeInspector) Inspect(_ context.Context, path string) (AudioMetadata, error) {
	if f.failures[path] {
		return AudioMetadata{}, errors.New("simulated failure")
	}
	meta, ok := f.metadata[path]
	if !ok {
		return AudioMetadata{}, errors.New("no fake metadata")
	}
	return meta, nil
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestScannerBuildsCatalogueAndSearch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, _ := openTestDB(t)
	db := store.db
	root := t.TempDir()

	one := filepath.Join(root, "one.mp3")
	two := filepath.Join(root, "two.flac")
	three := filepath.Join(root, "sub", "three.m4a")
	writeTestFile(t, one, "one")
	writeTestFile(t, two, "two")
	writeTestFile(t, three, "three")
	writeTestFile(t, filepath.Join(root, "notes.txt"), "ignore me")
	writeTestFile(t, filepath.Join(root, ".hidden.mp3"), "ignore me")
	writeTestFile(t, filepath.Join(root, ".cache", "hidden.mp3"), "ignore me")

	metadata := map[string]AudioMetadata{
		one: {
			Title: "Alpha", Artist: "The Artist", AlbumArtist: "The Artist", Album: "First Album",
			Year: "2020", TrackNumber: 1, DiscNumber: 1, DurationMs: 1000, Codec: "mp3",
			Bitrate: 192000, SampleRate: 44100, Channels: 2, HasCover: true,
		},
		two: {
			Title: "Beta", Artist: "The Artist", AlbumArtist: "The Artist", Album: "First Album",
			TrackNumber: 2, DiscNumber: 1, DurationMs: 2000, Codec: "flac",
			Bitrate: 900000, SampleRate: 44100, Channels: 2,
		},
		three: {
			Title: "Canción", Artist: "Another Artist", Album: "Second Album",
			Year: "2021", DurationMs: 3000, Codec: "aac",
		},
	}
	scanner := NewScanner(db, fakeInspector{metadata: metadata})

	report, err := scanner.Scan(ctx, []string{root})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.Found != 3 || report.Added != 3 || report.Failed != 0 {
		t.Fatalf("scan report = %+v, want 3 found / 3 added", report)
	}

	stats, err := store.Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if stats.Tracks != 3 || stats.Albums != 2 || stats.Artists != 2 {
		t.Fatalf("stats = %+v, want 3 tracks / 2 albums / 2 artists", stats)
	}

	artists, err := store.Artists(ctx)
	if err != nil {
		t.Fatalf("Artists: %v", err)
	}
	if len(artists) != 2 || artists[0].Name != "Another Artist" || artists[1].TrackCount != 2 {
		t.Fatalf("artists = %+v", artists)
	}

	albums, err := store.Albums(ctx, "", 50, 0)
	if err != nil {
		t.Fatalf("Albums: %v", err)
	}
	if len(albums) != 2 {
		t.Fatalf("albums = %+v, want 2", albums)
	}
	var firstAlbumID, artistID string
	for _, album := range albums {
		if album.Title == "First Album" {
			firstAlbumID = album.ID
			artistID = album.ArtistID
			if album.TrackCount != 2 || !album.HasCover || album.Artist != "The Artist" {
				t.Fatalf("first album = %+v", album)
			}
		}
	}
	if firstAlbumID == "" {
		t.Fatal("First Album not found")
	}

	album, err := store.Album(ctx, firstAlbumID)
	if err != nil {
		t.Fatalf("Album: %v", err)
	}
	if len(album.Tracks) != 2 || album.Tracks[0].Title != "Alpha" || album.Tracks[1].Title != "Beta" {
		t.Fatalf("album tracks = %+v", album.Tracks)
	}

	filtered, err := store.Albums(ctx, artistID, 50, 0)
	if err != nil || len(filtered) != 1 || filtered[0].Title != "First Album" {
		t.Fatalf("artist-filtered albums = %+v, err = %v", filtered, err)
	}

	results, err := store.Search(ctx, "alpha", 10)
	if err != nil {
		t.Fatalf("Search alpha: %v", err)
	}
	if len(results.Tracks) != 1 || results.Tracks[0].Title != "Alpha" {
		t.Fatalf("search alpha tracks = %+v", results.Tracks)
	}

	results, err = store.Search(ctx, "first", 10)
	if err != nil {
		t.Fatalf("Search first: %v", err)
	}
	if len(results.Albums) != 1 || results.Albums[0].Title != "First Album" {
		t.Fatalf("search first albums = %+v", results.Albums)
	}
	if len(results.Tracks) != 2 {
		t.Fatalf("search first tracks = %+v, want 2", results.Tracks)
	}

	results, err = store.Search(ctx, "cancion", 10)
	if err != nil {
		t.Fatalf("Search cancion: %v", err)
	}
	if len(results.Tracks) != 1 || results.Tracks[0].Title != "Canción" {
		t.Fatalf("diacritic search tracks = %+v", results.Tracks)
	}

	results, err = store.Search(ctx, "!!!", 10)
	if err != nil {
		t.Fatalf("punctuation-only Search: %v", err)
	}
	if len(results.Tracks) != 0 {
		t.Fatalf("punctuation-only search tracks = %+v, want none", results.Tracks)
	}

	if _, err := store.Album(ctx, "al_missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing album error = %v, want ErrNotFound", err)
	}
}

func TestScannerStoresChromaprintFingerprint(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	one := filepath.Join(root, "one.mp3")
	writeTestFile(t, one, "one")
	meta := map[string]AudioMetadata{
		one: {Title: "Alpha", Artist: "The Artist", AlbumArtist: "The Artist", Album: "First Album", DurationMs: 1000, Codec: "mp3"},
	}
	scanner := NewScanner(store.db, fakeInspector{metadata: meta})
	scanner.SetFingerprinter(NewFingerprinter(writeFakeFPCalc(t)))
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := store.db.QueryRow(`SELECT id FROM tracks WHERE file_path = ?`, one).Scan(&id); err != nil {
		t.Fatal(err)
	}
	track, err := store.Track(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if track.Fingerprint != "AQADtEmi" {
		t.Fatalf("fingerprint = %q, want AQADtEmi", track.Fingerprint)
	}
}

func TestScannerUpdatesAndMarksMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()

	one := filepath.Join(root, "one.mp3")
	two := filepath.Join(root, "two.flac")
	writeTestFile(t, one, "one")
	writeTestFile(t, two, "two")
	metadata := map[string]AudioMetadata{
		one: {Title: "Alpha", Artist: "The Artist", Album: "First Album"},
		two: {Title: "Beta", Artist: "The Artist", Album: "First Album", TrackNumber: 2},
	}
	scanner := NewScanner(store.db, fakeInspector{metadata: metadata})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("first Scan: %v", err)
	}

	report, err := scanner.Scan(ctx, []string{root})
	if err != nil {
		t.Fatalf("second Scan: %v", err)
	}
	if report.Unchanged != 2 || report.Updated != 0 || report.Added != 0 {
		t.Fatalf("second scan report = %+v, want 2 unchanged", report)
	}

	if err := os.Remove(one); err != nil {
		t.Fatalf("remove track: %v", err)
	}
	writeTestFile(t, two, "changed content")
	metadata[two] = AudioMetadata{Title: "Beta Updated", Artist: "The Artist", Album: "First Album", TrackNumber: 2}

	report, err = scanner.Scan(ctx, []string{root})
	if err != nil {
		t.Fatalf("third Scan: %v", err)
	}
	if report.Missing != 1 || report.Updated != 1 || report.Found != 1 {
		t.Fatalf("third scan report = %+v", report)
	}
	stats, _ := store.Stats(ctx)
	if stats.Tracks != 1 {
		t.Fatalf("tracks after removal = %d, want 1", stats.Tracks)
	}
	results, _ := store.Search(ctx, "alpha", 10)
	if len(results.Tracks) != 0 {
		t.Fatalf("missing track still searchable: %+v", results.Tracks)
	}
	results, _ = store.Search(ctx, "updated", 10)
	if len(results.Tracks) != 1 || results.Tracks[0].Title != "Beta Updated" {
		t.Fatalf("updated track search = %+v", results.Tracks)
	}

	writeTestFile(t, one, "one")
	metadata[one] = AudioMetadata{Title: "Alpha", Artist: "The Artist", Album: "First Album"}
	report, err = scanner.Scan(ctx, []string{root})
	if err != nil {
		t.Fatalf("fourth Scan: %v", err)
	}
	if report.Updated != 1 || report.Unchanged != 1 || report.Added != 0 || report.Missing != 0 {
		t.Fatalf("fourth scan report = %+v", report)
	}
	stats, _ = store.Stats(ctx)
	if stats.Tracks != 2 {
		t.Fatalf("tracks after restore = %d, want 2", stats.Tracks)
	}
	results, _ = store.Search(ctx, "alpha", 10)
	if len(results.Tracks) != 1 {
		t.Fatalf("restored track not searchable")
	}
}

func TestScannerCountsFailedFiles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	bad := filepath.Join(root, "bad.mp3")
	good := filepath.Join(root, "good.mp3")
	writeTestFile(t, bad, "bad")
	writeTestFile(t, good, "good")

	scanner := NewScanner(store.db, fakeInspector{
		metadata: map[string]AudioMetadata{good: {Title: "Good", Artist: "A", Album: "B"}},
		failures: map[string]bool{bad: true},
	})
	report, err := scanner.Scan(ctx, []string{root})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.Failed != 1 || report.Added != 1 || report.Found != 2 {
		t.Fatalf("scan report = %+v", report)
	}
}

func TestScanManagerRejectsEmptyDirectories(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, dirs := openTestDB(t)
	manager := NewScanManager(ctx, NewScanner(store.db, fakeInspector{}), dirs)

	if _, err := manager.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		status := manager.Status()
		if status.State == ScanStateFailed {
			if status.Error == "" {
				t.Fatal("failed scan has no error message")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("scan manager did not fail when no directories were configured")
}
