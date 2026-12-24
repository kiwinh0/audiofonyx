package library

import (
	"context"
	"path/filepath"
	"testing"
)

func TestLibraryFiltersAndFacets(t *testing.T) {
	store, _ := openTestDB(t)
	ctx := context.Background()
	root := t.TempDir()
	zebra := filepath.Join(root, "zebra.mp3")
	alpha := filepath.Join(root, "alpha.mp3")
	beat := filepath.Join(root, "beat.mp3")
	writeTestFile(t, zebra, "zebra")
	writeTestFile(t, alpha, "alpha")
	writeTestFile(t, beat, "beat")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		zebra: {Title: "Zebra", Artist: "Río", Album: "Mareas", Year: "2024", Genre: "Rock", DurationMs: 1000, Codec: "mp3"},
		alpha: {Title: "Alpha", Artist: "Río", Album: "Mareas", Year: "2024", Genre: "Rock", DurationMs: 1000, Codec: "mp3"},
		beat:  {Title: "Beat", Artist: "Nube", Album: "Oficio", Year: "2019", Genre: "Electrónica", DurationMs: 1000, Codec: "mp3"},
	}})
	if _, err := scanner.Scan(ctx, []string{root}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	tracks, err := store.TracksFiltered(ctx, TrackFilter{Genre: "rock", Year: "2024", Sort: "title"})
	if err != nil || len(tracks) != 2 || tracks[0].Title != "Alpha" || tracks[1].Title != "Zebra" {
		t.Fatalf("filtered tracks = %+v err=%v", tracks, err)
	}
	if tracks[0].Genre != "Rock" {
		t.Fatalf("stored genre = %q", tracks[0].Genre)
	}
	albums, err := store.AlbumsFiltered(ctx, AlbumFilter{Genre: "Rock", Year: "2024", Sort: "title"})
	if err != nil || len(albums) != 1 || albums[0].Title != "Mareas" {
		t.Fatalf("filtered albums = %+v err=%v", albums, err)
	}
	if albums, err := store.AlbumsFiltered(ctx, AlbumFilter{Genre: "Jazz"}); err != nil || len(albums) != 0 {
		t.Fatalf("jazz albums = %+v err=%v", albums, err)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE tracks SET added_at = '2999-01-01T00:00:00Z' WHERE title = 'Zebra'`); err != nil {
		t.Fatal(err)
	}
	if albums, err := store.AlbumsFiltered(ctx, AlbumFilter{Sort: "recent"}); err != nil || len(albums) != 2 || albums[0].Title != "Mareas" {
		t.Fatalf("latest albums = %+v err=%v", albums, err)
	}
	facets, err := store.Facets(ctx)
	if err != nil || len(facets.Genres) != 2 || len(facets.Years) != 2 || facets.Years[0] != "2024" {
		t.Fatalf("facets = %+v err=%v", facets, err)
	}
	rockSearch, err := store.SearchFiltered(ctx, "mareas", 10, SearchFilter{Genre: "Rock", Year: "2024"})
	if err != nil || len(rockSearch.Tracks) != 2 || len(rockSearch.Albums) != 1 {
		t.Fatalf("filtered search = %+v err=%v", rockSearch, err)
	}
	if _, err := store.CreatePlaylist(ctx, NativeFavoriteOwner("fixture-owner"), "Mareas list", "", []string{rockSearch.Tracks[0].ID}); err != nil {
		t.Fatalf("CreatePlaylist: %v", err)
	}
	rockSearch, err = store.SearchFiltered(ctx, "mareas", 10, SearchFilter{Genre: "Rock", CollectionOwner: NativeFavoriteOwner("fixture-owner")})
	if err != nil || len(rockSearch.Playlists) != 1 {
		t.Fatalf("playlist filtered search = %+v err=%v", rockSearch.Playlists, err)
	}
	if electronic, err := store.SearchFiltered(ctx, "mareas", 10, SearchFilter{Genre: "Electrónica"}); err != nil ||
		len(electronic.Tracks) != 0 || len(electronic.Albums) != 0 || len(electronic.Playlists) != 0 {
		t.Fatalf("electronic-only search = %+v err=%v", electronic, err)
	}
	if byYear, err := store.SearchFiltered(ctx, "oficio", 10, SearchFilter{Year: "2019"}); err != nil ||
		len(byYear.Tracks) != 1 {
		t.Fatalf("year-only search = %+v err=%v", byYear, err)
	}
}
