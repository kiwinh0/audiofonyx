package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestUpgrade26BackfillsMediaKindWithoutChangingIdentity(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", dataSourceName(filepath.Join(t.TempDir(), "old.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	exec := func(statement string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, name TEXT UNIQUE NOT NULL, applied_at TEXT NOT NULL) STRICT`)
	all, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, migration := range all {
		if migration.version > 26 {
			break
		}
		if err := applyMigration(ctx, db, migration); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO settings (key,value,updated_at) VALUES ('library.directories',?,'')`,
		`["/legacy",{"path":"/library","kind":"music"},{"path":"/library/Shows","kind":"podcasts"},{"path":"/library/Shows/Music","kind":"music"}]`)
	exec(`INSERT INTO artists (id,name,name_key,created_at) VALUES ('a','Artist','artist','')`)
	exec(`INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('al','Album','album','a','')`)
	for id, path := range map[string]string{
		"song": "/library/song.mp3", "nested-song": "/library/Shows/Music/song.mp3",
		"nearby-song": "/library/Shows-extra/song.mp3", "legacy-song": "/legacy/song.mp3",
		"folder": "/library/Shows/episode.mp3", "linked": "/moved/episode.mp3",
		"provenance": "/outside/episode.mp3",
	} {
		exec(`INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at)
			VALUES (?,?,193,0,?,'a','al','','')`, id, path, id)
	}
	exec(`INSERT INTO podcasts (id,feed_url,title,created_at,updated_at) VALUES ('pd','https://fixture.invalid','Show','','')`)
	exec(`INSERT INTO podcast_episodes (id,podcast_id,guid,title,enclosure_url,state,track_id,created_at,updated_at)
		VALUES ('ep','pd','guid','Episode','','ready','linked','','')`)
	exec(`INSERT INTO track_sources (track_id,provider,provider_id,url,acquired_at) VALUES ('provenance','podcast','guid','','')`)
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"song": "music", "nested-song": "music", "nearby-song": "music", "legacy-song": "music",
		"folder": "podcast", "linked": "podcast", "provenance": "podcast",
	} {
		var got string
		var bytes int
		if err := db.QueryRowContext(ctx, `SELECT media_kind,file_size FROM tracks WHERE id=?`, id).Scan(&got, &bytes); err != nil || bytes != 193 || got != want {
			t.Fatalf("%s: kind = %q bytes = %d, error = %v; want %s and preserved metadata", id, got, bytes, err, want)
		}
	}
	var linked string
	if err := db.QueryRowContext(ctx, `SELECT track_id FROM podcast_episodes WHERE id='ep'`).Scan(&linked); err != nil || linked != "linked" {
		t.Fatalf("episode track linkage = %q, %v", linked, err)
	}
	var music int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM music_tracks`).Scan(&music); err != nil || music != 4 {
		t.Fatalf("music projection count = %d, %v", music, err)
	}
}
