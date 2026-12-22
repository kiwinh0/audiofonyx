package acquisition

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

// The worker may be between two stages when the user cancels.
func TestCancelledJobIsNotRevivedByTheWorker(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "acq.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := NewStore(db.DB)
	manager := NewManager(ManagerConfig{Store: store, DataDir: t.TempDir()}) // The worker is not started.
	job, err := manager.Enqueue(ctx, Input{Title: "Alpha", Artist: "Artist"})
	if err != nil {
		t.Fatal(err)
	}
	manager.transition(ctx, &job, StateSearching, "")
	if job.State != StateSearching {
		t.Fatalf("state = %s", job.State)
	}
	if err := manager.Cancel(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	updates, unsubscribe := manager.Subscribe()
	defer unsubscribe()
	manager.transition(ctx, &job, StateDownloading, "Descargando")
	if len(updates) != 0 {
		t.Fatalf("a cancelled job was announced as %+v", <-updates)
	}
	if err := store.SetState(ctx, job.ID, StateDownloading); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("SetState on a cancelled job = %v", err)
	}
	if recovered, err := store.RecoverInterrupted(ctx); err != nil || recovered != 0 {
		t.Fatalf("recovered = %d err=%v", recovered, err)
	}
	if current, err := store.Get(ctx, job.ID); err != nil || current.State != StateCancelled {
		t.Fatalf("state after restart = %+v err=%v", current, err)
	}
}
