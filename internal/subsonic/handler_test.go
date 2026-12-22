package subsonic

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/playback"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

type fakeInspector struct {
	metadata map[string]library.AudioMetadata
}

func (f fakeInspector) Inspect(_ context.Context, path string) (library.AudioMetadata, error) {
	meta, ok := f.metadata[path]
	if !ok {
		return library.AudioMetadata{}, errors.New("no fake metadata")
	}
	return meta, nil
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func newTestHandler(t *testing.T) (*Handler, string, string) {
	t.Helper()
	h, album, track, _ := newTestHandlerWithDB(t)
	return h, album, track
}

func newTestHandlerWithDB(t *testing.T) (*Handler, string, string, *database.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "subsonic.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	root := t.TempDir()
	one := filepath.Join(root, "one.mp3")
	two := filepath.Join(root, "two.flac")
	writeFile(t, one, "one-audio")
	writeFile(t, two, "two-audio")
	meta := map[string]library.AudioMetadata{
		one: {Title: "Alpha", Artist: "Artist One", AlbumArtist: "Artist One", Album: "First Album", Genre: "Rock", TrackNumber: 1, DurationMs: 2000, Codec: "mp3"},
		two: {Title: "Beta", Artist: "Artist One", AlbumArtist: "Artist One", Album: "First Album", Genre: "Jazz", TrackNumber: 2, DurationMs: 3000, Codec: "flac"},
	}
	store := library.NewStore(db.DB)
	if _, err := library.NewScanner(db.DB, fakeInspector{metadata: meta}).Scan(ctx, []string{root}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	settingsStore := settings.New(db.DB)
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	creds := NewCredentialStore(settingsStore, keyring)
	if err := creds.Set(ctx, "admin", "s3cret"); err != nil {
		t.Fatalf("set credentials: %v", err)
	}
	albums, err := store.Albums(ctx, "", 10, 0)
	if err != nil || len(albums) != 1 {
		t.Fatalf("albums = %+v, err = %v", albums, err)
	}
	detail, err := store.Album(ctx, albums[0].ID)
	if err != nil || len(detail.Tracks) != 2 {
		t.Fatalf("album detail = %+v, err = %v", detail, err)
	}
	return NewHandler(store, creds, "test-version", nil, nil), albums[0].ID, detail.Tracks[0].ID, db
}

type subResponse struct {
	Status        string `json:"status"`
	Version       string `json:"version"`
	Type          string `json:"type"`
	ServerVersion string `json:"serverVersion"`
	OpenSubsonic  bool   `json:"openSubsonic"`
	Error         *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	MusicFolders struct {
		MusicFolder []struct {
			ID int `json:"id"`
		} `json:"musicFolder"`
	} `json:"musicFolders"`
	Artists struct {
		Index []struct {
			Name   string `json:"name"`
			Artist []struct {
				ID         string `json:"id"`
				Name       string `json:"name"`
				AlbumCount int    `json:"albumCount"`
			} `json:"artist"`
		} `json:"index"`
	} `json:"artists"`
	Artist struct {
		ID    string `json:"id"`
		Album []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"album"`
	} `json:"artist"`
	AlbumList2 struct {
		Album []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"album"`
	} `json:"albumList2"`
	Album struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Song []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"song"`
	} `json:"album"`
	SearchResult3 struct {
		Artist []struct {
			Name string `json:"name"`
		} `json:"artist"`
		Album []struct {
			Name string `json:"name"`
		} `json:"album"`
		Song []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"song"`
	} `json:"searchResult3"`
	AlbumList struct {
		Album []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"album"`
	} `json:"albumList"`
	Song   songSummary `json:"song"`
	Genres struct {
		Genre []struct {
			Value      string `json:"value"`
			SongCount  int    `json:"songCount"`
			AlbumCount int    `json:"albumCount"`
		} `json:"genre"`
	} `json:"genres"`
	SongsByGenre struct {
		Song []songSummary `json:"song"`
	} `json:"songsByGenre"`
	RandomSongs struct {
		Song []songSummary `json:"song"`
	} `json:"randomSongs"`
	SearchResult struct {
		Song []songSummary `json:"song"`
	} `json:"searchResult"`
	SearchResult2 struct {
		Song []songSummary `json:"song"`
	} `json:"searchResult2"`
	Indexes struct {
		Index []struct {
			Name   string `json:"name"`
			Artist []struct {
				ID string `json:"id"`
			} `json:"artist"`
		} `json:"index"`
	} `json:"indexes"`
	Directory struct {
		ID    string `json:"id"`
		Child []struct {
			ID     string `json:"id"`
			Title  string `json:"title"`
			Parent string `json:"parent"`
			IsDir  bool   `json:"isDir"`
		} `json:"child"`
	} `json:"directory"`
	ScanStatus struct {
		Scanning bool  `json:"scanning"`
		Count    int64 `json:"count"`
	} `json:"scanStatus"`
	NowPlaying struct {
		Entry []songSummary `json:"entry"`
	} `json:"nowPlaying"`
	PlayQueue struct {
		Entry   []songSummary `json:"entry"`
		Current string        `json:"current"`
	} `json:"playQueue"`
}

type songSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type envelope struct {
	Response subResponse `json:"subsonic-response"`
}

func authQuery() url.Values {
	salt := "abc123"
	sum := md5.Sum([]byte("s3cret" + salt))
	return url.Values{
		"u": {"admin"},
		"t": {hex.EncodeToString(sum[:])},
		"s": {salt},
		"v": {"1.16.1"},
		"c": {"audiofonyx-test"},
		"f": {"json"},
	}
}

func doRequest(t *testing.T, handler http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, target, nil)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, request)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) subResponse {
	t.Helper()
	var doc envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return doc.Response
}

func TestPingAndAuthentication(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestHandler(t)

	rec := doRequest(t, handler, http.MethodGet, "/rest/ping.view?u=admin&t=wrong&s=x&f=json", nil)
	unauthorized := decode(t, rec)
	if unauthorized.Status != "failed" || unauthorized.Error == nil || unauthorized.Error.Code != 40 {
		t.Fatalf("unauthorized ping = %+v", unauthorized)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/ping.view?"+authQuery().Encode(), nil)
	pong := decode(t, rec)
	if pong.Status != "ok" || pong.Version != apiVersion || pong.Type != "Audiofonyx" ||
		pong.ServerVersion != "test-version" || !pong.OpenSubsonic {
		t.Fatalf("ping = %+v", pong)
	}

	// The legacy plaintext password parameter is still accepted.
	params := authQuery()
	params.Del("t")
	params.Del("s")
	params.Set("p", "s3cret")
	rec = doRequest(t, handler, http.MethodGet, "/rest/ping?"+params.Encode(), nil)
	if got := decode(t, rec); got.Status != "ok" {
		t.Fatalf("plaintext ping = %+v", got)
	}
}

func TestCatalogueMethods(t *testing.T) {
	t.Parallel()
	handler, albumID, _ := newTestHandler(t)
	query := authQuery().Encode()

	rec := doRequest(t, handler, http.MethodGet, "/rest/getMusicFolders.view?"+query, nil)
	if folders := decode(t, rec); len(folders.MusicFolders.MusicFolder) != 1 {
		t.Fatalf("music folders = %+v", folders.MusicFolders)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/getArtists.view?"+query, nil)
	artists := decode(t, rec)
	if len(artists.Artists.Index) != 1 || artists.Artists.Index[0].Name != "A" ||
		len(artists.Artists.Index[0].Artist) != 1 || artists.Artists.Index[0].Artist[0].Name != "Artist One" {
		t.Fatalf("artists = %+v", artists.Artists)
	}
	artistID := artists.Artists.Index[0].Artist[0].ID

	rec = doRequest(t, handler, http.MethodGet, "/rest/getArtist.view?id="+artistID+"&"+query, nil)
	artist := decode(t, rec)
	if len(artist.Artist.Album) != 1 || artist.Artist.Album[0].ID != albumID {
		t.Fatalf("artist = %+v", artist.Artist)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/getAlbumList2.view?type=alphabeticalByName&size=10&"+query, nil)
	list := decode(t, rec)
	if len(list.AlbumList2.Album) != 1 || list.AlbumList2.Album[0].Name != "First Album" {
		t.Fatalf("album list = %+v", list.AlbumList2)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/getAlbum.view?id="+albumID+"&"+query, nil)
	album := decode(t, rec)
	if album.Album.Name != "First Album" || len(album.Album.Song) != 2 ||
		album.Album.Song[0].Title != "Alpha" {
		t.Fatalf("album = %+v", album.Album)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/search3.view?query=alpha&songCount=5&albumCount=5&artistCount=5&"+query, nil)
	search := decode(t, rec)
	if len(search.SearchResult3.Song) != 1 || search.SearchResult3.Song[0].Title != "Alpha" {
		t.Fatalf("search = %+v", search.SearchResult3)
	}
	let := doRequest(t, handler, http.MethodGet, "/rest/getAlbumList2.view?type=random&size=10&"+query, nil)
	if got := decode(t, let); got.Status != "ok" || len(got.AlbumList2.Album) != 1 {
		t.Fatalf("random album list = %+v", got)
	}
}

func TestExpandedCatalogueMethods(t *testing.T) {
	t.Parallel()
	handler, albumID, trackID := newTestHandler(t)
	query := authQuery().Encode()

	rec := doRequest(t, handler, http.MethodGet, "/rest/getAlbumList.view?type=byGenre&genre=Rock&size=10&"+query, nil)
	legacy := decode(t, rec)
	if legacy.Status != "ok" || len(legacy.AlbumList.Album) != 1 || legacy.AlbumList.Album[0].Name != "First Album" {
		t.Fatalf("legacy album list = %+v", legacy.AlbumList)
	}

	params := authQuery()
	params.Set("id", trackID)
	rec = doRequest(t, handler, http.MethodGet, "/rest/getSong.view?"+params.Encode(), nil)
	if song := decode(t, rec); song.Status != "ok" || song.Song.ID != trackID || song.Song.Title != "Alpha" {
		t.Fatalf("getSong = %+v", song.Song)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/getGenres.view?"+query, nil)
	genres := decode(t, rec)
	if genres.Status != "ok" || len(genres.Genres.Genre) != 2 || genres.Genres.Genre[0].Value != "Jazz" ||
		genres.Genres.Genre[0].SongCount != 1 {
		t.Fatalf("getGenres = %+v", genres.Genres)
	}

	params = authQuery()
	params.Set("genre", "Rock")
	params.Set("count", "10")
	rec = doRequest(t, handler, http.MethodGet, "/rest/getSongsByGenre.view?"+params.Encode(), nil)
	byGenre := decode(t, rec)
	if len(byGenre.SongsByGenre.Song) != 1 || byGenre.SongsByGenre.Song[0].Title != "Alpha" {
		t.Fatalf("getSongsByGenre = %+v", byGenre.SongsByGenre)
	}
	params.Set("count", "0")
	rec = doRequest(t, handler, http.MethodGet, "/rest/getSongsByGenre.view?"+params.Encode(), nil)
	if got := decode(t, rec); len(got.SongsByGenre.Song) != 0 {
		t.Fatalf("getSongsByGenre count=0 = %+v", got.SongsByGenre)
	}

	params = authQuery()
	params.Set("genre", "Jazz")
	params.Set("size", "10")
	rec = doRequest(t, handler, http.MethodGet, "/rest/getRandomSongs.view?"+params.Encode(), nil)
	random := decode(t, rec)
	if len(random.RandomSongs.Song) != 1 || random.RandomSongs.Song[0].Title != "Beta" {
		t.Fatalf("getRandomSongs = %+v", random.RandomSongs)
	}

	params = authQuery()
	params.Set("query", "alpha")
	params.Set("songCount", "5")
	rec = doRequest(t, handler, http.MethodGet, "/rest/search.view?"+params.Encode(), nil)
	if search := decode(t, rec); len(search.SearchResult.Song) != 1 || search.SearchResult.Song[0].Title != "Alpha" {
		t.Fatalf("legacy search = %+v", search.SearchResult)
	}
	rec = doRequest(t, handler, http.MethodGet, "/rest/search2.view?"+params.Encode(), nil)
	if search := decode(t, rec); len(search.SearchResult2.Song) != 1 || search.SearchResult2.Song[0].Title != "Alpha" {
		t.Fatalf("legacy search2 = %+v", search.SearchResult2)
	}
	if albumID == "" {
		t.Fatal("fixture album ID is empty")
	}
}

func TestIndexesAndMusicDirectory(t *testing.T) {
	t.Parallel()
	handler, albumID, trackID := newTestHandler(t)
	query := authQuery().Encode()

	rec := doRequest(t, handler, http.MethodGet, "/rest/getIndexes.view?"+query, nil)
	if indexes := decode(t, rec); indexes.Status != "ok" || len(indexes.Indexes.Index) == 0 {
		t.Fatalf("getIndexes = %+v", indexes.Indexes)
	}

	rec = doRequest(t, handler, http.MethodGet, "/rest/getMusicDirectory.view?id=1&"+query, nil)
	root := decode(t, rec)
	if root.Status != "ok" || len(root.Directory.Child) != 1 || !root.Directory.Child[0].IsDir {
		t.Fatalf("getMusicDirectory root = %+v", root.Directory)
	}

	params := authQuery()
	params.Set("id", albumID)
	rec = doRequest(t, handler, http.MethodGet, "/rest/getMusicDirectory.view?"+params.Encode(), nil)
	albumDir := decode(t, rec)
	if albumDir.Status != "ok" || albumDir.Directory.ID != albumID || len(albumDir.Directory.Child) != 2 {
		t.Fatalf("getMusicDirectory album = %+v", albumDir.Directory)
	}

	artistID := root.Directory.Child[0].ID
	params = authQuery()
	params.Set("id", artistID)
	rec = doRequest(t, handler, http.MethodGet, "/rest/getMusicDirectory.view?"+params.Encode(), nil)
	artistDir := decode(t, rec)
	if artistDir.Status != "ok" || len(artistDir.Directory.Child) != 1 || !artistDir.Directory.Child[0].IsDir {
		t.Fatalf("getMusicDirectory artist = %+v", artistDir.Directory)
	}
	if trackID == "" {
		t.Fatal("fixture track id empty")
	}
}

func TestScanStatusEndpoints(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestHandler(t)
	rec := doRequest(t, handler, http.MethodGet, "/rest/getScanStatus.view?"+authQuery().Encode(), nil)
	if status := decode(t, rec); status.Status != "ok" || status.ScanStatus.Scanning || status.ScanStatus.Count != 0 {
		t.Fatalf("getScanStatus = %+v", status.ScanStatus)
	}
	rec = doRequest(t, handler, http.MethodPost, "/rest/startScan.view?"+authQuery().Encode(), nil)
	if started := decode(t, rec); started.Status != "failed" || started.Error == nil || started.Error.Code != 0 {
		t.Fatalf("startScan without manager = %+v", started.Error)
	}
}

// albumTrackIDs returns the other visible tracks of the test library.
func albumTrackIDs(t *testing.T, handler *Handler, except string) []string {
	t.Helper()
	tracks, err := handler.library.TracksFiltered(context.Background(), library.TrackFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, track := range tracks {
		if track.ID != except {
			ids = append(ids, track.ID)
		}
	}
	if len(ids) == 0 {
		t.Fatal("the test library needs a second track")
	}
	return ids
}

func TestPlaybackEndpoints(t *testing.T) {
	t.Parallel()
	handler, _, trackID := newTestHandler(t)
	store := playback.New()
	handler.playback = store
	store.SetNowPlaying(trackID)
	store.SetQueue([]string{trackID}, trackID)

	rec := doRequest(t, handler, http.MethodGet, "/rest/getNowPlaying.view?"+authQuery().Encode(), nil)
	if now := decode(t, rec); now.Status != "ok" || len(now.NowPlaying.Entry) != 1 || now.NowPlaying.Entry[0].ID != trackID {
		t.Fatalf("getNowPlaying = %+v", now.NowPlaying)
	}

	params := authQuery()
	params.Set("id", trackID)
	params.Set("current", trackID)
	rec = doRequest(t, handler, http.MethodGet, "/rest/savePlayQueue.view?"+params.Encode(), nil)
	if saved := decode(t, rec); saved.Status != "ok" {
		t.Fatalf("savePlayQueue = %+v", saved)
	}
	rec = doRequest(t, handler, http.MethodGet, "/rest/getPlayQueue.view?"+authQuery().Encode(), nil)
	if queue := decode(t, rec); queue.Status != "ok" || queue.PlayQueue.Current != trackID || len(queue.PlayQueue.Entry) != 1 {
		t.Fatalf("getPlayQueue = %+v", queue.PlayQueue)
	}
	// Order and repeated tracks survive; tracks that left the library do not.
	other := albumTrackIDs(t, handler, trackID)[0]
	store.SetQueue([]string{trackID, "gone", other, trackID}, trackID)
	rec = doRequest(t, handler, http.MethodGet, "/rest/getPlayQueue.view?"+authQuery().Encode(), nil)
	got := []string{}
	for _, entry := range decode(t, rec).PlayQueue.Entry {
		got = append(got, entry.ID)
	}
	if want := []string{trackID, other, trackID}; !slices.Equal(got, want) {
		t.Fatalf("queue entries = %v, want %v", got, want)
	}
}

func TestStreamRangeAndMissingCover(t *testing.T) {
	t.Parallel()
	handler, albumID, trackID := newTestHandler(t)

	params := authQuery()
	params.Set("id", trackID)
	rec := doRequest(t, handler, http.MethodGet, "/rest/stream.view?"+params.Encode(),
		map[string]string{"Range": "bytes=0-3"})
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("stream status = %d, want 206; body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "one-" {
		t.Fatalf("stream range body = %q, want %q", got, "one-")
	}
	if got := rec.Header().Get("Content-Type"); got != "audio/mpeg" {
		t.Fatalf("stream content type = %q", got)
	}

	params = authQuery()
	params.Set("id", albumID)
	rec = doRequest(t, handler, http.MethodGet, "/rest/getCoverArt.view?"+params.Encode(), nil)
	if got := decode(t, rec); got.Status != "failed" || got.Error == nil || got.Error.Code != 70 {
		t.Fatalf("missing cover response = %+v", got)
	}
}

func TestUnknownMethodAndBadParams(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestHandler(t)
	query := authQuery().Encode()

	rec := doRequest(t, handler, http.MethodGet, "/rest/doesNotExist.view?"+query, nil)
	if got := decode(t, rec); got.Status != "failed" || got.Error == nil || got.Error.Code != 0 {
		t.Fatalf("unknown method response = %+v", got)
	}
	rec = doRequest(t, handler, http.MethodGet, "/rest/getAlbum.view?"+query, nil)
	if got := decode(t, rec); got.Status != "failed" || got.Error == nil || got.Error.Code != 10 {
		t.Fatalf("missing id response = %+v", got)
	}
}

func TestScrobbleNowPlayingNeverAddsHistory(t *testing.T) {
	handler, _, trackID, db := newTestHandlerWithDB(t)
	for _, tc := range []struct {
		param  string
		want   int
		status string
	}{
		{"&submission=false", 0, "ok"},
		{"&submission=0", 0, "ok"},
		{"&submission=malformed", 0, "failed"},
		{"&submission=false&submission=true", 0, "failed"},
		{"&submission=true", 1, "ok"},
		{"", 2, "ok"},
	} {
		rec := doRequest(t, handler, http.MethodGet, "/rest/scrobble.view?id="+url.QueryEscape(trackID)+"&"+authQuery().Encode()+tc.param, nil)
		var payload struct {
			Response struct {
				Status string `json:"status"`
			} `json:"subsonic-response"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil || payload.Response.Status != tc.status {
			t.Fatalf("%q: %v %s", tc.param, err, rec.Body.String())
		}
		var n int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM listen_history").Scan(&n); err != nil || n != tc.want {
			t.Fatalf("%q: got %d listens, want %d, err=%v", tc.param, n, tc.want, err)
		}
	}
}
