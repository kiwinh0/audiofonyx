package acquisition

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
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

func TestStatusesAreListedAndClearedApart(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := NewStore(db.DB)
	manager := &Manager{store: store}
	// The failure is the oldest, behind more finished downloads than fit.
	for i, state := range []string{StateFailed, StateCancelled, StateDownloading, StateQueued, StateReady, StateReady, StateReady} {
		item, err := store.Create(ctx, Input{Title: state})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "UPDATE wanted_tracks SET state = ?, created_at = ? WHERE id = ?",
			state, fmt.Sprintf("2026-01-01T00:00:0%dZ", i), item.ID); err != nil {
			t.Fatal(err)
		}
	}
	states := func(limit int) string {
		items, err := manager.ListByStatus(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, item := range items {
			got = append(got, item.State)
		}
		return strings.Join(got, " ")
	}
	if got := states(2); got != "ready ready queued downloading cancelled failed" {
		t.Fatalf("two of each = %q", got)
	}
	if _, err := manager.ClearHistory(ctx, StateQueued); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("clearing the queue = %v", err)
	}
	if n, err := manager.ClearHistory(ctx, StateReady); err != nil || n != 3 {
		t.Fatalf("cleared = %d, %v", n, err)
	}
	if got := states(9); got != "queued downloading cancelled failed" {
		t.Fatalf("left = %q", got)
	}
}

func TestWantedReportsTheSourceOfTheChosenResult(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := NewStore(db.DB)
	wanted, err := store.Create(ctx, Input{Title: "Song", Artist: "Artist"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceCandidates(ctx, wanted.ID, []Candidate{
		{Provider: "ytmusic", URL: "https://example.test/a", Title: "Other", Score: 90},
		{Provider: "youtube", URL: "https://example.test/b", Title: "Song", Score: 80, Accepted: true},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, wanted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != "youtube" {
		t.Fatalf("source = %q, want the accepted result's provider", got.Source)
	}
}
