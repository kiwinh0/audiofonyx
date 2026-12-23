// Package maintenance owns storage reporting, SQLite backups and the small
// maintenance operations exposed by the admin API.
package maintenance

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

var (
	ErrNotFound        = errors.New("maintenance: not found")
	ErrInvalid         = errors.New("maintenance: invalid name")
	ErrInvalidSchedule = errors.New("maintenance: invalid backup schedule")
)

// BackupRetention is the number of manual snapshots kept; older ones are
// pruned after a successful backup.
const BackupRetention = 20

// Backup describes one SQLite snapshot in <data-dir>/backups.
type Backup struct {
	Name       string    `json:"name"`
	SizeBytes  int64     `json:"size_bytes"`
	ModifiedAt time.Time `json:"modified_at"`
	SHA256     string    `json:"sha256"`
}

// StorageReport is the admin-facing summary of disk use and library size.
type StorageReport struct {
	GeneratedAt    time.Time    `json:"generated_at"`
	LibraryTracks  int          `json:"library_tracks"`
	LibraryAlbums  int          `json:"library_albums"`
	LibraryArtists int          `json:"library_artists"`
	MissingTracks  int          `json:"missing_tracks"`
	LibraryBytes   int64        `json:"library_bytes"`
	DatabaseBytes  int64        `json:"database_bytes"`
	WALBytes       int64        `json:"wal_bytes"`
	SHMBytes       int64        `json:"shm_bytes"`
	ToolsBytes     int64        `json:"tools_bytes"`
	BackupsBytes   int64        `json:"backups_bytes"`
	StagingBytes   int64        `json:"staging_bytes"`
	CoversBytes    int64        `json:"covers_bytes"`
	PendingRestore string       `json:"pending_restore,omitempty"`
	BackupCount    int          `json:"backup_count"`
	Backups        []Backup     `json:"backups"`
	FreeBytes      int64        `json:"free_bytes"`
	Folders        []FolderSize `json:"folders,omitempty"`
}

// FolderSize is the on-disk size of one configured library folder.
type FolderSize struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// Manager takes backups and reads storage statistics for one data directory.
type Manager struct {
	dataDir  string
	db       *sql.DB
	settings *settings.Store
	createMu sync.Mutex
}

func New(dataDir string, db *sql.DB) *Manager {
	return &Manager{dataDir: dataDir, db: db, settings: settings.New(db)}
}

const backupScheduleSetting = "maintenance.backup_interval_hours"

// BackupScheduleHours returns the configured automatic backup interval; 0 is
// disabled.
func (m *Manager) BackupScheduleHours(ctx context.Context) (int, error) {
	raw, ok, err := m.settings.Get(ctx, backupScheduleSetting)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, nil
	}
	hours, err := strconv.Atoi(raw)
	if err != nil || hours < 0 {
		return 0, nil
	}
	return hours, nil
}

func (m *Manager) SetBackupScheduleHours(ctx context.Context, hours int) error {
	if hours < 0 || hours > 24*30 {
		return fmt.Errorf("%w: want 0 (off) or 1..720 hours", ErrInvalidSchedule)
	}
	return m.settings.Set(ctx, backupScheduleSetting, strconv.Itoa(hours))
}

// backupRetryDelay spaces out attempts after a scheduled backup fails, so a
// full disk does not trigger a complete database copy every minute.
const backupRetryDelay = time.Hour

