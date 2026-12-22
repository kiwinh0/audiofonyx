package httpapi

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestNativeArtistAndSearchPagination(t *testing.T) {
	opts, db := testOptions(t)
	opts.Library = library.NewStore(db.DB)
	handler := New(opts)
	const seed = `
		WITH RECURSIVE n(i) AS (VALUES(535) UNION ALL SELECT i-1 FROM n WHERE i>1)
		INSERT INTO artists (id,name,name_key,created_at)
		SELECT printf('ar%04d',i), printf('Fixture %04d',i), printf('fixture %04d',i), '' FROM n;
		INSERT INTO albums (id,title,title_key,artist_id,created_at)
		SELECT id, name, name_key, id, '' FROM artists;
		INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at,media_kind)
		SELECT id, id||'.mp3',1,0,'Fixture track',id,id,'','',
			CASE WHEN id='ar0001' THEN 'podcast' ELSE 'music' END FROM artists;
		INSERT INTO tracks_fts (track_id,title,artist,album)
		SELECT id,'Fixture track','Fixture artist','Fixture album' FROM tracks;`
	if _, err := db.ExecContext(t.Context(), seed); err != nil {
		t.Fatal(err)
	}
	type payload struct {
		library.SearchResults
		Paginated bool `json:"paginated"`
	}
	get := func(path string) payload {
		t.Helper()
		w := doJSON(t, handler, http.MethodGet, path, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return decodeBody[payload](t, w)
	}
	old := get("/api/v1/library/artists")
	if old.Paginated || len(old.Artists) != 534 {
		t.Fatalf("legacy directory: %t / %d", old.Paginated, len(old.Artists))
	}
	first := get("/api/v1/library/artists?limit=9999")
	tail := get("/api/v1/library/artists?offset=500&limit=100")
	if !first.Paginated || !tail.Paginated || len(first.Artists) != 500 || len(tail.Artists) != 34 ||
		first.Artists[0].ID != "ar0002" || tail.Artists[0].ID != "ar0502" {
		t.Fatalf("artist pages incorrect: %t / %d; %t / %d", first.Paginated, len(first.Artists), tail.Paginated, len(tail.Artists))
	}
	seen := map[string]bool{}
	for offset := 0; offset < 600; offset += 100 {
		page := get(fmt.Sprintf("/api/v1/library/search?q=fixture&offset=%d&limit=999", offset))
		want := max(0, min(534-offset, 100))
		if !page.Paginated || len(page.Tracks) != want || len(page.Artists) != want || len(page.Albums) != want {
			t.Fatalf("search offset %d: paginated=%t tracks=%d artists=%d albums=%d", offset, page.Paginated, len(page.Tracks), len(page.Artists), len(page.Albums))
		}
		for _, track := range page.Tracks {
			if seen[track.ID] || track.MediaKind != "music" || track.ID == "ar0001" {
				t.Fatalf("unexpected search hit %+v", track)
			}
			seen[track.ID] = true
		}
	}
}
