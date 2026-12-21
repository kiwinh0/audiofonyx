package subsonic

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestCredentialStoreRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "creds.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	store := NewCredentialStore(settings.New(db.DB), keyring)

	status, err := store.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.PasswordSet || status.Username != "" {
		t.Fatalf("initial status = %+v", status)
	}
	if _, configured, err := store.Get(ctx); err != nil || configured {
		t.Fatalf("initial Get = configured %v, err %v", configured, err)
	}

	if err := store.Set(ctx, "  admin  ", "s3cret"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	status, _ = store.Status(ctx)
	if status.Username != "admin" || !status.PasswordSet {
		t.Fatalf("status after Set = %+v", status)
	}
	creds, configured, err := store.Get(ctx)
	if err != nil || !configured || creds.Username != "admin" || creds.Password != "s3cret" {
		t.Fatalf("Get = %+v, configured %v, err %v", creds, configured, err)
	}
	if err := store.Set(ctx, "admin", ""); err == nil {
		t.Fatal("Set accepted an empty password")
	}
}
