package library

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSearchFindsPlaylists(t *testing.T) {
	store, alpha, beta := collectionFixture(t)
	ctx := context.Background()
	if _, err := store.CreatePlaylist(ctx, NativeFavoriteOwner("fixture-owner"), "Road Trip", "Driving", []string{alpha, beta}); err != nil {
		t.Fatalf("CreatePlaylist: %v", err)
	}
	results, err := store.SearchFiltered(ctx, "road", 10, SearchFilter{CollectionOwner: NativeFavoriteOwner("fixture-owner")})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results.Playlists) != 1 || results.Playlists[0].Name != "Road Trip" {
		t.Fatalf("playlist search = %+v", results.Playlists)
	}
}

func TestAlbumBecomesCompilationWithMultipleTrackArtists(t *testing.T) {
	store, _ := openTestDB(t)
	ctx := context.Background()
	root := t.TempDir()
	first := filepath.Join(root, "first.mp3")
	second := filepath.Join(root, "second.mp3")
	writeTestFile(t, first, "first")
	writeTestFile(t, second, "second")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		first:  {Title: "First", Artist: "One", AlbumArtist: "Various", Album: "Mixtape", DurationMs: 1000, Codec: "mp3"},
		second: {Title: "Second", Artist: "Two", AlbumArtist: "Various", Album: "Mixtape", DurationMs: 1000, Codec: "mp3"},
	}})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	results, err := store.Search(ctx, "mixtape", 10)
	if err != nil || len(results.Albums) != 1 {
		t.Fatalf("album search = %+v err=%v", results.Albums, err)
	}
	if !results.Albums[0].Compilation {
		t.Fatal("album with two track artists should be a compilation")
	}
}
