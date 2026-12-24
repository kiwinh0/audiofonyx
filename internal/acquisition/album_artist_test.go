package acquisition

import (
	"context"
	"testing"
)

func TestAlbumArtistIsKept(t *testing.T) {
	h := newTestHarness(t, nil, nil, nil)
	created, err := h.store.Create(context.Background(), Input{
		Title: "Surrender to Love", Artist: "Ray Charles", Album: "Hits", AlbumArtist: " Laura Pausini ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Artist != "Ray Charles" || created.AlbumArtist != "Laura Pausini" {
		t.Fatalf("artist %q, album artist %q", created.Artist, created.AlbumArtist)
	}
}
