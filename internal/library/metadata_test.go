package library

import (
	"context"
	"path/filepath"
	"testing"
)

func TestEditingATrackKeepsItsAlbum(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name      string
		edit      func(*TrackMetadataInput)
		sameAlbum bool
		artist    string
	}{
		{"genre", func(in *TrackMetadataInput) { in.Genre = "Pop" }, true, "Various Artists"},
		{"track artist", func(in *TrackMetadataInput) { in.Artist = "Someone" }, true, "Various Artists"},
		{"album title", func(in *TrackMetadataInput) { in.Album = "Winter" }, false, "Various Artists"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, _ := scanFixture(t, map[string]AudioMetadata{
				"1.mp3": {Title: "Hit", Artist: "A", AlbumArtist: "Various Artists", Album: "Summer"},
				"2.mp3": {Title: "Other", Artist: "B", AlbumArtist: "Various Artists", Album: "Summer"},
			})
			found, err := store.Search(ctx, "hit", 5)
			if err != nil || len(found.Tracks) != 1 {
				t.Fatalf("find track: %+v, %v", found.Tracks, err)
			}
			before := found.Tracks[0]
			input, err := store.TrackMetadata(ctx, before.ID)
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(&input)
			if err := store.UpdateTrackMetadata(ctx, before.ID, input); err != nil {
				t.Fatal(err)
			}
			after, err := store.Track(ctx, before.ID)
			if err != nil {
				t.Fatal(err)
			}
			album, err := store.Album(ctx, after.AlbumID)
			if err != nil || (after.AlbumID == before.AlbumID) != tc.sameAlbum || album.Artist != tc.artist {
				t.Fatalf("album %+v, %v; was %s", album.Album, err, before.AlbumID)
			}
		})
	}
	t.Run("own album follows the new artist name", func(t *testing.T) {
		store, _ := scanFixture(t, map[string]AudioMetadata{"1.mp3": {Title: "Hit", Artist: "Beatels", Album: "Help"}})
		found, err := store.Search(ctx, "hit", 5)
		if err != nil || len(found.Tracks) != 1 {
			t.Fatal(found.Tracks, err)
		}
		if err := store.UpdateTrackMetadata(ctx, found.Tracks[0].ID, TrackMetadataInput{Title: "Hit", Artist: "Beatles", Album: "Help"}); err != nil {
			t.Fatal(err)
		}
		albums, err := store.Albums(ctx, "", 10, 0)
		if err != nil || len(albums) != 1 || albums[0].Artist != "Beatles" {
			t.Fatalf("albums = %+v, %v", albums, err)
		}
	})
}

func TestCorrectedTagsReachTheArtistAndAlbum(t *testing.T) {
	ctx := context.Background()
	for _, locked := range []bool{false, true} {
		store, _ := openTestDB(t)
		root := t.TempDir()
		one, two := filepath.Join(root, "1.mp3"), filepath.Join(root, "2.mp3")
		inspector := fakeInspector{metadata: map[string]AudioMetadata{}}
		scanner := NewScanner(store.db, inspector)
		tag := func(path, artist, album, year string) Album {
			t.Helper()
			writeTestFile(t, path, path+artist+album+year)
			inspector.metadata[path] = AudioMetadata{Title: filepath.Base(path), Artist: artist, Album: album, Year: year}
			if _, err := scanner.Scan(ctx, []string{root}); err != nil {
				t.Fatal(err)
			}
			albums, err := store.Albums(ctx, "", 10, 0)
			if err != nil || len(albums) != 1 {
				t.Fatalf("albums = %+v, %v", albums, err)
			}
			return albums[0]
		}
		first := tag(one, "queen", "jazz", "1987")
		if album := tag(two, "QUEEN", "JAZZ", "1987"); album.Artist != "queen" || album.Title != "jazz" {
			t.Fatalf("a new file renamed the album: %+v", album)
		}
		if locked {
			if _, err := store.db.ExecContext(ctx, `UPDATE tracks SET metadata_locked = 1 WHERE file_path = ?`, two); err != nil {
				t.Fatal(err)
			}
		}
		album := tag(one, "Queen", "Jazz", "1978")
		if album.ID != first.ID || album.Year != "1987" {
			t.Fatalf("one of two tracks changed: %+v", album)
		}
		if corrected := album.Artist == "Queen" && album.Title == "Jazz"; corrected == locked {
			t.Fatalf("locked %v: %+v", locked, album)
		}
		if album = tag(two, "Queen", "Jazz", "1978"); (album.Year == "1978") == locked {
			t.Fatalf("locked %v: year of %+v", locked, album)
		}
	}
}
