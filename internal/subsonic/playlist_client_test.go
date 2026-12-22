package subsonic

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestAmperfyCombinedPlaylistEditIsAtomic(t *testing.T) {
	h, album, _, db := newTestHandlerWithDB(t)
	users := auth.NewStore(db.DB)
	create := func(name string) (auth.User, url.Values) {
		t.Helper()
		user, err := users.CreateUser(t.Context(), name, "synthetic-strong-password", auth.RoleListener)
		if err != nil {
			t.Fatal(err)
		}
		device, password, err := h.credentials.WithAccountDB(db.DB).CreateDevice(t.Context(), user.ID, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		salt := "synthetic-client-salt"
		sum := md5.Sum([]byte(password + salt))
		return user, url.Values{
			"u": {device.Username}, "t": {hex.EncodeToString(sum[:])}, "s": {salt},
			"v": {"1.16.1"}, "c": {"Amperfy"}, "f": {"json"},
		}
	}
	owner, credentials := create("playlist-owner")
	_, foreign := create("playlist-foreign")
	tracks, err := h.library.Album(t.Context(), album)
	if err != nil || len(tracks.Tracks) != 2 {
		t.Fatalf("read fixture album: %+v %v", tracks, err)
	}
	first, second := tracks.Tracks[0].ID, tracks.Tracks[1].ID
	ownerScope := library.NativeFavoriteOwner(owner.ID)
	original, err := h.library.CreatePlaylist(t.Context(), ownerScope, "Original", "Description", []string{first, second, first})
	if err != nil {
		t.Fatal(err)
	}
	current := func() library.PlaylistDetail {
		t.Helper()
		p, err := h.library.Playlist(t.Context(), ownerScope, original.ID)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	server := httptest.NewServer(h)
	defer server.Close()
	call := func(query, edits url.Values, want int) {
		t.Helper()
		q := url.Values{"playlistId": {original.ID}}
		for k, v := range query {
			q[k] = v
		}
		for k, v := range edits {
			q[k] = v
		}
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/rest/updatePlaylist.view?"+q.Encode(), nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var value envelope
		if err := json.NewDecoder(res.Body).Decode(&value); err != nil {
			t.Fatalf("decode update response: %v", err)
		}
		result := value.Response
		if want == 0 && result.Status != "ok" || want != 0 && (result.Status != "failed" || result.Error == nil || result.Error.Code != want) {
			t.Fatalf("wanted protocol result %d, got %s (%+v)", want, result.Status, result.Error)
		}
	}
	call(foreign, url.Values{"name": {"Other user's edit"}}, 70)
	call(credentials, url.Values{"name": {"Bad removal"}, "songIndexToRemove": {"0", "999"}, "songIdToAdd": {first}}, 10)
	call(credentials, url.Values{"name": {"Bad addition"}, "songIndexToRemove": {"0"}, "songIdToAdd": {second, "missing"}}, 70)
	if got := current(); !reflect.DeepEqual(got, original) {
		t.Fatalf("failed combined edits changed playlist: %+v", got)
	}
	call(credentials, url.Values{"name": {"Renamed"}, "comment": {"Updated description"}, "songIndexToRemove": {"1", "0", "0"},
		"songIdToAdd": {second, first}}, 0)
	got := current()
	if got.Name != "Renamed" || got.Description != "Updated description" || len(got.Entries) != 3 ||
		got.Entries[0].EntryID != original.Entries[2].EntryID || got.Entries[0].Track.ID != first ||
		got.Entries[1].Track.ID != second || got.Entries[2].Track.ID != first {
		t.Fatalf("unexpected combined edit: %+v", got)
	}
}
