// Package database owns the SQLite connection and the embedded schema
// migrations. SQLite is embedded in-process through the pure-Go modernc
// driver, so no CGO toolchain or database server is required.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	// Register the "sqlite" database/sql driver.
	_ "modernc.org/sqlite"
)

// DB wraps *sql.DB with the path it was opened from.
type DB struct {
	*sql.DB
	Path string
}

// Open opens (and creates if needed) the SQLite database at path, applies
// pending migrations and returns a ready-to-use handle.
//
// Connections are deliberately limited to one: SQLite has a single writer and
// serializing access through a small pool avoids SQLITE_BUSY errors. Read
// pools can be introduced later if profiling shows contention.
func Open(ctx context.Context, path string) (*DB, error) {
	if path == "" {
		return nil, fmt.Errorf("database path must not be empty")
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o750); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	dsn := dataSourceName(abs)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if err := Migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return &DB{DB: db, Path: abs}, nil
}

// dataSourceName builds the SQLite URI with the pragmas every connection
// needs. URL encoding keeps paths with spaces or non-ASCII characters safe.
func dataSourceName(absPath string) string {
	query := url.Values{}
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_pragma", "foreign_keys(ON)")
	query.Add("_pragma", "synchronous(NORMAL)")

	u := url.URL{
		Scheme:   "file",
		Path:     filepath.ToSlash(absPath),
		RawQuery: query.Encode(),
	}
	return u.String()
}
