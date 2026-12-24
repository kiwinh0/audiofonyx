package catalog

import "testing"

func TestCoverNames(t *testing.T) {
	for _, tc := range []struct {
		left, right string
		want        bool
	}{
		{"Nevermind", "Nevermind (Remastered)", true},
		{"Bohemian Rhapsody (Official Video)", "Bohemian Rhapsody", true},
		{"Canción - Remastered 2011", "Cancion", true},
		{"Song feat. Someone", "Song (with Someone)", true},
		{"Song", "Song (Live)", false},
		{"Song", "Another Song", false},
		{"(Official Video)", "", false},
		{"夜に駆ける", "夜に駆ける", true},
	} {
		if got := sameName(tc.left, tc.right); got != tc.want {
			t.Errorf("sameName(%q, %q) = %v", tc.left, tc.right, got)
		}
	}
	for _, tc := range []struct {
		credited, found string
		want            bool
	}{
		{"Queen - Topic", "Queen", true},
		{"MichaelJacksonVEVO", "Michael Jackson", true},
		{"Rosalía, Bad Bunny", "ROSALIA", true},
		{"Simon & Garfunkel", "Simon & Garfunkel", true},
		{"Queen", "Queens of the Stone Age", false},
		{"", "", false},
	} {
		if got := sameArtist(tc.credited, tc.found); got != tc.want {
			t.Errorf("sameArtist(%q, %q) = %v", tc.credited, tc.found, got)
		}
	}
}
