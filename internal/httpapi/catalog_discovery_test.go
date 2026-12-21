package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/catalog"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestDiscoveryMatchesLibraryBeyondLegacyCaps(t *testing.T) {
	t.Parallel()
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	user, err := opts.Auth.CreateUser(ctx, "fixture-admin", "only-a-test-password", auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	session, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	// The named entries sort after 1,025 ordinary albums/tracks. The last
	// entry is missing on disk and must not count as part of the library.
	const seed = `
		WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<1025)
		INSERT INTO artists (id, name, name_key, created_at)
		SELECT printf('ar%04d', i), printf('Artist %04d', i), printf('artist %04d', i), '' FROM n;

		INSERT INTO artists (id, name, name_key, created_at) VALUES
			('owned-artist', 'Zélia & Ensemble', 'zélia & ensemble', ''),
			('missing-artist', 'ZZ Absent', 'zz absent', '');

		INSERT INTO albums (id, title, title_key, artist_id, created_at)
		SELECT id, 'Fixture Album', 'fixture album', id, '' FROM artists WHERE id LIKE 'ar%';

		INSERT INTO albums (id, title, title_key, artist_id, created_at) VALUES
			('owned-album', 'Sólo — Vol. Ⅱ', 'sólo — vol. ⅱ', 'owned-artist', ''),
			('missing-album', 'Absent Album', 'absent album', 'missing-artist', '');

		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at, missing_at)
		SELECT id, id || '.mp3', 1, 0,
			CASE id WHEN 'owned-album' THEN 'Café e Sol' WHEN 'missing-album' THEN 'Absent Track' ELSE 'Fixture Track' END,
			artist_id, id, '', '', CASE WHEN id='missing-album' THEN 'missing' END FROM albums;`
	if _, err := db.ExecContext(ctx, seed); err != nil {
		t.Fatal(err)
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chart/0/tracks":
			fmt.Fprint(w, `{"data":[
				{"id":11,"title":"CAFE E SOL","artist":{"name":"Zelia"}},
				{"id":12,"title":"CAFE E SOL","artist":{"name":"Different artist"}},
				{"id":13,"title":"Cafe e Sol Live","artist":{"name":"Zelia"}},
				{"id":14,"title":"Absent Track","artist":{"name":"ZZ Absent"}}
			]}`)
		case "/chart/0/albums":
			fmt.Fprint(w, `{"data":[
				{"id":21,"title":"Solo Vol II","artist":{"name":"Zelia"}},
				{"id":22,"title":"Solo Vol II","artist":{"name":"Different artist"}},
				{"id":23,"title":"Absent Album","artist":{"name":"ZZ Absent"}}
			]}`)
		case "/chart/0/artists":
			fmt.Fprint(w, `{"data":[{"id":31,"name":"Zelia"},{"id":32,"name":"ZZ Absent"},{"id":33,"name":"Ze"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	opts.Library = library.NewStore(db.DB)
	opts.Catalog = catalog.NewClientWithCache(upstream.URL, upstream.Client(), nil)
	handler := New(opts)
	type discoveryResponse struct {
		catalog.Discovery
		LibraryMembership *library.Membership `json:"library_membership"`
	}
	discover := func() discoveryResponse {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog/discovery?limit=24", nil)
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
		}
		var payload discoveryResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.TopTracks) != 4 || len(payload.TopAlbums) != 3 || len(payload.TopArtists) != 3 {
			t.Fatalf("discovery results lost: %+v", payload)
		}
		return payload
	}

	got := discover().LibraryMembership
	if got == nil || !slices.Equal(got.Tracks, []int64{11}) || !slices.Equal(got.Albums, []int64{21}) ||
		!slices.Equal(got.Artists, []int64{31}) {
		t.Fatalf("library membership = %+v", got)
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE tracks RENAME TO inaccessible_tracks"); err != nil {
		t.Fatal(err)
	}
	if got = discover().LibraryMembership; got != nil {
		t.Fatalf("failed membership must be unknown, not absent: %+v", got)
	}
}
