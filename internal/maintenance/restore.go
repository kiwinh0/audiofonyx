package maintenance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/kiwinho/audiofonyx/internal/database"
)

var ErrInvalidBackup = errors.New("maintenance: invalid sqlite backup")

const pendingRestoreFilename = "restore-pending.json"

type pendingRestore struct {
	Backup      string    `json:"backup"`
	RequestedAt time.Time `json:"requested_at"`
}

type BackupVerification struct {
	Name          string `json:"name"`
	IntegrityOK   bool   `json:"integrity_ok"`
	Detail        string `json:"detail,omitempty"`
	SchemaVersion int    `json:"schema_version"`
	SHA256        string `json:"sha256"`
}

func validBackupName(name string) bool {
	return name != "" && name == filepath.Base(name) && !strings.ContainsAny(name, `/\`) &&
		strings.HasSuffix(name, ".db") && !strings.HasPrefix(name, ".")
}

func openReadOnlySQLite(ctx context.Context, path string) (*sql.DB, error) {
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	query := dsn.Query()
	query.Set("mode", "ro")
	dsn.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func verifyBackupPath(ctx context.Context, name, path string) (BackupVerification, error) {
	sum, err := fileSHA256(path)
	if err != nil {
		return BackupVerification{}, err
	}
	db, err := openReadOnlySQLite(ctx, path)
	if err != nil {
		return BackupVerification{}, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
	}
	defer db.Close()
	var integrity string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&integrity); err != nil {
		return BackupVerification{}, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
	}
	verification := BackupVerification{Name: name, IntegrityOK: integrity == "ok", Detail: integrity, SHA256: sum}
	if verification.IntegrityOK {
		// SQLite reports an empty file as intact, so also require our schema.
		err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).
			Scan(&verification.SchemaVersion)
		if err != nil || verification.SchemaVersion == 0 {
			verification.IntegrityOK = false
			verification.Detail = "the file does not contain an Audiofonyx database"
		}
	}
	return verification, nil
}

func (m *Manager) VerifyBackup(ctx context.Context, name string) (BackupVerification, error) {
	path, err := m.BackupPath(name)
	if err != nil {
		return BackupVerification{}, err
	}
	return verifyBackupPath(ctx, name, path)
}

func pendingRestorePath(dataDir string) string {
	return filepath.Join(dataDir, pendingRestoreFilename)
}

func readPendingRestore(dataDir string) (pendingRestore, error) {
	data, err := os.ReadFile(pendingRestorePath(dataDir))
	if err != nil {
		return pendingRestore{}, err
	}
	var request pendingRestore
	if err := json.Unmarshal(data, &request); err != nil {
		return pendingRestore{}, fmt.Errorf("read pending restore: %w", err)
	}
	if !validBackupName(request.Backup) {
		return pendingRestore{}, ErrInvalid
	}
	return request, nil
}

func PendingRestoreName(dataDir string) (string, error) {
	request, err := readPendingRestore(dataDir)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return request.Backup, nil
}

func CancelPendingRestore(dataDir string) error {
	err := os.Remove(pendingRestorePath(dataDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (m *Manager) CancelPendingRestore() error {
	return CancelPendingRestore(m.dataDir)
}

// ScheduleRestore validates a backup and writes the marker applied by
// ApplyPendingRestore on the next server start.
func (m *Manager) ScheduleRestore(ctx context.Context, name string) error {
	verification, err := m.VerifyBackup(ctx, name)
	if err != nil {
		return err
	}
	if !verification.IntegrityOK {
		return fmt.Errorf("%w: %s", ErrInvalidBackup, verification.Detail)
	}
	data, err := json.Marshal(pendingRestore{Backup: name, RequestedAt: time.Now().UTC()})
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(m.dataDir, ".restore-pending-*")
	if err != nil {
		return fmt.Errorf("create restore marker: %w", err)
	}
	tempPath := temp.Name()
	defer func() {
		_ = temp.Close()
		_ = os.Remove(tempPath)
	}()
	if _, err := temp.Write(data); err != nil {
		return fmt.Errorf("write restore marker: %w", err)
	}
	if err := temp.Chmod(0o600); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, pendingRestorePath(m.dataDir)); err != nil {
		return fmt.Errorf("publish restore marker: %w", err)
	}
	return nil
}

func copyRestoreFileAtomic(ctx context.Context, source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	temp, err := os.CreateTemp(filepath.Dir(destination), "."+filepath.Base(destination)+".tmp-*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	ok := false
	defer func() {
		_ = temp.Close()
		if !ok {
			_ = os.Remove(tempPath)
		}
	}()
	if _, err := io.Copy(temp, input); err != nil {
		return err
	}
	if err := temp.Chmod(0o600); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	// Only prepare the copied candidate. The selected backup and rollback
	// snapshot must remain independently recoverable.
	if err := expireRestoredBrowserSessions(ctx, tempPath); err != nil {
		return fmt.Errorf("expire restored browser sessions: %w", err)
	}
	for _, sidecar := range []string{"-wal", "-shm"} {
		if err := os.Remove(destination + sidecar); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.Rename(tempPath, destination); err != nil {
		return err
	}
	ok = true
	return nil
}

// expireRestoredBrowserSessions changes only the candidate's browser sessions.
// Journal mode DELETE keeps the change inside the file published by rename.
func expireRestoredBrowserSessions(ctx context.Context, path string) (err error) {
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: "mode=rw"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer func() { err = errors.Join(err, db.Close()) }()
	var journal string
	if err := db.QueryRowContext(ctx, `PRAGMA journal_mode=DELETE`).Scan(&journal); err != nil {
		return err
	}
	if journal != "delete" {
		return fmt.Errorf("unexpected restore journal mode %q", journal)
	}
	var sessionsTable bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='sessions')`).Scan(&sessionsTable); err != nil {
		return err
	}
	if !sessionsTable { // Older snapshots can predate browser sessions.
		return nil
	}
	_, err = db.ExecContext(ctx, `DELETE FROM sessions`)
	return err
}

