package maintenance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestBackupScheduleAndScheduledBackup(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	db, err := database.Open(ctx, filepath.Join(dataDir, "audiofonyx.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	manager := New(dataDir, db.DB)
	run := func() {
		t.Helper()
		if err := manager.MaybeScheduledBackup(ctx); err != nil {
			t.Fatalf("MaybeScheduledBackup: %v", err)
		}
	}
	if err := manager.SetBackupScheduleHours(ctx, 24); err != nil {
		t.Fatalf("SetBackupScheduleHours: %v", err)
	}
	hours, err := manager.BackupScheduleHours(ctx)
	if err != nil || hours != 24 {
		t.Fatalf("BackupScheduleHours = %d err=%v", hours, err)
	}
	if err := manager.SetBackupScheduleHours(ctx, -1); !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("negative interval error = %v", err)
	}
	run()
	backups, _ := manager.Backups()
	if len(backups) != 1 {
		t.Fatalf("first scheduled backup count = %d", len(backups))
	}
	run()
	if all, _ := manager.Backups(); len(all) != 1 {
		t.Fatalf("backup should not repeat within interval, got %d", len(all))
	}
	old := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(filepath.Join(dataDir, "backups", backups[0].Name), old, old); err != nil {
		t.Fatalf("age backup: %v", err)
	}
	run()
	if all, _ := manager.Backups(); len(all) != 2 {
		t.Fatalf("aged backup should trigger another, got %d", len(all))
	}
	if err := manager.SetBackupScheduleHours(ctx, 0); err != nil {
		t.Fatalf("disable schedule: %v", err)
	}
	run()
	if all, _ := manager.Backups(); len(all) != 2 {
		t.Fatalf("disabled schedule created a backup, got %d", len(all))
	}
}
