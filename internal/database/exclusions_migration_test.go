package database

import (
	"path/filepath"
	"testing"
)

func TestExclusionsOfTracksAddedAgainAreCleared(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `
		DELETE FROM schema_migrations WHERE version = 35;
		INSERT INTO artists (id, name, name_key, created_at) VALUES ('ar', 'A', 'a', '');
		INSERT INTO albums (id, title, title_key, artist_id, created_at) VALUES ('al', 'B', 'b', 'ar', '');
		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at, missing_at)
		VALUES ('t', '/m/again.mp3', 1, 0, 'x', 'ar', 'al', '', '', 'then');
		INSERT INTO library_exclusions VALUES ('/m/again.mp3', ''), ('/m/removed.mp3', '')`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db.DB); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var left string
	if err := db.QueryRowContext(ctx, `SELECT group_concat(path) FROM library_exclusions`).Scan(&left); err != nil || left != "/m/removed.mp3" {
		t.Fatalf("exclusions left = %q, %v", left, err)
	}
}
