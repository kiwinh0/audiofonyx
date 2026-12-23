package updater

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Installing a verified release in place of the running binary. Nothing the
// server depends on is touched until the last step, so a failure before it
// leaves the installation as it was:
//
//  1. The binary is extracted beside the running one, which makes the final
//     rename atomic, and run with --version: one that cannot start here, or is
//     not the version asked for, stops the update.
//  2. The database is copied beside itself and the copy is checked, because the
//     new version may change it on its first start.
//  3. The running binary is kept as .old, and the new one is renamed over it.

const (
	maxBinary = 512 << 20
	// The newest copies of the database that are kept, counting those that
	// install.sh takes: both use the same names.
	databaseCopies = 3
	copySuffix     = ".backup-"
)

var (
	ErrUnusable = errors.New("the new binary cannot be used here")
	ErrBackup   = errors.New("the database could not be copied")
)

type selfInstall struct {
	executable string
	db         *sql.DB
	restart    func()
}

// WithSelfInstall lets the server replace its own binary. restart is called
// once the new one is in place.
func (s *Service) WithSelfInstall(executable string, db *sql.DB, restart func()) *Service {
	s.self = &selfInstall{executable: executable, db: db, restart: restart}
	s.managedApply, s.stableApply, s.schemaMigration = true, true, false
	return s
}

func (i *selfInstall) install(ctx context.Context, archive, tag string, report func(step string)) error {
	report(stepCheck)
	staged := i.executable + ".new"
	if err := os.Remove(staged); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	defer os.Remove(staged)
	if err := extractBinary(archive, staged); err != nil {
		return fmt.Errorf("extract the new binary: %w", err)
	}
	if err := reportsVersion(ctx, staged, tag); err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	report(stepInstall)
	if err := copyDatabase(ctx, i.db); err != nil {
		return fmt.Errorf("%w: %w", ErrBackup, err)
	}
	old := i.executable + ".old"
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Link(i.executable, old); err != nil {
		return fmt.Errorf("keep the current binary: %w", err)
	}
	return os.Rename(staged, i.executable)
}

func extractBinary(archive, target string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	bundle := tar.NewReader(unzipped)
	for {
		header, err := bundle.Next()
		if err != nil {
			return err // io.EOF: the bundle has no binary
		}
		if header.Name != "audiofonyx" || header.Typeflag != tar.TypeReg {
			continue
		}
		if header.Size < 1 || header.Size > maxBinary {
			return errors.New("unexpected binary size")
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		_, err = io.CopyN(out, bundle, header.Size)
		return errors.Join(err, out.Sync(), out.Close())
	}
}

func reportsVersion(ctx context.Context, binary, tag string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, "--version").Output()
	if err != nil {
		return fmt.Errorf("the new binary does not run on this machine: %w", err)
	}
	if fields := strings.Fields(string(out)); len(fields) < 2 || fields[0] != "Audiofonyx" || fields[1] != tag {
		return errors.New("the new binary is not the version requested")
	}
	return nil
}

// copyDatabase uses VACUUM INTO because the file alone lacks what is still in
// the write-ahead log of a database in use.
func copyDatabase(ctx context.Context, db *sql.DB) error {
	var file string
	if err := db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&file); err != nil {
		return err
	}
	if file == "" {
		return errors.New("the database has no file")
	}
	target := file + copySuffix + time.Now().Format("20060102-150405")
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, target); err != nil {
		_ = os.Remove(target)
		return err
	}
	if err := errors.Join(os.Chmod(target, 0o600), checkCopy(ctx, target)); err != nil {
		_ = os.Remove(target)
		return err
	}
	pruneCopies(file)
	return nil
}

func checkCopy(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err := db.QueryRowContext(ctx, `PRAGMA quick_check`).Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("the copy is damaged")
	}
	return nil
}

func pruneCopies(database string) {
	found, _ := filepath.Glob(database + copySuffix + "[0-9]*")
	var copies []string
	for _, path := range found {
		if !strings.HasSuffix(path, "-wal") && !strings.HasSuffix(path, "-shm") {
			copies = append(copies, path)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(copies))) // the name ends in the date
	for _, path := range copies[min(databaseCopies, len(copies)):] {
		for _, suffix := range []string{"", "-wal", "-shm"} {
			_ = os.Remove(path + suffix)
		}
	}
}
