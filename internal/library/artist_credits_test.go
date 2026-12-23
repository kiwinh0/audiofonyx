package library

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func scanFixture(t *testing.T, files map[string]AudioMetadata) (*Store, *database.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dir := t.TempDir()
	inspector := fakeInspector{metadata: map[string]AudioMetadata{}}
	for name, meta := range files {
		path := filepath.Join(dir, name)
		writeTestFile(t, path, name)
		inspector.metadata[path] = meta
	}
	if _, err := NewScanner(db.DB, inspector).Scan(ctx, []string{dir}); err != nil {
		t.Fatal(err)
	}
	return NewStore(db.DB), db
}

func TestArtistsCoverAlbumAndTrackCredits(t *testing.T) {
	ctx := context.Background()
	store, _ := scanFixture(t, map[string]AudioMetadata{
		"1.mp3": {Title: "Solo", Artist: "A", AlbumArtist: "A", Album: "First"},
		"2.mp3": {Title: "Duet", Artist: "A feat. B", AlbumArtist: "A", Album: "First"},
		"3.mp3": {Title: "Hit", Artist: "A", AlbumArtist: "Various Artists", Album: "Summer"},
	})
	want := map[string][]string{
		"A":               {"First", "Summer"},
		"A feat. B":       {"First"},
		"Various Artists": {"Summer"},
	}
	wantTracks := map[string]int{"A": 3, "A feat. B": 1, "Various Artists": 1}

	artists, err := store.Artists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(artists) != len(want) {
		t.Fatalf("artists = %+v", artists)
	}
	stats, err := store.Stats(ctx)
	if err != nil || stats.Artists != len(want) {
		t.Fatalf("stats = %+v, %v", stats, err)
	}
	for _, artist := range artists {
		albums, err := store.ArtistAlbums(ctx, artist.ID)
		if err != nil {
			t.Fatal(err)
		}
		titles := []string{}
		for _, album := range albums {
			titles = append(titles, album.Title)
		}
		if !slices.Equal(titles, want[artist.Name]) || artist.AlbumCount != len(albums) {
			t.Errorf("%s: count %d, albums %v; want %v", artist.Name, artist.AlbumCount, titles, want[artist.Name])
		}
		tracks, err := store.TracksFiltered(ctx, TrackFilter{ArtistID: artist.ID})
		if err != nil {
			t.Fatal(err)
		}
		if artist.TrackCount != wantTracks[artist.Name] || len(tracks) != artist.TrackCount {
			t.Errorf("%s: count %d, %d tracks; want %d", artist.Name, artist.TrackCount, len(tracks), wantTracks[artist.Name])
		}
		filtered, err := store.AlbumsFiltered(ctx, AlbumFilter{ArtistID: artist.ID})
		if err != nil || len(filtered) != len(albums) {
			t.Errorf("%s: filtered albums %+v, %v", artist.Name, filtered, err)
		}
		if summary, err := store.ArtistSummary(ctx, artist.ID); err != nil || summary != artist {
			t.Errorf("summary %+v, %v; want %+v", summary, err, artist)
		}
		found, err := store.Search(ctx, artist.Name, 20)
		if err != nil || !slices.Contains(found.Artists, artist) {
			t.Errorf("search %q = %+v, %v", artist.Name, found.Artists, err)
		}
	}
}

func TestSearchIgnoresAccentsAndMatchesWordBeginnings(t *testing.T) {
	ctx := context.Background()
	store, _ := scanFixture(t, map[string]AudioMetadata{
		"1.mp3": {Title: "Malamente", Artist: "Rosalía", Album: "El Mal Querér"},
		"2.mp3": {Title: "Yesterday", Artist: "The Beatles", Album: "Help!"},
		"3.mp3": {Title: "Thunderstruck", Artist: "AC/DC", Album: "Razors"},
	})
	owner := NativeFavoriteOwner("fixture-owner")
	if _, err := store.CreatePlaylist(ctx, owner, "Canción de Ñu", "", nil); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string][4]int{ // artists, albums, tracks, playlists
		"rosalia":       {1, 1, 1, 0},
		"ROSALÍA":       {1, 1, 1, 0},
		"mal querer":    {0, 1, 1, 0},
		"beat":          {1, 1, 1, 0},
		"beatles yest":  {0, 0, 1, 0},
		"AC/DC":         {1, 1, 1, 0},
		"ac / dc":       {0, 0, 1, 0},
		`"beat" OR x`:   {0, 0, 0, 0},
		"100%":          {0, 0, 0, 0},
		"cancion de nu": {0, 0, 0, 1},
	} {
		got, err := store.SearchFiltered(ctx, query, 20, SearchFilter{CollectionOwner: owner})
		if err != nil {
			t.Fatalf("search %q: %v", query, err)
		}
		if counts := [4]int{len(got.Artists), len(got.Albums), len(got.Tracks), len(got.Playlists)}; counts != want {
			t.Errorf("search %q = %v; want %v", query, counts, want)
		}
	}
}
