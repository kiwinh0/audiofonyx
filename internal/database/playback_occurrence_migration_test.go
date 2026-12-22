package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestPlaybackOccurrenceMigrationLeavesOldQueueIntact(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "schema31.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE,applied_at TEXT NOT NULL
	) STRICT`); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.version < 32 {
			if err := applyMigration(ctx, db, m); err != nil {
				t.Fatal(err)
			}
		}
	}
	const queue = `["same","other","same"]`
	if _, err := db.ExecContext(ctx, `
		INSERT INTO users (id,username,password_hash,role,created_at)
		VALUES ('owner','fixture','fixture-hash','admin','');
		INSERT INTO user_playback (user_id,device_id,track_ids,current_id,now_playing_id,position_ms,revision,updated_at)
		VALUES ('owner','old-phone',?,'same','same',1234,4,'')`, queue); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var tracks, current string
	var revision, position int
	var index sql.NullInt64
	err = db.QueryRowContext(ctx, `SELECT track_ids,current_id,current_index,position_ms,revision
		FROM user_playback WHERE user_id='owner' AND device_id='old-phone'`).Scan(&tracks, &current, &index, &position, &revision)
	if err != nil || tracks != queue || current != "same" || index.Valid || position != 1234 || revision != 4 {
		t.Fatalf("migration changed legacy queue or guessed an occurrence: index=%v revision=%d err=%v", index, revision, err)
	}
}
