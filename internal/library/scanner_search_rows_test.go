package library

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type pathInspector struct{}

func (pathInspector) Inspect(_ context.Context, path string) (AudioMetadata, error) {
	return AudioMetadata{Title: filepath.Base(path), Artist: "Artist", Album: "Album"}, nil
}

// The search table must hold exactly one row per visible track after tracks
// are added, changed, lost and found again.
func TestScannerSearchRowsStayInStep(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	path := func(i int) string { return filepath.Join(root, fmt.Sprintf("%d.mp3", i)) }
	scanner := NewScanner(store.db, pathInspector{})
	check := func(step string, want int) {
		t.Helper()
		if _, err := scanner.Scan(ctx, []string{root}); err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		var rows, matched int
		if err := store.db.QueryRowContext(ctx, `
			SELECT count(*), count(DISTINCT t.id) FROM tracks_fts f
			LEFT JOIN tracks t ON t.id = f.track_id AND t.missing_at IS NULL`).Scan(&rows, &matched); err != nil {
			t.Fatal(err)
		}
		if rows != want || matched != want {
			t.Fatalf("%s: rows = %d matched = %d, want %d", step, rows, matched, want)
		}
	}
	for i := range 6 {
		writeTestFile(t, path(i), fmt.Sprint(i))
	}
	check("added", 6)
	writeTestFile(t, path(0), "changed content")
	check("changed", 6)
	for i := range 3 {
		if err := os.Remove(path(i)); err != nil {
			t.Fatal(err)
		}
	}
	check("lost", 3)
	for i := range 3 {
		writeTestFile(t, path(i), fmt.Sprint(i))
	}
	check("found again", 6)
}
