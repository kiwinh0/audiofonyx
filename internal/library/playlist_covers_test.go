package library

import (
	"context"
	"reflect"
	"testing"
)

func TestPlaylistCoversTakeOneTrackPerAlbumInListOrder(t *testing.T) {
	store, alpha, beta := collectionFixture(t)
	ctx := context.Background()
	owner := NativeFavoriteOwner("fixture-owner")
	created, err := store.CreatePlaylist(ctx, owner, "Road Trip", "", []string{beta, alpha})
	if err != nil {
		t.Fatalf("CreatePlaylist: %v", err)
	}
	covers := func(owner FavoriteOwner) []string {
		t.Helper()
		all, err := store.Playlists(ctx, owner)
		if err != nil {
			t.Fatalf("Playlists: %v", err)
		}
		if len(all) == 0 {
			return nil
		}
		return all[0].CoverTrackIDs
	}
	if got := covers(owner); got != nil {
		t.Fatalf("covers without artwork = %v", got)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE tracks SET has_cover = 1`); err != nil {
		t.Fatalf("mark covers: %v", err)
	}
	// Both tracks share an album, so it counts once, with the first of the list.
	if got := covers(owner); !reflect.DeepEqual(got, []string{beta}) {
		t.Fatalf("covers = %v, want [%s] (created %s)", got, beta, created.ID)
	}
	if got := covers(NativeFavoriteOwner("someone-else")); got != nil {
		t.Fatalf("another owner's covers = %v", got)
	}
}
