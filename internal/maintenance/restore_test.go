package maintenance

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func markerValue(t *testing.T, ctx context.Context, db *database.DB) string {
	t.Helper()
	var value string
	if err := db.QueryRowContext(ctx, `SELECT value FROM marker`).Scan(&value); err != nil {
		t.Fatalf("read marker: %v", err)
	}
	return value
}

func TestStagedRestoreReplacesDatabase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dataDir := t.TempDir()
	dbPath := filepath.Join(dataDir, "audiofonyx.db")

	db, err := database.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE marker (value TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO marker (value) VALUES ('one')`); err != nil {
		t.Fatal(err)
	}
	manager := New(dataDir, db.DB)
	backup, err := manager.CreateBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE marker SET value = 'two'`); err != nil {
		t.Fatal(err)
	}
	if err := manager.ScheduleRestore(ctx, backup.Name); err != nil {
		t.Fatal(err)
	}
	if pending, err := PendingRestoreName(dataDir); err != nil || pending != backup.Name {
		t.Fatalf("pending restore = %q, err = %v", pending, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	restored, err := ApplyPendingRestore(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if restored != backup.Name {
		t.Fatalf("restored = %q, want %q", restored, backup.Name)
	}
	if _, err := os.Stat(pendingRestorePath(dataDir)); !os.IsNotExist(err) {
		t.Fatalf("pending marker still present: %v", err)
	}

	reopened, err := database.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got := markerValue(t, ctx, reopened); got != "one" {
		t.Fatalf("restored marker = %q, want %q", got, "one")
	}
	entries, err := os.ReadDir(filepath.Join(dataDir, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	foundSafety := false
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "pre-restore-") {
			foundSafety = true
		}
	}
	if !foundSafety {
		t.Fatal("expected a pre-restore safety backup")
	}
}

func TestVerifyAndCancelPendingRestore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dataDir := t.TempDir()
	dbPath := filepath.Join(dataDir, "audiofonyx.db")
	db, err := database.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	manager := New(dataDir, db.DB)
	backup, err := manager.CreateBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	verification, err := manager.VerifyBackup(ctx, backup.Name)
	if err != nil {
		t.Fatal(err)
	}
	if !verification.IntegrityOK {
		t.Fatalf("verification = %+v", verification)
	}
	if err := manager.ScheduleRestore(ctx, backup.Name); err != nil {
		t.Fatal(err)
	}
	if err := CancelPendingRestore(dataDir); err != nil {
		t.Fatal(err)
	}
	if pending, err := PendingRestoreName(dataDir); err != nil || pending != "" {
		t.Fatalf("pending restore after cancel = %q, err = %v", pending, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestClearCoverCache(t *testing.T) {
	t.Parallel()
	dataDir := t.TempDir()
	covers := filepath.Join(dataDir, "covers")
	if err := os.MkdirAll(covers, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(covers, "one.cover"), []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(covers, "two.cover"), []byte("67890"), 0o600); err != nil {
		t.Fatal(err)
	}
	manager := &Manager{dataDir: dataDir}
	removed, err := manager.ClearCoverCache()
	if err != nil {
		t.Fatal(err)
	}
	if removed != 10 {
		t.Fatalf("removed bytes = %d, want 10", removed)
	}
	entries, err := os.ReadDir(covers)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("covers dir still has %d entries", len(entries))
	}
}

func TestRestorePreservesBackupAndRequiresFreshBrowserSession(t *testing.T) {
	ctx := t.Context()
	dataDir := t.TempDir()
	dbPath := filepath.Join(dataDir, "audiofonyx.db")
	db, err := database.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	store := auth.NewStore(db.DB)
	const password = "fixture-test-password"
	user, err := store.CreateUser(ctx, "fixture-admin", password, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.CreateSession(ctx, user.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	token, _, err := store.CreateAPIToken(ctx, user.ID, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	manager := New(dataDir, db.DB)
	backup, err := manager.CreateBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dataDir, "backups", backup.Name)
	hash, err := fileSHA256(source)
	if err != nil {
		t.Fatal(err)
	}
	if err = manager.ScheduleRestore(ctx, backup.Name); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = ApplyPendingRestore(ctx, dataDir); err != nil {
		t.Fatal(err)
	}
	if after, err := fileSHA256(source); err != nil || after != hash {
		t.Fatalf("changed selected backup: %v", err)
	}
	rollback, err := filepath.Glob(filepath.Join(dataDir, "backups", "pre-restore-*.db"))
	if err != nil || len(rollback) != 1 {
		t.Fatalf("safety backup unavailable: %v", err)
	}
	original, err := openReadOnlySQLite(ctx, rollback[0])
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	var oldSessions int
	if err = original.QueryRowContext(ctx, "SELECT COUNT(*) FROM sessions").Scan(&oldSessions); err != nil || oldSessions != 1 {
		t.Fatalf("safety snapshot sessions %d: %v", oldSessions, err)
	}
	db, err = database.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	restored := auth.NewStore(db.DB)
	sessions, err := restored.Sessions(ctx, user.ID, "")
	if err != nil || len(sessions) != 0 {
		t.Fatalf("restored browser sessions %d: %v", len(sessions), err)
	}
	got, err := restored.Authenticate(ctx, user.Username, password)
	if err != nil || got.ID != user.ID {
		t.Fatalf("fresh password access: %v", err)
	}
	if _, err = restored.CreateSession(ctx, got.ID, time.Hour); err != nil {
		t.Fatalf("new browser session: %v", err)
	}
	if got, err = restored.UserByAPIToken(ctx, token); err != nil || got.ID != user.ID {
		t.Fatalf("API token not preserved: %v", err)
	}
}
