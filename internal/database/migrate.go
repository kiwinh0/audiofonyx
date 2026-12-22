package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type migration struct {
	version int
	name    string
	sql     string
}

// ErrUnsupportedSchema indicates an applied migration this binary cannot
// recognize. An older executable must not start against a newer database.
var ErrUnsupportedSchema = errors.New("unsupported database schema")

// Migrate applies every embedded migration that has not been applied yet.
// Each migration and its bookkeeping row commit in the same transaction, so
// an interrupted run leaves the schema in a consistent state. Unknown applied
// versions are rejected before any embedded migration runs.
func Migrate(ctx context.Context, db *sql.DB) error {
	const createTable = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INTEGER PRIMARY KEY,
			name       TEXT NOT NULL UNIQUE,
			applied_at TEXT NOT NULL
		) STRICT`
	if _, err := db.ExecContext(ctx, createTable); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	if err := checkAppliedMigrations(ctx, db, migrations); err != nil {
		return err
	}

	for _, m := range migrations {
		var exists int
		err := db.QueryRowContext(ctx, `SELECT 1 FROM schema_migrations WHERE version = ?`, m.version).Scan(&exists)
		switch {
		case err == nil:
			continue
		case errors.Is(err, sql.ErrNoRows):
			// Pending migration.
		default:
			return fmt.Errorf("check migration %s: %w", m.name, err)
		}

		if err := applyMigration(ctx, db, m); err != nil {
			return err
		}
	}
	return nil
}

func checkAppliedMigrations(ctx context.Context, db *sql.DB, migrations []migration) error {
	known := make(map[int]struct{}, len(migrations))
	for _, m := range migrations {
		known[m.version] = struct{}{}
	}
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC`)
	if err != nil {
		return fmt.Errorf("read applied migrations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return fmt.Errorf("read applied migration version: %w", err)
		}
		if _, ok := known[version]; !ok {
			return fmt.Errorf("%w: migration %d is unknown to this binary", ErrUnsupportedSchema, version)
		}
	}
	return rows.Err()
}

func applyMigration(ctx context.Context, db *sql.DB, m migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", m.name, err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("apply migration %s: %w", m.name, err)
	}
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
		m.version, m.name, time.Now().UTC().Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("record migration %s: %w", m.name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", m.name, err)
	}
	return nil
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}

	migrations := make([]migration, 0, len(entries))
	seen := make(map[int]string, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		version, err := migrationVersion(entry.Name())
		if err != nil {
			return nil, err
		}
		if previous, ok := seen[version]; ok {
			return nil, fmt.Errorf("duplicate migration version %d: %s and %s", version, previous, entry.Name())
		}
		seen[version] = entry.Name()

		body, err := fs.ReadFile(migrationFS, "migrations/"+entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		migrations = append(migrations, migration{
			version: version,
			name:    entry.Name(),
			sql:     string(body),
		})
	}

	sort.Slice(migrations, func(i, j int) bool { return migrations[i].version < migrations[j].version })
	return migrations, nil
}

// MigrationDigest identifies the exact, ordered set of embedded migrations.
// A native installer may compare it without opening or migrating a database.
func MigrationDigest() (string, error) {
	migrations, err := loadMigrations()
	if err != nil {
		return "", err
	}
	return digestMigrations(migrations), nil
}

// MigrationDigestThrough identifies exactly the prefix maintained by an older
// binary. A supervisor must reject a candidate that rewrites that prefix.
func MigrationDigestThrough(version int) (string, error) {
	migrations, err := loadMigrations()
	if err != nil {
		return "", err
	}
	for i, m := range migrations {
		if m.version == version {
			return digestMigrations(migrations[:i+1]), nil
		}
	}
	return "", fmt.Errorf("migration version %d has no embedded prefix", version)
}

func digestMigrations(migrations []migration) string {
	h := sha256.New()
	for _, m := range migrations {
		// Length prefixes prevent ambiguities across names and SQL bodies.
		fmt.Fprintf(h, "%d:%d:%s:%d:", m.version, len(m.name), m.name, len(m.sql))
		h.Write([]byte(m.sql))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func migrationVersion(name string) (int, error) {
	stem := strings.TrimSuffix(name, ".sql")
	prefix, _, ok := strings.Cut(stem, "_")
	if !ok || prefix == "" {
		return 0, fmt.Errorf("migration %q must be named <version>_<description>.sql", name)
	}
	version, err := strconv.Atoi(prefix)
	if err != nil || version <= 0 {
		return 0, fmt.Errorf("migration %q has an invalid version prefix %q", name, prefix)
	}
	return version, nil
}
