package database

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateRejectsUnknownSchemaBeforeApplyingPendingChanges(t *testing.T) {
	migrations, err := loadMigrations()
	if err != nil || len(migrations) < 2 {
		t.Fatalf("load fixture migrations: %v", err)
	}
	ctx := t.Context()
	for _, tc := range []struct {
		name    string
		version int
	}{
		{"newer than this binary", migrations[len(migrations)-1].version + 1},
		{"unknown older entry", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fixture.db")
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			if _, err := db.ExecContext(ctx, `
				CREATE TABLE schema_migrations (
					version INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE, applied_at TEXT NOT NULL
				) STRICT`); err != nil {
				t.Fatal(err)
			}
			if err := applyMigration(ctx, db, migrations[0]); err != nil {
				t.Fatal(err)
			}
			if _, err := db.ExecContext(ctx, `
				INSERT INTO settings (key,value,updated_at) VALUES ('fixture','unchanged','');
				INSERT INTO schema_migrations (version,name,applied_at) VALUES (?,'unknown-fixture','')`, tc.version); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := Migrate(ctx, db); !errors.Is(err, ErrUnsupportedSchema) {
				t.Fatalf("wanted unsupported schema, got %v", err)
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("refusing unsupported schema changed database bytes: %v", err)
			}

			// Verify the production database entry point also refuses to start.
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			started, err := Open(ctx, path)
			if started != nil {
				defer started.Close()
			}
			if !errors.Is(err, ErrUnsupportedSchema) || started != nil {
				t.Fatalf("database entry point started with unsupported schema: %v", err)
			}
			db, err = sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)

			// A supported, genuinely older history still advances normally.
			if _, err := db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version=?`, tc.version); err != nil {
				t.Fatal(err)
			}
			if err := Migrate(ctx, db); err != nil {
				t.Fatalf("supported existing schema did not migrate: %v", err)
			}
			var count int
			if err := db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil || count != len(migrations) {
				t.Fatalf("migration ledger count=%d, want=%d, err=%v", count, len(migrations), err)
			}
			var value string
			if err := db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='fixture'`).Scan(&value); err != nil || value != "unchanged" {
				t.Fatalf("existing data was not preserved: %q, err=%v", value, err)
			}
		})
	}
}
