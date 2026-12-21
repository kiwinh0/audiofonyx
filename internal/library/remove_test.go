package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func removalFixture(t *testing.T) (*Store, *Scanner, string, string, string, string) {
	t.Helper()
	ctx := context.Background()
	store, _ := openTestDB(t)
	root := t.TempDir()
	alphaPath := filepath.Join(root, "alpha.mp3")
	betaPath := filepath.Join(root, "beta.mp3")
	writeTestFile(t, alphaPath, "alpha")
	writeTestFile(t, betaPath, "beta")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		alphaPath: {Title: "Alpha", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"},
		betaPath:  {Title: "Beta", Artist: "Artist", Album: "Album", DurationMs: 2000, Codec: "mp3"},
	}})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	alpha, err := store.Search(ctx, "alpha", 10)
	if err != nil || len(alpha.Tracks) != 1 {
		t.Fatalf("find alpha: %+v err=%v", alpha.Tracks, err)
	}
	beta, err := store.Search(ctx, "beta", 10)
	if err != nil || len(beta.Tracks) != 1 {
		t.Fatalf("find beta: %+v err=%v", beta.Tracks, err)
	}
	return store, scanner, alphaPath, alpha.Tracks[0].ID, beta.Tracks[0].ID, alpha.Tracks[0].ArtistID
}

func TestRemoveTrackAndExcludeFromRescan(t *testing.T) {
	ctx := context.Background()
	store, scanner, alphaPath, alphaID, betaID, _ := removalFixture(t)
	paths, err := store.RemoveTrack(ctx, alphaID)
	if err != nil {
		t.Fatalf("RemoveTrack: %v", err)
	}
	if len(paths) != 1 || paths[0] != alphaPath {
		t.Fatalf("paths = %v", paths)
	}
	if alpha, _ := store.Search(ctx, "alpha", 10); len(alpha.Tracks) != 0 {
		t.Fatalf("alpha still searchable: %+v", alpha.Tracks)
	}
	remaining, err := store.Search(ctx, "beta", 10)
	if err != nil || len(remaining.Tracks) != 1 || remaining.Tracks[0].ID != betaID {
		t.Fatalf("beta should remain: %+v err=%v", remaining.Tracks, err)
	}
	if _, err := os.Stat(alphaPath); err != nil {
		t.Fatalf("remove from library must not delete the file: %v", err)
	}
	if err := store.ExcludePaths(ctx, paths); err != nil {
		t.Fatalf("ExcludePaths: %v", err)
	}
	if _, err := scanner.Scan(ctx, []string{filepath.Dir(alphaPath)}); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	if alpha, _ := store.Search(ctx, "alpha", 10); len(alpha.Tracks) != 0 {
		t.Fatalf("excluded path returned after rescan: %+v", alpha.Tracks)
	}
	if _, err := store.RemoveTrack(ctx, alphaID); err == nil {
		t.Fatal("removing a missing track should fail")
	}
}

func TestRemoveAlbumRemovesOrphanArtist(t *testing.T) {
	ctx := context.Background()
	store, _, _, alphaID, _, artistID := removalFixture(t)
	tracks, _ := store.Search(ctx, "alpha", 10)
	albumID := tracks.Tracks[0].AlbumID
	paths, err := store.RemoveAlbum(ctx, albumID)
	if err != nil {
		t.Fatalf("RemoveAlbum: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("removed paths = %d, want 2", len(paths))
	}
	if betas, _ := store.Search(ctx, "beta", 10); len(betas.Tracks) != 0 {
		t.Fatalf("beta should be gone: %+v", betas.Tracks)
	}
	artists, err := store.Artists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(artists) != 0 {
		t.Fatalf("orphan artist should be removed: %+v", artists)
	}
	_ = alphaID
	_ = artistID
	stats, err := store.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Tracks != 0 || stats.Albums != 0 || stats.Artists != 0 {
		t.Fatalf("stats after album removal = %+v", stats)
	}
}

func TestRemoveArtistRemovesCatalogRows(t *testing.T) {
	ctx := context.Background()
	store, _, _, _, _, artistID := removalFixture(t)
	paths, err := store.RemoveArtist(ctx, artistID)
	if err != nil {
		t.Fatalf("RemoveArtist: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("removed paths = %d, want 2", len(paths))
	}
	if artists, _ := store.Artists(ctx); len(artists) != 0 {
		t.Fatalf("artist still present: %+v", artists)
	}
}
