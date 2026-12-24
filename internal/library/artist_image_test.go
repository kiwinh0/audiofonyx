package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestArtistImage(t *testing.T) {
	const png = "\x89PNG\r\n\x1a\n0000"
	store, _ := openTestDB(t)
	store.EnableCoverCache(t.TempDir())
	ctx := context.Background()
	root := t.TempDir()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := store.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for id, name := range map[string]string{"own": "Lia", "web": "Faros"} {
		exec(`INSERT INTO artists (id, name, name_key, created_at) VALUES (?, ?, ?, '2026-01-01')`, id, name, name)
	}
	album := filepath.Join(root, "Lia", "Costa")
	if err := os.MkdirAll(album, 0o750); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO albums (id, artist_id, title, title_key, created_at) VALUES ('al', 'own', 'Costa', 'costa', '2026-01-01')`)
	exec(`INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at)
		VALUES ('t1', ?, 1, 1, 'Sal', 'own', 'al', '2026-01-01', '2026-01-01')`, filepath.Join(album, "1.mp3"))

	calls := 0
	source := func(context.Context, string) ([]byte, string, error) {
		calls++
		return []byte(png), "image/png", nil
	}
	for range 2 {
		if _, _, err := store.ArtistImage(ctx, "web", source); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("source asked %d times, want 1", calls)
	}

	calls = 0
	none := func(context.Context, string) ([]byte, string, error) { calls++; return nil, "", ErrNoPicture }
	for range 2 {
		if _, _, err := store.ArtistImage(ctx, "own", none); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("a missing photo was asked %d times, want 1", calls)
	}
	// A file at the root of the library stands for nobody; one in the folder
	// named like the artist wins over everything else.
	for _, dir := range []string{root, filepath.Join(root, "Lia")} {
		if _, _, err := store.ArtistImage(ctx, "own", nil); !errors.Is(err, ErrNotFound) {
			t.Fatalf("before %s: %v", dir, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "artist.jpg"), []byte(png), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, contentType, err := store.ArtistImage(ctx, "own", nil); err != nil || contentType != "image/png" {
		t.Fatalf("folder picture: %q %v", contentType, err)
	}
}
