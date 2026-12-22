package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMediaTokenMigrationPreservesPreexistingRows(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "previous.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE, applied_at TEXT NOT NULL) STRICT;
	`); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.version >= 30 {
			break
		}
		if err := applyMigration(ctx, db, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO users (id,username,password_hash,role,created_at)
		VALUES ('fixture-user','fixture','fixture-hash','admin','2025-01-01T00:00:00Z');
		INSERT INTO api_tokens (id,user_id,label,token_hash,created_at)
		VALUES ('fixture-token','fixture-user','old client','stored-fixture-token-hash','2025-01-01T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var user, hash, scope string
	var expires sql.NullString
	err = db.QueryRowContext(ctx, `SELECT user_id,token_hash,scope,expires_at FROM api_tokens WHERE id='fixture-token'`).
		Scan(&user, &hash, &scope, &expires)
	if err != nil || user != "fixture-user" || hash != "stored-fixture-token-hash" || scope != "legacy" || expires.Valid {
		t.Fatal("migration changed existing API token ownership, hash or lifetime")
	}
}
