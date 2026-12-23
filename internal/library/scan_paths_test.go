package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanEntersARootThatIsASymbolicLink(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	target, other, base := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(target, "disc", "one.mp3"), "one")
	writeTestFile(t, filepath.Join(other, "two.mp3"), "two")
	root := filepath.Join(base, "music")
	if err := os.Symlink(target, root); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(target, "linked")); err != nil {
		t.Fatal(err)
	}
	one := filepath.Join(root, "disc", "one.mp3")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{one: {Title: "One"}}})
	for i := range 2 {
		report, err := scanner.Scan(ctx, []string{root})
		if err != nil || report.Found != 1 || report.Added+report.Unchanged != 1 || report.Missing != 0 {
			t.Fatalf("scan %d = %+v, %v", i, report, err)
		}
	}
	tracks, err := store.TracksFiltered(ctx, TrackFilter{})
	if err != nil || len(tracks) != 1 || tracks[0].FilePath != one {
		t.Fatalf("tracks = %+v, %v; want one at %s", tracks, err, one)
	}
}

func TestScanKeepsEveryDownloadedFormat(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	inspector := fakeInspector{metadata: map[string]AudioMetadata{}}
	scanner := NewScanner(store.db, inspector)
	for _, extension := range []string{".mp3", ".m4a", ".aac", ".ogg", ".oga", ".opus", ".wav", ".flac"} {
		path := filepath.Join(root, "episode"+extension)
		writeTestFile(t, path, extension)
		inspector.metadata[path] = AudioMetadata{Title: extension}
		if _, err := scanner.IndexFile(ctx, path); err != nil {
			t.Fatal(err)
		}
	}
	report, err := scanner.Scan(ctx, []string{root})
	if err != nil || report.Missing != 0 || report.Unchanged != 8 {
		t.Fatalf("scan = %+v, %v", report, err)
	}
}

func TestFileAddedAgainAtAnExcludedPathStays(t *testing.T) {
	ctx := context.Background()
	store, scanner, path, id, _, _ := removalFixture(t)
	paths, err := store.RemoveTrack(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ExcludePaths(ctx, paths); err != nil {
		t.Fatal(err)
	}
	if _, err := scanner.IndexFile(ctx, path); err != nil {
		t.Fatal(err)
	}
	report, err := scanner.Scan(ctx, []string{filepath.Dir(path)})
	if err != nil || report.Missing != 0 || report.Unchanged != 2 {
		t.Fatalf("scan = %+v, %v", report, err)
	}
}

func TestRemoveArtistWithMoreTracksThanSQLiteParameters(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	if _, err := store.db.ExecContext(ctx, `
		INSERT INTO artists (id, name, name_key, created_at) VALUES ('ar', 'Artist', 'artist', '');
		INSERT INTO albums (id, title, title_key, artist_id, created_at) VALUES ('al', 'Album', 'album', 'ar', '');
		WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<33000)
		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at)
		SELECT 't' || i, i || '.mp3', 1, 0, 'x', 'ar', 'al', '', '' FROM n`); err != nil {
		t.Fatal(err)
	}
	if paths, err := store.RemoveArtist(ctx, "ar"); err != nil || len(paths) != 33000 {
		t.Fatalf("removed %d, %v", len(paths), err)
	}
}
