package maintenance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestBackupLifecycleAndReport(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	db, err := database.Open(ctx, filepath.Join(dataDir, "audiofonyx.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	manager := New(dataDir, db.DB)

	report, err := manager.Report(ctx)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if report.LibraryTracks != 0 || report.BackupCount != 0 || report.DatabaseBytes == 0 {
		t.Fatalf("initial report = %+v", report)
	}
	backup, err := manager.CreateBackup(ctx)
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if backup.Name == "" || backup.SizeBytes == 0 || len(backup.SHA256) != 64 {
		t.Fatalf("backup = %+v", backup)
	}
	data, err := os.ReadFile(filepath.Join(dataDir, "backups", backup.Name))
	if err != nil || string(data[:15]) != "SQLite format 3" {
		t.Fatalf("backup is not a SQLite file: %v", err)
	}
	backups, err := manager.Backups()
	if err != nil || len(backups) != 1 || backups[0].Name != backup.Name || backups[0].SHA256 != backup.SHA256 {
		t.Fatalf("Backups = %+v err=%v", backups, err)
	}
	report, err = manager.Report(ctx)
	if err != nil || report.BackupCount != 1 || report.BackupsBytes != backup.SizeBytes {
		t.Fatalf("report after backup = %+v err=%v", report, err)
	}
	if _, err := manager.BackupPath("../audiofonyx.db"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("path traversal error = %v", err)
	}
	if err := manager.DeleteBackup(backup.Name); err != nil {
		t.Fatalf("DeleteBackup: %v", err)
	}
	if err := manager.DeleteBackup(backup.Name); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleting again error = %v", err)
	}
	if err := manager.Optimize(ctx); err != nil {
		t.Fatalf("Optimize: %v", err)
	}
}
