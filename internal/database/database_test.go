package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestOpenAppliesMigrationsAndPragmas(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db, err := Open(ctx, filepath.Join(t.TempDir(), "audiofonyx.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	var journalMode string
	if err := db.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	var foreignKeys int
	if err := db.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}

	var migrations int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&migrations); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	want, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if migrations != len(want) || migrations < 27 {
		t.Fatalf("schema_migrations count = %d, want %d", migrations, len(want))
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)`,
		"server.name", `"home"`, "2026-01-01T00:00:00Z",
	); err != nil {
		t.Fatalf("insert setting: %v", err)
	}
	var value string
	if err := db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, "server.name").Scan(&value); err != nil {
		t.Fatalf("select setting: %v", err)
	}
	if value != `"home"` {
		t.Fatalf("setting value = %q, want %q", value, `"home"`)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db, err := Open(ctx, filepath.Join(t.TempDir(), "audiofonyx.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := Migrate(ctx, db.DB); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	var migrations int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&migrations); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	want, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if migrations != len(want) || migrations < 27 {
		t.Fatalf("schema_migrations count = %d after second Migrate, want %d", migrations, len(want))
	}
}

func TestOpenRejectsEmptyPath(t *testing.T) {
	t.Parallel()

	if _, err := Open(context.Background(), ""); err == nil {
		t.Fatal("Open(\"\") returned nil error")
	}
}

func TestMigrationVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		want    int
		wantErr bool
	}{
		{name: "0001_init.sql", want: 1},
		{name: "0042_add_tracks.sql", want: 42},
		{name: "bad.sql", wantErr: true},
		{name: "0_zero.sql", wantErr: true},
	}
	for _, tt := range tests {
		got, err := migrationVersion(tt.name)
		if (err != nil) != tt.wantErr {
			t.Errorf("migrationVersion(%q) error = %v, wantErr %t", tt.name, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("migrationVersion(%q) = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestFavoritesMigrationLeavesUnownedLegacyRowsOutOfPersonalCollections(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Restore the exact pre-0025 schema in a disposable database.
	for _, query := range []string{
		"DROP TRIGGER account_starred_user_cleanup",
		"DROP TRIGGER account_starred_track_cleanup",
		"DROP TRIGGER account_starred_album_cleanup",
		"DROP TRIGGER account_starred_artist_cleanup",
		"DROP TABLE account_starred_items",
		"DELETE FROM schema_migrations WHERE version=25",
		"INSERT INTO starred_items VALUES ('track','legacy-id','2026-01-01T00:00:00Z')",
	} {
		if _, err := db.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	if err := Migrate(ctx, db.DB); err != nil {
		t.Fatal(err)
	}
	var legacy, personal int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM starred_items WHERE item_id='legacy-id'").Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM account_starred_items").Scan(&personal); err != nil {
		t.Fatal(err)
	}
	if legacy != 1 || personal != 0 {
		t.Fatalf("legacy=%d personal=%d", legacy, personal)
	}
}
