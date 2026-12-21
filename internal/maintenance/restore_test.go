package maintenance

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
