package auth

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestFirstAdminAtomicSetup(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audiofonyx.db")
	d, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	store := NewStore(d.DB)
	if r, err := store.SetupRequired(ctx); err != nil || !r {
		t.Fatal("new database should need setup")
	}
	if _, err = d.ExecContext(ctx, `CREATE TRIGGER reject_initial_session BEFORE INSERT ON sessions BEGIN SELECT RAISE(ABORT,'test session failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.CreateFirstAdmin(ctx, "initial", "test-password-123"); err == nil {
		t.Fatal("simulated failure did not roll setup back")
	}
	if r, err := store.SetupRequired(ctx); err != nil || !r {
		t.Fatal("failed session must not leave the setup half complete")
	}
	if _, err = d.ExecContext(ctx, `DROP TRIGGER reject_initial_session`); err != nil {
		t.Fatal(err)
	}
	var winners atomic.Int32
	var wg sync.WaitGroup
	for _, u := range []string{"initial", "another"} {
		wg.Go(func() {
			created, token, err := store.CreateFirstAdmin(ctx, u, "test-password-123")
			if errors.Is(err, ErrSetupComplete) {
				return
			}
			if err != nil {
				t.Error(err)
				return
			}
			if verified, err := store.UserBySession(ctx, token); err != nil || verified.ID != created.ID || verified.Role != RoleAdmin {
				t.Error("the session was not committed with the account")
			}
			winners.Add(1)
		})
	}
	wg.Wait()
	if winners.Load() != 1 {
		t.Fatal("exactly one bootstrap should succeed")
	}
	var n int
	if err = d.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil || n != 1 {
		t.Fatal("exactly one account should exist")
	}
	if err = d.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	d = reopened
	store = NewStore(d.DB)
	if r, err := store.SetupRequired(ctx); err != nil || r {
		t.Fatal("setup reopened after server restart")
	}
	if _, err = d.ExecContext(ctx, `DELETE FROM users`); err != nil {
		t.Fatal(err)
	}
	if r, err := store.SetupRequired(ctx); err != nil || r {
		t.Fatal("setup reopened after completed users were removed")
	}
}