// RunScheduler creates a backup when the newest snapshot is older than the
// configured interval. It checks once at startup and then once per minute.
func (m *Manager) RunScheduler(ctx context.Context, logger *slog.Logger) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	var retryAt time.Time
	for {
		if !time.Now().Before(retryAt) {
			if err := m.MaybeScheduledBackup(ctx); err != nil && ctx.Err() == nil {
				logger.Error("scheduled backup failed", "error", err, "retry_in", backupRetryDelay)
				retryAt = time.Now().Add(backupRetryDelay)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// MaybeScheduledBackup creates a backup only when one is due.
func (m *Manager) MaybeScheduledBackup(ctx context.Context) error {
	hours, err := m.BackupScheduleHours(ctx)
	if err != nil || hours == 0 {
		return err
	}
	backups, err := m.listBackups()
	if err != nil {
		return err
	}
	if len(backups) > 0 && time.Since(backups[0].ModifiedAt) < time.Duration(hours)*time.Hour {
		return nil
	}
	_, err = m.CreateBackup(ctx)
	return err
}

func (m *Manager) databasePath() string {
	return filepath.Join(m.dataDir, "audiofonyx.db")
}

func (m *Manager) backupsDir() string {
	return filepath.Join(m.dataDir, "backups")
}

// Report collects library, database, tool, staging and backup sizes.
func (m *Manager) Report(ctx context.Context) (StorageReport, error) {
	report := StorageReport{GeneratedAt: time.Now().UTC()}
	if err := m.db.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*) FROM tracks WHERE missing_at IS NULL),
			(SELECT count(DISTINCT album_id) FROM tracks WHERE missing_at IS NULL),
			(SELECT count(DISTINCT artist_id) FROM tracks WHERE missing_at IS NULL),
			(SELECT count(*) FROM tracks WHERE missing_at IS NOT NULL),
			COALESCE((SELECT sum(file_size) FROM tracks WHERE missing_at IS NULL), 0)
	`).Scan(
		&report.LibraryTracks, &report.LibraryAlbums, &report.LibraryArtists,
		&report.MissingTracks, &report.LibraryBytes,
	); err != nil {
		return StorageReport{}, fmt.Errorf("storage report queries: %w", err)
	}
	report.DatabaseBytes = fileSize(m.databasePath())
	report.WALBytes = fileSize(m.databasePath() + "-wal")
	report.SHMBytes = fileSize(m.databasePath() + "-shm")
	report.ToolsBytes = directorySize(filepath.Join(m.dataDir, "tools"))
	report.BackupsBytes = directorySize(m.backupsDir())
	report.StagingBytes = directorySize(filepath.Join(m.dataDir, "staging"))
	report.CoversBytes = directorySize(filepath.Join(m.dataDir, "covers"))
	report.FreeBytes = freeBytes(m.dataDir)
	if dirs, err := library.NewDirectoryStore(m.settings).Get(ctx); err == nil {
		report.Folders = []FolderSize{}
		for _, dir := range dirs {
			report.Folders = append(report.Folders, FolderSize{Path: dir.Path, Bytes: directorySize(dir.Path)})
		}
	}
	backups, err := m.Backups()
	if err != nil {
		return StorageReport{}, err
	}
	report.Backups = backups
	report.BackupCount = len(backups)
	if pending, err := PendingRestoreName(m.dataDir); err == nil {
		report.PendingRestore = pending
	}
	return report, nil
}

func freeBytes(path string) int64 {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0
	}
	return int64(stat.Bavail) * int64(stat.Bsize)
}

// Backups lists SQLite snapshots with their checksums, newest first. It reads
// every file completely; use listBackups when names and dates are enough.
func (m *Manager) Backups() ([]Backup, error) {
	backups, err := m.listBackups()
	if err != nil {
		return nil, err
	}
	for i := range backups {
		backups[i].SHA256, _ = fileSHA256(filepath.Join(m.backupsDir(), backups[i].Name))
	}
	return backups, nil
}

// listBackups lists SQLite snapshots without checksums, newest first. Empty
// files are skipped: they are leftovers of interrupted backups, so they must
// not be offered for restore, delay the scheduler or use up a retention slot.
func (m *Manager) listBackups() ([]Backup, error) {
	entries, err := os.ReadDir(m.backupsDir())
	if errors.Is(err, os.ErrNotExist) {
		return []Backup{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list backups: %w", err)
	}
	backups := make([]Backup, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".db") || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.Size() == 0 {
			continue
		}
		backups = append(backups, Backup{
			Name: entry.Name(), SizeBytes: info.Size(), ModifiedAt: info.ModTime().UTC(),
		})
	}
	sort.SliceStable(backups, func(i, j int) bool {
		return backups[i].ModifiedAt.After(backups[j].ModifiedAt)
	})
	return backups, nil
}

// partialBackupName is where a snapshot is written until it is complete. The
// name is fixed so the next backup replaces one left by a crash.
const partialBackupName = ".backup.partial"

// writeSnapshot publishes a consistent copy of db at path. The final name only
// appears once the copy is complete and flushed to disk.
func writeSnapshot(ctx context.Context, db *sql.DB, path string) (err error) {
	partial := filepath.Join(filepath.Dir(path), partialBackupName)
	if err := os.Remove(partial); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(partial)
		}
	}()
	escaped := strings.ReplaceAll(partial, "'", "''")
	if _, err := db.ExecContext(ctx, "VACUUM INTO '"+escaped+"'"); err != nil {
		return err
	}
	file, err := os.OpenFile(partial, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err := errors.Join(file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(partial, path)
}

// CreateBackup writes a consistent SQLite snapshot with VACUUM INTO.
func (m *Manager) CreateBackup(ctx context.Context) (Backup, error) {
	m.createMu.Lock()
	defer m.createMu.Unlock()
	if err := os.MkdirAll(m.backupsDir(), 0o750); err != nil {
		return Backup{}, fmt.Errorf("create backups directory: %w", err)
	}
	base := "audiofonyx-" + time.Now().UTC().Format("20060102-150405")
	name := base + ".db"
	for index := 2; ; index++ {
		_, err := os.Stat(filepath.Join(m.backupsDir(), name))
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return Backup{}, err
		}
		name = fmt.Sprintf("%s-%d.db", base, index)
	}
	path := filepath.Join(m.backupsDir(), name)
	if err := writeSnapshot(ctx, m.db, path); err != nil {
		return Backup{}, fmt.Errorf("sqlite backup: %w", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return Backup{}, fmt.Errorf("stat backup: %w", err)
	}
	sum, err := fileSHA256(path)
	if err != nil {
		return Backup{}, fmt.Errorf("hash backup: %w", err)
	}
	if err := m.pruneBackups(BackupRetention); err != nil {
		return Backup{}, fmt.Errorf("prune backups: %w", err)
	}
	return Backup{Name: name, SizeBytes: info.Size(), ModifiedAt: info.ModTime().UTC(), SHA256: sum}, nil
}

func (m *Manager) pruneBackups(keep int) error {
	if keep <= 0 {
		return nil
	}
	backups, err := m.listBackups()
	if err != nil {
		return err
	}
	pending, _ := PendingRestoreName(m.dataDir)
	for _, backup := range backups[min(keep, len(backups)):] {
		if backup.Name == pending { // the next start needs it
			continue
		}
		if err := os.Remove(filepath.Join(m.backupsDir(), backup.Name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// BackupPath validates a backup name and returns its absolute path.
func (m *Manager) BackupPath(name string) (string, error) {
	if !validBackupName(name) {
		return "", ErrInvalid
	}
	path := filepath.Join(m.backupsDir(), name)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", ErrNotFound
	}
	return path, nil
}

func (m *Manager) DeleteBackup(name string) error {
	path, err := m.BackupPath(name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return fmt.Errorf("delete backup: %w", err)
	}
	if pending, _ := PendingRestoreName(m.dataDir); pending == name {
		_ = CancelPendingRestore(m.dataDir)
	}
	return nil
}

// Optimize checkpoints the WAL so the main database file stays compact and runs
// SQLite's planner optimizer. It is safe while the server is running.
func (m *Manager) Optimize(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	if err != nil {
		return fmt.Errorf("wal checkpoint: %w", err)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	if _, err := m.db.ExecContext(ctx, `PRAGMA optimize`); err != nil {
		return fmt.Errorf("sqlite optimize: %w", err)
	}
	return nil
}

// ClearCoverCache removes every cached embedded cover; they are regenerated on
// demand by the library. It returns the number of bytes freed.
func (m *Manager) ClearCoverCache() (int64, error) {
	dir := filepath.Join(m.dataDir, "covers")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read cover cache: %w", err)
	}
	var removed int64
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if err := os.Remove(path); err == nil {
			removed += info.Size()
		}
	}
	return removed, nil
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0
	}
	return info.Size()
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func directorySize(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		if entry.Type().IsRegular() {
			if info, infoErr := entry.Info(); infoErr == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}
