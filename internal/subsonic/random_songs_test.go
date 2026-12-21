package subsonic

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestRandomSongsFiltersBeyondFirstThousand(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "catalogue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const seed = `
		INSERT INTO artists (id, name, name_key, created_at) VALUES ('ar', 'Artist', 'artist', '');
		INSERT INTO albums (id, title, title_key, artist_id, created_at) VALUES ('al', 'Album', 'album', 'ar', '');
		WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<1006)
		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, disc_number,
			track_number, year, genre, added_at, updated_at, missing_at)
		SELECT printf('track-%04d', i), printf('%04d.mp3', i), 1, 0, 'Fixture track', 'ar', 'al', 1, i,
			CASE WHEN i=1001 THEN '  +2031 '
			     WHEN i=1002 THEN '2031-01'
			     WHEN i=1003 THEN '99999999999999999999'
			     WHEN i=1004 OR i=1005 THEN '2031'
			     WHEN i=1006 THEN '' ELSE '2018' END,
			CASE WHEN i=1004 OR i=1006 THEN 'Jazz' ELSE 'Rock' END, '', '',
			CASE WHEN i=1005 THEN 'missing' END
		FROM n;`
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
	fetch := func(genre, from, to, size string) []songSummary {
		t.Helper()
		params := authQuery()
		params.Set("genre", genre)
		params.Set("fromYear", from)
		params.Set("toYear", to)
		params.Set("size", size)
		response := decode(t, doRequest(t, handler, http.MethodGet, "/rest/getRandomSongs.view?"+params.Encode(), nil))
		if response.Status != "ok" {
			t.Fatalf("getRandomSongs failed: %+v", response.Error)
		}
		return response.RandomSongs.Song
	}
	for _, bounds := range [][2]string{{"2031", "2031"}, {"2031", ""}} {
		songs := fetch(" rOcK ", bounds[0], bounds[1], "5")
		if len(songs) != 1 || songs[0].ID != "track-1001" {
			t.Errorf("bounds %v: got %+v; want sole valid Rock song beyond first 1000", bounds, songs)
		}
	}
	jazz := fetch(" Jazz ", "", "", "5")
	if len(jazz) != 2 || jazz[0].ID == jazz[1].ID {
		t.Errorf("without a year bound, undated songs remain eligible: %+v", jazz)
	}
	jazz = fetch("jazz", "", "2031", "5")
	if len(jazz) != 1 || jazz[0].ID != "track-1004" {
		t.Errorf("upper bound is inclusive and excludes unknown years: %+v", jazz)
	}
	if songs := fetch("rock", "", "", "0"); len(songs) != 0 {
		t.Errorf("size zero returned %d songs", len(songs))
	}
	songs := fetch("rock", "", "", "501")
	seen := make(map[string]bool)
	for _, song := range songs {
		if seen[song.ID] || song.ID == "track-1004" || song.ID == "track-1005" || song.ID == "track-1006" {
			t.Errorf("duplicate, wrong genre, or missing ID: %s", song.ID)
		}
		seen[song.ID] = true
	}
	if len(songs) != 500 {
		t.Errorf("size 501 returned %d songs; want existing max 500", len(songs))
	}
}
