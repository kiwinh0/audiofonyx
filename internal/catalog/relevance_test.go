package catalog

import "testing"

func TestRankSearchResultsRemovesPopularNoise(t *testing.T) {
	t.Parallel()
	results := SearchResults{
		Artists: []Artist{
			{Name: "Andrea Bocelli"},
			{Name: "Laura Pausini & Bebe"},
			{Name: "Laura Pausini"},
		},
		Albums: []Album{
			{Title: "Escucha", Artist: "Luis Fonsi"},
			{Title: "Laura Pausini - Spanish Version", Artist: "Laura Pausini"},
			{Title: "25 Aniversario", Artist: "Laura Pausini"},
		},
		Tracks: []Track{
			{Title: "Se Fue", Artist: "Rauw Alejandro", Album: "Cosa Nuestra"},
			{Title: "Se fué", Artist: "Laura Pausini", Album: "Laura Pausini - Spanish Version"},
		},
	}
	rankSearchResults(" LAURA PAUSINI ", &results)
	if len(results.Artists) != 2 || results.Artists[0].Name != "Laura Pausini" {
		t.Fatalf("ranked artists = %+v", results.Artists)
	}
	if len(results.Albums) != 2 {
		t.Fatalf("ranked albums = %+v", results.Albums)
	}
	for _, album := range results.Albums {
		if album.Artist != "Laura Pausini" {
			t.Fatalf("unrelated album survived: %+v", album)
		}
	}
	if len(results.Tracks) != 1 || results.Tracks[0].Artist != "Laura Pausini" {
		t.Fatalf("ranked tracks = %+v", results.Tracks)
	}
}

func TestNormalizeSearchTextFoldsAccents(t *testing.T) {
	t.Parallel()
	if got := normalizeSearchText("  LAURA   PAUSINI  "); got != "laura pausini" {
		t.Fatalf("normalized = %q", got)
	}
	if got := normalizeSearchText("Se fué"); got != "se fue" {
		t.Fatalf("accent normalized = %q", got)
	}
}

func TestRankMBSearchResultsRemovesNoise(t *testing.T) {
	t.Parallel()
	results := MBSearchResults{
		Artists: []MBArtist{
			{Name: "Silvia Pausini"},
			{Name: "Laura Pausini"},
			{Name: "Laura Nyro"},
		},
		Recordings: []MBRecording{
			{Title: "Michael Introduces Laura Pausini (live)", ArtistCredit: "Michael Bublé"},
			{Title: "Se fue", ArtistCredit: "Laura Pausini"},
		},
	}
	rankMBSearchResults("laura pausini", &results)
	if len(results.Artists) != 1 || results.Artists[0].Name != "Laura Pausini" {
		t.Fatalf("ranked MB artists = %+v", results.Artists)
	}
	if len(results.Recordings) != 1 || results.Recordings[0].ArtistCredit != "Laura Pausini" {
		t.Fatalf("ranked MB recordings = %+v", results.Recordings)
	}
}
