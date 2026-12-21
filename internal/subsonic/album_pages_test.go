package subsonic

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestAlbumListsPageTheFullCatalogue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "catalogue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Album 1025 belongs to the last artist but is first by title and year.
	// Albums 499 and 500 share a title across the first page boundary.
	const seed = `
		WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<1026)
		INSERT INTO artists (id, name, name_key, created_at)
		SELECT printf('ar%04d', i), printf('Artist %04d', i), printf('artist %04d', i), '' FROM n;

		WITH names AS (
			SELECT substr(id, 3) AS n, id AS artist_id,
				CASE WHEN id='ar1025' THEN '00 First'
				     WHEN id='ar0500' THEN 'Album 0499'
				     ELSE 'Album ' || substr(id, 3) END AS title,
				CASE WHEN id='ar1025' THEN '2026'
				     WHEN id='ar0001' THEN '9000-01'
				     ELSE '' END AS year
			FROM artists
		)
		INSERT INTO albums (id, title, title_key, artist_id, year, created_at)
		SELECT 'al' || n, title, lower(title), artist_id, year, '' FROM names;

		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at, missing_at)
		SELECT id, id || '.mp3', 1, 0, 'Fixture track', artist_id, id, '', '',
			CASE WHEN id='al1026' THEN 'missing' END FROM albums;`
	if _, err := db.ExecContext(ctx, seed); err != nil {
		t.Fatal(err)
	}
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	creds := NewCredentialStore(settings.New(db.DB), keyring)
	if err := creds.Set(ctx, "admin", "s3cret"); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(library.NewStore(db.DB), creds, "test-version", nil, nil)
	artistOrder := make([]string, 1025)
	for i := range artistOrder {
		artistOrder[i] = fmt.Sprintf("al%04d", i+1)
	}
	nameOrder := append([]string{"al1025"}, artistOrder[:1024]...)

	for _, tc := range []struct {
		kind  string
		order []string
	}{
		{"alphabeticalByArtist", artistOrder},
		{"alphabeticalByName", nameOrder},
		{"byYear", nameOrder},
		{"recent", artistOrder}, // Existing fallback until supported.
	} {
		t.Run(tc.kind, func(t *testing.T) {
			for _, legacy := range []bool{false, true} {
				method := "getAlbumList2"
				if legacy {
					method = "getAlbumList"
				}
				getPage := func(offset int) []string {
					t.Helper()
					q := authQuery()
					q.Set("type", tc.kind)
					q.Set("size", "500")
					q.Set("offset", fmt.Sprint(offset))
					rec := doRequest(t, handler, http.MethodGet, "/rest/"+method+".view?"+q.Encode(), nil)
					body := decode(t, rec)
					if body.Status != "ok" {
						t.Fatalf("%s offset %d: %s", method, offset, rec.Body.String())
					}
					albums := body.AlbumList2.Album
					if legacy {
						albums = body.AlbumList.Album
					}
					ids := make([]string, 0, len(albums))
					for _, album := range albums {
						ids = append(ids, album.ID)
					}
					return ids
				}
				for _, offset := range []int{0, 500, 1000, 1025, 500} {
					got := getPage(offset)
					want := tc.order[offset:min(offset+500, len(tc.order))]
					if len(got) != len(want) {
						t.Fatalf("%s offset %d: got %d albums, want %d", method, offset, len(got), len(want))
					}
					if !slices.Equal(got, want) {
						for i, id := range got {
							if id != want[i] {
								t.Fatalf("%s offset %d index %d: got %s, want %s", method, offset, i, id, want[i])
							}
						}
					}
				}
			}
		})
	}
}
