package maintenance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func openPartialBackupFixture(t *testing.T) (*Manager, string) {
	t.Helper()
	dataDir := t.TempDir()
	db, err := database.Open(context.Background(), filepath.Join(dataDir, "audiofonyx.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	backups := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(backups, 0o750); err != nil {
		t.Fatal(err)
	}
	return New(dataDir, db.DB), backups
}

func TestFailedBackupLeavesNothingBehind(t *testing.T) {
	ctx := context.Background()
	manager, dir := openPartialBackupFixture(t)
	// An unusable final path fails the publish step after the copy was written.
	if err := writeSnapshot(ctx, manager.db, filepath.Join(dir, "missing", "x.db")); err == nil {
		t.Fatal("snapshot into a missing directory should fail")
	}
	blocked := filepath.Join(dir, "blocked.db")
	if err := os.MkdirAll(filepath.Join(blocked, "child"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := writeSnapshot(ctx, manager.db, blocked); err == nil {
		t.Fatal("snapshot over a directory should fail")
	}
	if _, err := os.Stat(filepath.Join(dir, partialBackupName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial copy left behind: %v", err)
	}

	// A crash can leave the partial file; the next backup must replace it.
	if err := os.WriteFile(filepath.Join(dir, partialBackupName), []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	backup, err := manager.CreateBackup(ctx)
	if err != nil {
		t.Fatalf("CreateBackup after a crash: %v", err)
	}
	verification, err := manager.VerifyBackup(ctx, backup.Name)
	if err != nil || !verification.IntegrityOK || verification.SchemaVersion == 0 {
		t.Fatalf("verification = %+v err=%v", verification, err)
	}
	if _, err := os.Stat(filepath.Join(dir, partialBackupName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial copy still present: %v", err)
	}
}

func TestEmptyBackupIsNeverTrusted(t *testing.T) {
	ctx := context.Background()
	manager, dir := openPartialBackupFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "audiofonyx-empty.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if backups, err := manager.Backups(); err != nil || len(backups) != 0 {
		t.Fatalf("empty file listed as a backup: %+v err=%v", backups, err)
	}
	verification, err := manager.VerifyBackup(ctx, "audiofonyx-empty.db")
	if err != nil || verification.IntegrityOK {
		t.Fatalf("verification = %+v err=%v", verification, err)
	}
	if err := manager.ScheduleRestore(ctx, "audiofonyx-empty.db"); !errors.Is(err, ErrInvalidBackup) {
		t.Fatalf("ScheduleRestore error = %v, want ErrInvalidBackup", err)
	}
	if err := manager.SetBackupScheduleHours(ctx, 24); err != nil {
		t.Fatal(err)
	}
	if err := manager.MaybeScheduledBackup(ctx); err != nil {
		t.Fatalf("MaybeScheduledBackup: %v", err)
	}
	if backups, _ := manager.Backups(); len(backups) != 1 {
		t.Fatalf("the empty file delayed the scheduled backup: %+v", backups)
	}
}
