package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func personalFixtureSession(t *testing.T, store *auth.Store, name, role string) string {
	t.Helper()
	ctx := t.Context()
	user, err := store.CreateUser(ctx, name, "synthetic-strong-password", role)
	if err != nil {
		t.Fatal(err)
	}
	cookie, err := store.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return cookie
}

func personalFixtureCall(t *testing.T, handler http.Handler, cookie, method, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s %s: %d != %d: %s", method, path, w.Code, want, w.Body)
	}
	return w
}

func decodePersonalFixture[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(w.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestPersonalPlaylistMutationsRequireOwnershipNotAdmin(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `
		INSERT INTO artists (id,name,name_key,created_at) VALUES ('ar','Artist','artist','2025-01-01');
		INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('al','Album','album','ar','2025-01-01');
		INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at)
		VALUES ('one','/fixture/one',1,1,'One','ar','al','2025-01-01','2025-01-01'),
		       ('two','/fixture/two',1,1,'Two','ar','al','2025-01-01','2025-01-01');
	`)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	member := personalFixtureSession(t, opts.Auth, "playlist-owner", auth.RoleListener)
	admin := personalFixtureSession(t, opts.Auth, "playlist-other", auth.RoleAdmin)
	const base = "/api/v1/playlists"
	call := func(cookie, method, path, body string, want int) *httptest.ResponseRecorder {
		return personalFixtureCall(t, handler, cookie, method, base+path, body, want)
	}
	pl := decodePersonalFixture[library.PlaylistDetail](t, call(member, "POST", "", `{"name":"Private fixture","track_ids":["one","two"]}`, 201))
	id := "/" + pl.ID
	entry := fmt.Sprintf("%s/entries/%d", id, pl.Entries[0].EntryID)
	call(admin, "PUT", id+"/tracks", `{"track_ids":["two","one"]}`, 404)
	call(admin, "DELETE", entry, "", 404)
	call(admin, "DELETE", id, "", 404)
	ordered := decodePersonalFixture[library.PlaylistDetail](t, call(member, "PUT", id+"/tracks", `{"track_ids":["two","one"]}`, 200))
	if len(ordered.Entries) != 2 || ordered.Entries[0].Track.ID != "two" || ordered.Entries[1].Track.ID != "one" {
		t.Fatalf("unexpected order: %+v", ordered.Entries)
	}
	entry = fmt.Sprintf("%s/entries/%d", id, ordered.Entries[0].EntryID)
	call(member, "DELETE", entry, "", 200)
	left := decodePersonalFixture[library.PlaylistDetail](t, call(member, "GET", id, "", 200))
	if len(left.Entries) != 1 || left.Entries[0].Track.ID != "one" {
		t.Fatalf("unexpected remaining entries: %+v", left.Entries)
	}
	call(member, "DELETE", id, "", 200)
	call(member, "GET", id, "", 404)
	for _, id := range []string{"one", "two"} {
		if _, err := opts.Library.Track(ctx, id); err != nil {
			t.Fatalf("playlist removal touched library: %v", err)
		}
	}
}
