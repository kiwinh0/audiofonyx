package library

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestLibraryCatalogueRecordingIDsOnlyIncludeActiveMusicBrainzSources(t *testing.T) {
	store, _ := openTestDB(t)
	ctx := t.Context()
	root := t.TempDir()
	metadata := make(map[string]AudioMetadata)
	for index, fixture := range []struct {
		file, title, album, year string
	}{
		{"original.mp3", "Shared Song", "First Record", "1998"},
		{"deluxe.mp3", "Shared Song", "First Record (Deluxe)", "2025"},
		{"missing.mp3", "Alternate Recording", "First Record (Deluxe)", "2025"},
	} {
		path := filepath.Join(root, fixture.file)
		writeTestFile(t, path, fixture.file)
		metadata[path] = AudioMetadata{
			Title: fixture.title, Artist: "Fixture Artist", AlbumArtist: "Fixture Artist",
			Album: fixture.album, Year: fixture.year, TrackNumber: index + 1, Codec: "mp3",
		}
	}
	if _, err := NewScanner(store.db, fakeInspector{metadata: metadata}).Scan(ctx, []string{root}); err != nil {
		t.Fatal(err)
	}
	tracks, err := store.TracksFiltered(ctx, TrackFilter{Limit: 10})
	if err != nil || len(tracks) != 3 {
		t.Fatalf("seed tracks count = %d, err = %v", len(tracks), err)
	}
	for _, track := range tracks {
		id := "shared-recording"
		if track.Title == "Alternate Recording" {
			id = "missing-recording"
			if _, err := store.db.ExecContext(ctx, "UPDATE tracks SET missing_at = 'fixture' WHERE id = ?", track.ID); err != nil {
				t.Fatal(err)
			}
		}
		if err := store.AddTrackSource(ctx, track.ID, "musicbrainz", id, ""); err != nil {
			t.Fatal(err)
		}
		if err := store.AddTrackSource(ctx, track.ID, "fixture", "not-a-recording", ""); err != nil {
			t.Fatal(err)
		}
	}

	catalogue, err := store.LibraryCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalogue.Albums) != 2 || len(catalogue.Tracks) != 2 {
		t.Fatalf("separately titled editions should exist as two albums and two active tracks: albums=%d tracks=%d",
			len(catalogue.Albums), len(catalogue.Tracks))
	}
	if !slices.Equal(catalogue.MusicBrainzRecordingIDs, []string{"shared-recording"}) {
		t.Fatalf("active recording IDs = %v; want one ID for the recording shared across different releases",
			catalogue.MusicBrainzRecordingIDs)
	}
}

func TestLibrarySearchRecordingIDsRespectResultScopeAndUnknowns(t *testing.T) {
	store, _ := openTestDB(t)
	ctx := t.Context()
	root := t.TempDir()
	meta := make(map[string]AudioMetadata)
	for index, f := range []struct{ file, title, album, year string }{
		{"original.mp3", "Shared Song", "First Record", "1998"},
		{"deluxe.mp3", "Shared Song", "First Record (Deluxe)", "2025"},
		{"unknown.mp3", "Shared Song", "Unidentified Edition", "2024"},
		{"outside.mp3", "Other Song", "Other Record", "2020"},
		{"missing.mp3", "Missing Song", "First Record (Deluxe)", "2025"},
	} {
		path := filepath.Join(root, f.file)
		writeTestFile(t, path, f.file)
		meta[path] = AudioMetadata{Title: f.title, Artist: "Fixture Artist", AlbumArtist: "Fixture Artist",
			Album: f.album, Year: f.year, TrackNumber: index + 1, Codec: "mp3"}
	}
	if _, err := NewScanner(store.db, fakeInspector{metadata: meta}).Scan(ctx, []string{root}); err != nil {
		t.Fatal(err)
	}
	tracks, err := store.TracksFiltered(ctx, TrackFilter{Limit: 10})
	if err != nil || len(tracks) != len(meta) {
		t.Fatalf("seed tracks count = %d, err = %v", len(tracks), err)
	}
	for _, track := range tracks {
		var recording string
		switch track.Album {
		case "First Record", "First Record (Deluxe)":
			recording = "shared-recording"
		case "Other Record":
			recording = "outside-recording"
		case "Unidentified Edition":
			if err := store.AddTrackSource(ctx, track.ID, "fixture", "not-a-recording", ""); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if track.Title == "Missing Song" {
			recording = "missing-recording"
			if _, err := store.db.ExecContext(ctx, "UPDATE tracks SET missing_at = 'fixture' WHERE id = ?", track.ID); err != nil {
				t.Fatal(err)
			}
		}
		if err := store.AddTrackSource(ctx, track.ID, "musicbrainz", recording, ""); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		query string
		year  string
		count int
		ids   []string
	}{
		{"First Record", "", 2, []string{"shared-recording"}},
		{"Shared Song", "", 3, []string{"shared-recording"}},
		{"Shared Song", "2024", 1, nil}, // Identical title/artist, no explicit source.
		{"Other Record", "", 1, []string{"outside-recording"}},
		{"Missing Song", "", 0, nil},
	} {
		result, err := store.SearchFiltered(ctx, tc.query, 20, SearchFilter{Year: tc.year})
		if err != nil || len(result.Tracks) != tc.count || !slices.Equal(result.MusicBrainzRecordingIDs, tc.ids) {
			t.Fatalf("search %q year %q: tracks=%d, ids=%v, err=%v; want tracks=%d, ids=%v", tc.query, tc.year,
				len(result.Tracks), result.MusicBrainzRecordingIDs, err, tc.count, tc.ids)
		}
	}
}
