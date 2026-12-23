package subsonic

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func TestSearchReturnsPagesOfFiveHundred(t *testing.T) {
	t.Parallel()
	handler, _, _, db := newTestHandlerWithDB(t)
	if _, err := db.ExecContext(t.Context(), `
		WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<600)
		INSERT INTO artists (id, name, name_key, created_at)
		SELECT 'ar-' || i, 'Sync ' || i, 'sync ' || i, '' FROM n;
		INSERT INTO albums (id, title, title_key, artist_id, created_at)
		SELECT 'al-' || id, name, name_key, id, '' FROM artists WHERE id LIKE 'ar-%';
		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at)
		SELECT 'tr-' || id, id || '.mp3', 1, 0, title, artist_id, id, '', '' FROM albums WHERE id LIKE 'al-%';
		INSERT INTO tracks_fts (track_id, title, artist, album) SELECT id, title, '', '' FROM tracks WHERE id LIKE 'tr-al-%'`); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"", "sync"} {
		params := authQuery()
		params.Set("query", query)
		for _, kind := range []string{"artist", "album", "song"} {
			params.Set(kind+"Count", "500")
		}
		rec := doRequest(t, handler, http.MethodGet, "/rest/search3.view?"+params.Encode(), nil)
		var payload struct {
			Response struct {
				Result map[string][]struct{ ID string } `json:"searchResult3"`
			} `json:"subsonic-response"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"artist", "album", "song"} {
			if got := len(payload.Response.Result[kind]); got != 500 {
				t.Errorf("query %q: %d results of kind %s; want 500", query, got, kind)
			}
		}
	}
}

func TestScrobbleKeepsTheTimeOfEachSong(t *testing.T) {
	t.Parallel()
	handler, _, trackID, db := newTestHandlerWithDB(t)
	params := authQuery()
	params["id"] = []string{trackID, trackID}
	params["time"] = []string{"1700000000000", "1700000300000"}
	if got := decode(t, doRequest(t, handler, http.MethodGet, "/rest/scrobble.view?"+params.Encode(), nil)); got.Status != "ok" {
		t.Fatalf("scrobble = %+v", got)
	}
	rows, err := db.QueryContext(t.Context(), `SELECT played_at FROM listen_history ORDER BY played_at`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var times []string
	for rows.Next() {
		var at string
		if err := rows.Scan(&at); err != nil {
			t.Fatal(err)
		}
		times = append(times, at)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"2023-11-14T22:13:20Z", "2023-11-14T22:18:20Z"}; !slices.Equal(times, want) {
		t.Fatalf("played at %v; want %v", times, want)
	}
}

func TestStreamSendsAnMP3AsItIs(t *testing.T) {
	t.Parallel()
	handler, _, trackID, db := newTestHandlerWithDB(t)
	if _, err := db.ExecContext(t.Context(), `UPDATE tracks SET bitrate = 320000`); err != nil {
		t.Fatal(err)
	}
	// The test handler has no encoder, so any conversion fails.
	for limit, original := range map[string]bool{"": true, "0": true, "320": true, "128": false} {
		params := authQuery()
		params.Set("id", trackID)
		params.Set("format", "mp3")
		if limit != "" {
			params.Set("maxBitRate", limit)
		}
		rec := doRequest(t, handler, http.MethodGet, "/rest/stream.view?"+params.Encode(), nil)
		if got := rec.Body.String() == "one-audio"; got != original {
			t.Errorf("maxBitRate %q: original = %v, want %v", limit, got, original)
		}
	}
}
