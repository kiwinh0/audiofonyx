package acquisition

import "testing"

func TestScoreCandidateAcceptsCloseMatch(t *testing.T) {
	t.Parallel()
	wanted := Wanted{Title: "Harbour Lullaby", Artist: "Paper Boats", DurationMs: 354000}
	candidate := Candidate{
		Title:      "Paper Boats – Harbour Lullaby (Official Video Remastered)",
		Artist:     "Paper Boats Official",
		DurationMs: 360000,
	}
	scored := scoreCandidate(wanted, candidate)
	if !scored.Accepted {
		t.Fatalf("expected accepted candidate, reasons: %v", scored.Reasons)
	}
	if scored.Score < 70 {
		t.Fatalf("score = %.1f, want >= 70; reasons: %v", scored.Score, scored.Reasons)
	}
	if len(scored.Reasons) < 3 {
		t.Fatalf("reasons = %v, want at least title/artist/duration", scored.Reasons)
	}
}

func TestScoreCandidateRejectsLiveVersion(t *testing.T) {
	t.Parallel()
	wanted := Wanted{Title: "Harbour Lullaby", Artist: "Paper Boats", DurationMs: 354000}
	candidate := Candidate{Title: "Paper Boats - Harbour Lullaby (Live At The Pier)", Artist: "Paper Boats", DurationMs: 354000}
	scored := scoreCandidate(wanted, candidate)
	if scored.Accepted {
		t.Fatalf("live version was accepted: %+v", scored)
	}
	found := false
	for _, reason := range scored.Reasons {
		if reason == "rejected_version live" {
			found = true
		}
	}
	if !found {
		t.Fatalf("reasons = %v, want live version rejection", scored.Reasons)
	}
}

func TestScoreCandidateAllowsLiveWhenRequested(t *testing.T) {
	t.Parallel()
	wanted := Wanted{Title: "Harbour Lullaby (Live)", Artist: "Paper Boats", DurationMs: 354000}
	candidate := Candidate{Title: "Harbour Lullaby (Live At The Pier)", Artist: "Paper Boats", DurationMs: 354000}
	scored := scoreCandidate(wanted, candidate)
	if !scored.Accepted {
		t.Fatalf("requested live version rejected: %v", scored.Reasons)
	}
}

func TestScoreCandidateRejectsWrongArtistAndFarDuration(t *testing.T) {
	t.Parallel()
	wanted := Wanted{Title: "Harbour Lullaby", Artist: "Paper Boats", DurationMs: 354000}
	wrongArtist := scoreCandidate(wanted, Candidate{Title: "Harbour Lullaby", Artist: "A Tribute Band", DurationMs: 354000})
	if wrongArtist.Accepted {
		t.Fatalf("wrong artist accepted: %+v", wrongArtist)
	}
	farDuration := scoreCandidate(wanted, Candidate{Title: "Harbour Lullaby", Artist: "Paper Boats", DurationMs: 450000})
	if farDuration.Accepted {
		t.Fatalf("far duration accepted: %+v", farDuration)
	}
}

func TestScoreCandidateNormalisesDiacritics(t *testing.T) {
	t.Parallel()
	wanted := Wanted{Title: "Canción de prueba", Artist: "Otra Banda"}
	scored := scoreCandidate(wanted, Candidate{Title: "Cancion de prueba", Artist: "otra banda"})
	if !scored.Accepted || scored.Score < 95 {
		t.Fatalf("diacritic candidate = %+v", scored)
	}
}

func TestUnwantedVariantHandlesMultiWordPhrases(t *testing.T) {
	t.Parallel()
	if variant, keyword := unwantedVariant("Song", "Song (en vivo)"); !variant || keyword != "en vivo" {
		t.Fatalf("unwantedVariant = %v, %q", variant, keyword)
	}
	if variant, _ := unwantedVariant("Song (en vivo)", "Song (En Vivo)"); variant {
		t.Fatal("requested version was treated as an unwanted variant")
	}
}

// A YouTube search result carries the channel as its artist, which is often a
// label or a VEVO channel while the artist is named in the video title.
func TestScoreCandidateReadsTheArtistOfAVideoUpload(t *testing.T) {
	wanted := Wanted{Title: "Robarte un Beso", Artist: "Carlos Vives", DurationMs: 195_000}
	for _, candidate := range []Candidate{
		{Title: "Carlos Vives - Robarte un Beso (Official Video)", Artist: "Sony Music Latin", DurationMs: 196_000},
		{Title: "Carlos Vives – Robarte un Beso", Artist: "CarlosVivesVEVO", DurationMs: 196_000},
		{Title: "Robarte un Beso | Carlos Vives", Artist: "Letras y más", DurationMs: 196_000},
		{Title: "Robarte un Beso", Artist: "CarlosVivesVEVO", DurationMs: 196_000},
	} {
		if got := scoreCandidate(wanted, candidate); !got.Accepted || got.Score < 90 {
			t.Errorf("%q by %q: accepted=%v score=%v %v", candidate.Title, candidate.Artist, got.Accepted, got.Score, got.Reasons)
		}
	}
	for _, candidate := range []Candidate{
		{Title: "Otro Artista - Robarte un Beso", Artist: "Sony Music Latin", DurationMs: 196_000},
		{Title: "Carlos Vives - Robarte un Beso (Cover)", Artist: "Sony Music Latin", DurationMs: 196_000},
		{Title: "Robarte un Beso, homenaje a Carlos Vives", Artist: "Otro Artista", DurationMs: 196_000},
	} {
		if got := scoreCandidate(wanted, candidate); got.Accepted {
			t.Errorf("%q by %q must be rejected: %v", candidate.Title, candidate.Artist, got.Reasons)
		}
	}
}
