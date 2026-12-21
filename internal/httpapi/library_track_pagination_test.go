package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestNativeTrackPagesHaveStableTieBreakersBeyondThousand(t *testing.T) {
	t.Parallel()
	opts, db := testOptions(t)
	opts.Library = library.NewStore(db.DB)
	handler := New(opts)

	// IDs are inserted in reverse order to expose ties resolved by insertion
	// order rather than by a declared secondary ordering.
	const seed = `
		INSERT INTO artists (id, name, name_key, created_at) VALUES
			('tie-artist', 'The Artist', 'the artist', ''),
			('first-artist', 'A First Artist', 'a first artist', '');
		INSERT INTO albums (id, title, title_key, artist_id, created_at) VALUES
			('tie-album', 'The Album', 'the album', 'tie-artist', ''),
			('first-album', 'A First Album', 'a first album', 'first-artist', '');
		WITH RECURSIVE n(i) AS (VALUES(1028) UNION ALL SELECT i-1 FROM n WHERE i>1)
		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, disc_number,
			track_number, year, genre, duration_ms, added_at, updated_at, missing_at)
		SELECT printf('track-%04d', i), printf('%04d.mp3', i), 1, 0,
			CASE WHEN i=1028 THEN 'A First Song' ELSE 'The Tied Song' END,
			CASE WHEN i=1028 THEN 'first-artist' ELSE 'tie-artist' END,
			CASE WHEN i=1028 THEN 'first-album' ELSE 'tie-album' END,
			1, 1, CASE WHEN i=1028 THEN '2030' ELSE '2024' END,
			CASE WHEN i=1026 THEN 'Jazz' ELSE 'Rock' END,
			CASE WHEN i=1028 THEN 120000 ELSE 90000 END,
			CASE WHEN i=1028 THEN '2030-01-01' ELSE '2024-01-01' END,
			'', CASE WHEN i=1027 THEN 'missing' END
		FROM n;`
	if _, err := db.ExecContext(t.Context(), seed); err != nil {
		t.Fatal(err)
	}
	fullOrder := []string{"track-1028"}
	for n := 1; n <= 1025; n++ {
		fullOrder = append(fullOrder, fmt.Sprintf("track-%04d", n))
	}

	for _, sort := range []string{"artist", "title", "album", "year", "recent", "duration"} {
		t.Run(sort, func(t *testing.T) {
			for _, offset := range []int{0, 1000, 1026, 1000} {
				params := url.Values{
					"sort": {sort}, "limit": {"1000"}, "offset": {strconv.Itoa(offset)}, "genre": {"rock"},
				}
				rec := doJSON(t, handler, http.MethodGet, "/api/v1/library/tracks?"+params.Encode(), nil)
				if rec.Code != http.StatusOK {
					t.Fatalf("tracks offset %d: HTTP %d: %s", offset, rec.Code, rec.Body.String())
				}
				page := decodeBody[struct {
					Tracks []library.Track `json:"tracks"`
				}](t, rec).Tracks
				ids := make([]string, len(page))
				for i, track := range page {
					ids[i] = track.ID
				}
				want := fullOrder[offset:min(offset+1000, len(fullOrder))]
				if len(ids) != len(want) {
					t.Fatalf("offset %d: got %d tracks; want %d", offset, len(ids), len(want))
				}
				if !slices.Equal(ids, want) {
					for i, id := range ids {
						if id != want[i] {
							t.Fatalf("offset %d index %d: got %s, want %s", offset, i, id, want[i])
						}
					}
				}
			}
		})
	}
}
