package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScannerKeepsTrackIDWhenFileMoves(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	oldPath := filepath.Join(root, "old.mp3")
	writeTestFile(t, oldPath, "same audio bytes")
	metadata := map[string]AudioMetadata{
		oldPath: {Title: "Moved", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"},
	}
	scanner := NewScanner(store.db, fakeInspector{metadata: metadata})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("first scan: %v", err)
	}
	found, err := store.Search(ctx, "moved", 10)
	if err != nil || len(found.Tracks) != 1 {
		t.Fatalf("find before move: %+v %v", found.Tracks, err)
	}
	originalID := found.Tracks[0].ID

	newPath := filepath.Join(root, "nested", "renamed.mp3")
	if err := os.MkdirAll(filepath.Dir(newPath), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		t.Fatalf("rename: %v", err)
	}
	metadata[newPath] = metadata[oldPath]
	delete(metadata, oldPath)
	report, err := scanner.Scan(ctx, []string{root})
	if err != nil {
		t.Fatalf("scan after move: %v", err)
	}
	if report.Updated != 1 || report.Added != 0 || report.Missing != 0 {
		t.Fatalf("report after move = %+v", report)
	}
	found, err = store.Search(ctx, "moved", 10)
	if err != nil || len(found.Tracks) != 1 || found.Tracks[0].ID != originalID {
		t.Fatalf("track after move = %+v err=%v, want ID %s", found.Tracks, err, originalID)
	}
	var path string
	if err := store.db.QueryRow(`SELECT file_path FROM tracks WHERE id = ?`, originalID).Scan(&path); err != nil {
		t.Fatalf("read moved path: %v", err)
	}
	if path != newPath {
		t.Fatalf("file path = %q, want %q", path, newPath)
	}
	var active int
	if err := store.db.QueryRow(`SELECT count(*) FROM tracks WHERE missing_at IS NULL`).Scan(&active); err != nil || active != 1 {
		t.Fatalf("active tracks = %d, %v", active, err)
	}
}

func TestScannerKeepsDuplicateContentAsSeparateTracks(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	first := filepath.Join(root, "first.mp3")
	second := filepath.Join(root, "second.mp3")
	writeTestFile(t, first, "duplicate bytes")
	metadata := map[string]AudioMetadata{
		first: {Title: "Original", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"},
	}
	scanner := NewScanner(store.db, fakeInspector{metadata: metadata})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("first scan: %v", err)
	}
	data, err := os.ReadFile(first)
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	writeTestFile(t, second, string(data))
	metadata[second] = AudioMetadata{Title: "Copy", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"}
	report, err := scanner.Scan(ctx, []string{root})
	if err != nil || report.Added != 1 || report.Missing != 0 {
		t.Fatalf("duplicate scan = %+v %v", report, err)
	}
	if stats, _ := store.Stats(ctx); stats.Tracks != 2 {
		t.Fatalf("duplicate content collapsed into %d tracks", stats.Tracks)
	}
}

func TestScannerBackfillsContentHashOnUnchangedFile(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	path := filepath.Join(root, "track.mp3")
	writeTestFile(t, path, "hash me")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		path: {Title: "Hash Me", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"},
	}})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("first scan: %v", err)
	}
	if _, err := store.db.Exec(`UPDATE tracks SET content_hash = ''`); err != nil {
		t.Fatalf("clear hash: %v", err)
	}
	report, err := scanner.Scan(ctx, []string{root})
	if err != nil || report.Unchanged != 1 {
		t.Fatalf("backfill scan = %+v %v", report, err)
	}
	var hash string
	if err := store.db.QueryRow(`SELECT content_hash FROM tracks`).Scan(&hash); err != nil || len(hash) != 64 {
		t.Fatalf("content hash = %q, %v", hash, err)
	}
}
