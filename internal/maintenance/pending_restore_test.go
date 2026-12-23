package maintenance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestPruningKeepsTheBackupScheduledForRestore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dataDir := t.TempDir()
	db, err := database.Open(ctx, filepath.Join(dataDir, "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	manager := New(dataDir, db.DB)
	chosen, err := manager.CreateBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.ScheduleRestore(ctx, chosen.Name); err != nil {
		t.Fatal(err)
	}
	// The chosen one is the oldest but one, with the retention already full.
	age := func(name string, hours int) {
		when := time.Now().Add(-time.Duration(hours) * time.Hour)
		if err := os.Chtimes(filepath.Join(manager.backupsDir(), name), when, when); err != nil {
			t.Fatal(err)
		}
	}
	age(chosen.Name, 100)
	for i := range BackupRetention {
		name := fmt.Sprintf("other-%02d.db", i)
		if err := os.WriteFile(filepath.Join(manager.backupsDir(), name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		age(name, 1+i)
	}
	age("other-19.db", 200)

	if _, err := manager.CreateBackup(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.BackupPath(chosen.Name); err != nil {
		t.Fatalf("the backup to restore was pruned: %v", err)
	}
	if _, err := manager.BackupPath("other-19.db"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the oldest backup was not pruned: %v", err)
	}
}

func TestRestoreOfAMissingBackupIsDropped(t *testing.T) {
	t.Parallel()
	dataDir := t.TempDir()
	marker := pendingRestorePath(dataDir)
	if err := os.WriteFile(marker, []byte(`{"backup":"gone.db"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if restored, err := ApplyPendingRestore(t.Context(), dataDir); restored != "" || !errors.Is(err, ErrNotFound) {
		t.Fatalf("restored = %q, err = %v", restored, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the request is still there: %v", err)
	}
}