func createPreRestoreBackup(ctx context.Context, dataDir, databasePath string) error {
	db, err := database.Open(ctx, databasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	backupsDir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(backupsDir, 0o750); err != nil {
		return err
	}
	base := "pre-restore-" + time.Now().UTC().Format("20060102-150405")
	name := base + ".db"
	for index := 2; ; index++ {
		if _, statErr := os.Stat(filepath.Join(backupsDir, name)); errors.Is(statErr, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s-%d.db", base, index)
	}
	return writeSnapshot(ctx, db.DB, filepath.Join(backupsDir, name))
}

// ApplyPendingRestore must be called at startup before the main database is
// opened. It validates the requested snapshot, snapshots the current database
// to backups/pre-restore-*.db and atomically installs a copy of the selected
// database without its old browser sessions. It returns the restored backup name ("" if none).
// If the snapshot is gone the request is dropped, so the server can start with the
// database it has, and the error is ErrNotFound.
func ApplyPendingRestore(ctx context.Context, dataDir string) (string, error) {
	request, err := readPendingRestore(dataDir)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	source := filepath.Join(dataDir, "backups", request.Backup)
	info, err := os.Stat(source)
	if errors.Is(err, os.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		if err := CancelPendingRestore(dataDir); err != nil {
			return "", fmt.Errorf("clear restore marker: %w", err)
		}
		return "", fmt.Errorf("%w: %s", ErrNotFound, request.Backup)
	}
	if err != nil {
		return "", err
	}
	verification, err := verifyBackupPath(ctx, request.Backup, source)
	if err != nil {
		return "", err
	}
	if !verification.IntegrityOK {
		return "", fmt.Errorf("%w: %s", ErrInvalidBackup, verification.Detail)
	}
	target := filepath.Join(dataDir, "audiofonyx.db")
	if _, err := os.Stat(target); err == nil {
		if err := createPreRestoreBackup(ctx, dataDir, target); err != nil {
			return "", fmt.Errorf("create pre-restore backup: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := copyRestoreFileAtomic(ctx, source, target); err != nil {
		return "", fmt.Errorf("replace database: %w", err)
	}
	if err := CancelPendingRestore(dataDir); err != nil {
		return "", fmt.Errorf("clear restore marker: %w", err)
	}
	return request.Backup, nil
}
