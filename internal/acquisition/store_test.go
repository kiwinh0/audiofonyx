package acquisition

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestCreateWantedPersistsMusicBrainzIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := NewStore(db.DB)
	input := Input{
		Title:                     "From The Start",
		Artist:                    "Laufey",
		MusicBrainzRecordingID:    "recording-1",
		MusicBrainzReleaseID:      "release-1",
		MusicBrainzReleaseGroupID: "release-group-1",
		MusicBrainzArtistID:       "artist-1",
	}
	wanted, err := store.Create(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if wanted.MusicBrainzRecordingID != "recording-1" ||
		wanted.MusicBrainzReleaseID != "release-1" ||
		wanted.MusicBrainzReleaseGroupID != "release-group-1" ||
		wanted.MusicBrainzArtistID != "artist-1" {
		t.Fatalf("wanted identity = %+v", wanted)
	}
	got, err := store.Get(ctx, wanted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MusicBrainzRecordingID != "recording-1" || got.MusicBrainzReleaseGroupID != "release-group-1" {
		t.Fatalf("reloaded identity = %+v", got)
	}
}
