package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func openTestDB(t *testing.T) (*Store, *DirectoryStore) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewStore(db.DB), NewDirectoryStore(settings.New(db.DB))
}

func TestDirectoryStoreRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, dirs := openTestDB(t)

	got, err := dirs.Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("initial directories = %v, want empty", got)
	}

	first := t.TempDir()
	second := t.TempDir()
	normalized, err := dirs.Set(ctx, []Directory{
		{Path: " " + first + " ", Kind: DirectoryMusic},
		{Path: second, Kind: DirectoryPodcasts},
		{Path: first, Kind: DirectoryMusic},
	})
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if len(normalized) != 2 || normalized[0].Path != first || normalized[0].Kind != DirectoryMusic ||
		normalized[1].Path != second || normalized[1].Kind != DirectoryPodcasts {
		t.Fatalf("normalized = %v, want [%s music, %s podcasts]", normalized, first, second)
	}
	got, err = dirs.Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got) != 2 || got[0].Path != first || got[0].Kind != DirectoryMusic ||
		got[1].Path != second || got[1].Kind != DirectoryPodcasts {
		t.Fatalf("Get = %v, want typed entries", got)
	}
	if _, err := dirs.Set(ctx, []Directory{}); err != nil {
		t.Fatalf("clear directories: %v", err)
	}
	got, _ = dirs.Get(ctx)
	if len(got) != 0 {
		t.Fatalf("cleared directories = %v, want empty", got)
	}
}

func TestDirectoryStoreReadsLegacyPathArray(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, dirs := openTestDB(t)
	root := t.TempDir()
	raw := `["` + filepath.ToSlash(root) + `"]`
	if err := dirs.settings.Set(ctx, DirectoryKey, raw); err != nil {
		t.Fatalf("seed legacy setting: %v", err)
	}
	got, err := dirs.Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got) != 1 || got[0].Path != filepath.ToSlash(root) || got[0].Kind != DirectoryMusic {
		t.Fatalf("legacy directories = %v, want one music folder", got)
	}
}

func TestDirectoryStoreEnsureDefaults(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, dirs := openTestDB(t)
	dataDir := t.TempDir()

	entries, err := dirs.EnsureDefaults(ctx, dataDir)
	if err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("EnsureDefaults entries = %v, want two defaults", entries)
	}
	want := map[DirectoryKind]string{
		DirectoryMusic:    filepath.Join(dataDir, "music"),
		DirectoryPodcasts: filepath.Join(dataDir, "podcasts"),
	}
	for _, entry := range entries {
		if want[entry.Kind] != entry.Path || !entry.Automatic {
			t.Fatalf("default entry = %+v, want automatic %s at %q", entry, entry.Kind, want[entry.Kind])
		}
		info, err := os.Stat(entry.Path)
		if err != nil || !info.IsDir() {
			t.Fatalf("default directory %q was not created: %v", entry.Path, err)
		}
	}

	// Running it again is idempotent.
	again, err := dirs.EnsureDefaults(ctx, dataDir)
	if err != nil {
		t.Fatalf("second EnsureDefaults: %v", err)
	}
	if len(again) != 2 {
		t.Fatalf("second EnsureDefaults entries = %v, want two", again)
	}

	// Existing custom folders are preserved; the automatic folders are always
	// generated alongside them.
	custom := t.TempDir()
	if _, err := dirs.Set(ctx, []Directory{{Path: custom, Kind: DirectoryMusic}}); err != nil {
		t.Fatalf("set custom music folder: %v", err)
	}
	entries, err = dirs.EnsureDefaults(ctx, dataDir)
	if err != nil {
		t.Fatalf("EnsureDefaults with custom music: %v", err)
	}
	if len(entries) != 3 || entries[0].Path != custom || entries[0].Automatic {
		t.Fatalf("custom music entry was not preserved: %v", entries)
	}
	automaticKinds := map[DirectoryKind]bool{}
	for _, entry := range entries {
		if entry.Automatic {
			automaticKinds[entry.Kind] = true
		}
	}
	if !automaticKinds[DirectoryMusic] || !automaticKinds[DirectoryPodcasts] {
		t.Fatalf("automatic folders were not generated for both kinds: %v", entries)
	}
}

func TestDirectoryStoreRejectsMissingAndFilePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, dirs := openTestDB(t)

	if _, err := dirs.Set(ctx, []Directory{{Path: filepath.Join(t.TempDir(), "does-not-exist"), Kind: DirectoryMusic}}); err == nil {
		t.Fatal("Set accepted a missing directory")
	}
	file := filepath.Join(t.TempDir(), "track.mp3")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if _, err := dirs.Set(ctx, []Directory{{Path: file, Kind: DirectoryMusic}}); err == nil {
		t.Fatal("Set accepted a file path")
	}
	if _, err := dirs.Set(ctx, []Directory{{Path: t.TempDir(), Kind: "video"}}); err == nil {
		t.Fatal("Set accepted an unknown directory kind")
	}
}
