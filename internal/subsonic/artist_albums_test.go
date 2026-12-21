package subsonic

import (
	"fmt"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestArtistAndLegacyDirectoryReturnFullDiscography(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "catalogue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const seed = `
		INSERT INTO artists (id, name, name_key, created_at) VALUES
			('artist-a', 'Fixture Artist', 'fixture artist', ''),
			('artist-b', 'Other Artist', 'other artist', ''),
			('missing-artist', 'Missing Artist', 'missing artist', '');
		WITH RECURSIVE n(i) AS (VALUES(503) UNION ALL SELECT i-1 FROM n WHERE i>1)
		INSERT INTO albums (id, title, title_key, artist_id, created_at)
		SELECT printf('album-%04d', i), printf('Album %04d', i), printf('album %04d', i),
			CASE WHEN i=503 THEN 'artist-b' WHEN i=502 THEN 'missing-artist' ELSE 'artist-a' END, ''
		FROM n;
		INSERT INTO tracks (id, file_path, file_size, file_mtime, title, artist_id, album_id, added_at, updated_at, missing_at)
		SELECT 'track-' || id, id || '.mp3', 1, 0, 'Fixture track', artist_id, id, '', '',
			CASE WHEN id='album-0502' THEN 'missing' END FROM albums;`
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
	fetch := func(method, id string) subResponse {
		t.Helper()
		q := authQuery()
		q.Set("id", id)
		return decode(t, doRequest(t, handler, http.MethodGet, "/rest/"+method+".view?"+q.Encode(), nil))
	}

	t.Run("artist", func(t *testing.T) {
		response := fetch("getArtist", "artist-a")
		if response.Status != "ok" || response.Artist.ID != "artist-a" || len(response.Artist.Album) != 501 {
			t.Fatalf("getArtist status=%s artist=%q albums=%d", response.Status, response.Artist.ID, len(response.Artist.Album))
		}
		for i, album := range response.Artist.Album {
			if want := fmt.Sprintf("album-%04d", i+1); album.ID != want {
				t.Fatalf("album[%d]=%s; want %s", i, album.ID, want)
			}
		}
	})
	t.Run("legacy directory", func(t *testing.T) {
		response := fetch("getMusicDirectory", "artist-a")
		if response.Status != "ok" || response.Directory.ID != "artist-a" || len(response.Directory.Child) != 501 {
			t.Fatalf("getMusicDirectory status=%s artist=%q children=%d", response.Status, response.Directory.ID, len(response.Directory.Child))
		}
		for i, album := range response.Directory.Child {
			if want := fmt.Sprintf("album-%04d", i+1); album.ID != want || album.Parent != "artist-a" || !album.IsDir {
				t.Fatalf("child[%d]=%+v; want folder %s under artist-a", i, album, want)
			}
		}
	})
	t.Run("root and album remain different tree levels", func(t *testing.T) {
		root := fetch("getMusicDirectory", "1")
		if root.Status != "ok" || root.Directory.ID != "1" || len(root.Directory.Child) != 2 ||
			root.Directory.Child[0].ID != "artist-a" || root.Directory.Child[0].Parent != "1" ||
			root.Directory.Child[1].ID != "artist-b" {
			t.Fatalf("root children = %+v", root.Directory)
		}
		album := fetch("getMusicDirectory", "album-0501")
		if album.Status != "ok" || album.Directory.ID != "album-0501" || len(album.Directory.Child) != 1 ||
			album.Directory.Child[0].ID != "track-album-0501" || album.Directory.Child[0].Parent != "album-0501" ||
			album.Directory.Child[0].IsDir {
			t.Fatalf("album children = %+v", album.Directory)
		}
	})
	t.Run("artists with only missing tracks are still not found", func(t *testing.T) {
		for _, method := range []string{"getArtist", "getMusicDirectory"} {
			response := fetch(method, "missing-artist")
			if response.Status != "failed" || response.Error == nil || response.Error.Code != 70 {
				t.Fatalf("%s = %+v", method, response)
			}
		}
	})
}
