package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func visibleTracks(t *testing.T, store *Store) int {
	t.Helper()
	stats, err := store.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return stats.Tracks
}

func TestScannerKeepsTracksOfAnEmptiedRoot(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, _ := openTestDB(t)
	base := t.TempDir()
	drive, local := filepath.Join(base, "drive"), filepath.Join(base, "local")
	writeTestFile(t, filepath.Join(drive, "album", "one.mp3"), "one")
	writeTestFile(t, filepath.Join(local, "two.mp3"), "two")
	writeTestFile(t, filepath.Join(local, "three.mp3"), "three")
	scanner := NewScanner(store.db, pathInspector{})
	roots := []string{drive, local}
	if _, err := scanner.Scan(ctx, roots); err != nil {
		t.Fatal(err)
	}

	// An unmounted drive leaves its mount point behind, possibly with a marker.
	if err := os.Rename(drive, drive+".away"); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(drive, ".keep"), "")
	if err := os.Remove(filepath.Join(local, "two.mp3")); err != nil {
		t.Fatal(err)
	}
	report, err := scanner.Scan(ctx, roots)
	if !errors.Is(err, ErrFolderEmpty) || len(report.EmptyFolders) != 1 || report.EmptyFolders[0] != drive {
		t.Fatalf("report = %+v err=%v", report, err)
	}
	// The other folder is still brought up to date.
	if report.Missing != 1 || visibleTracks(t, store) != 2 {
		t.Fatalf("missing = %d visible = %d, want 1 and 2", report.Missing, visibleTracks(t, store))
	}

	// Removing the folder from the settings hides its tracks as before.
	report, err = scanner.Scan(ctx, []string{local})
	if err != nil || report.Missing != 1 || visibleTracks(t, store) != 1 {
		t.Fatalf("after removing the root: report = %+v err=%v", report, err)
	}
}

func TestScannerAcceptsAnEmptyFolderWithoutTracks(t *testing.T) {
	t.Parallel()
	store, _ := openTestDB(t)
	report, err := NewScanner(store.db, pathInspector{}).Scan(context.Background(), []string{t.TempDir()})
	if err != nil || len(report.EmptyFolders) != 0 {
		t.Fatalf("report = %+v err=%v", report, err)
	}
}

func TestScannerKeepsTracksOfAnUnreadableFolder(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	writeTestFile(t, filepath.Join(locked, "one.mp3"), "one")
	writeTestFile(t, filepath.Join(root, "locked-sibling.mp3"), "sibling")
	writeTestFile(t, filepath.Join(root, "two.mp3"), "two")
	scanner := NewScanner(store.db, pathInspector{})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if err := os.Remove(filepath.Join(root, "locked-sibling.mp3")); err != nil {
		t.Fatal(err)
	}
	report, err := scanner.Scan(ctx, []string{root})
	if err != nil || report.Failed != 1 || report.Missing != 1 || visibleTracks(t, store) != 2 {
		t.Fatalf("report = %+v err=%v visible=%d", report, err, visibleTracks(t, store))
	}
}
