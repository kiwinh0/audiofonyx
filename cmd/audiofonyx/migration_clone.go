package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
)

// verifyMigrationClone migrates an explicitly prepared private clone. It
// does not open the normal application data directory or start background jobs.
func verifyMigrationClone(path string, stdout io.Writer) error {
	parent := filepath.Dir(path)
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Base(path) != "candidate.db" ||
		!strings.HasPrefix(filepath.Base(parent), "audiofonyx-migration-") {
		return errors.New("migration verification requires a private candidate.db clone")
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path {
		return errors.New("migration verification requires an existing path without symlinks")
	}
	dir, err := os.Lstat(parent)
	if err != nil || !dir.IsDir() || dir.Mode().Perm() != 0o700 || !ownedCloneFile(dir, false) {
		return errors.New("migration clone directory must be private")
	}
	file, err := os.Lstat(path)
	if err != nil || !file.Mode().IsRegular() || file.Mode().Perm() != 0o600 || file.Size() == 0 || !ownedCloneFile(file, true) {
		return errors.New("migration clone must be an existing private SQLite file")
	}
	for _, sidecar := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + sidecar); !errors.Is(err, os.ErrNotExist) {
			return errors.New("migration clone must have no SQLite sidecars")
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	db, err := database.Open(ctx, path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	rows, err := db.QueryContext(ctx, "PRAGMA quick_check")
	if err != nil {
		return err
	}
	var checked bool
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil || result != "ok" {
			_ = rows.Close()
			return errors.New("migrated clone failed SQLite integrity check")
		}
		checked = true
	}
	rowErr := rows.Err()
	_ = rows.Close()
	if rowErr != nil || !checked {
		return errors.New("could not check migrated clone")
	}
	var schema int
	if err := db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&schema); err != nil {
		return fmt.Errorf("read migrated clone schema: %w", err)
	}
	if err := db.Close(); err != nil {
		return err
	}
	digest, err := database.MigrationDigest()
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(struct {
		Schema int    `json:"schema"`
		Digest string `json:"migration_sha256"`
	}{schema, digest})
}

func ownedCloneFile(info os.FileInfo, singleLink bool) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid()) && (!singleLink || stat.Nlink == 1)
}
