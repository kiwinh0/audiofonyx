// Package subsonic provides the first, deliberately small OpenSubsonic
// compatibility surface. It is an adapter over the same library.Store as the
// first-party API; it does not touch SQLite directly.
package subsonic

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/playback"
	"github.com/kiwinho/audiofonyx/internal/transcode"
)

const apiVersion = "1.16.1"

// Handler serves /rest/<method>[.view]. It supports XML and JSON envelopes.
type Handler struct {
	library       *library.Store
	credentials   *CredentialStore
	serverVersion string
	scans         *library.ScanManager
	playback      *playback.Store
	mp3           *transcode.MP3
	podcasts      podcastReader
	lyrics        lyricsReader
	signInGate    SignInGate
	accountSignIn AccountSignIn
}

func NewHandler(store *library.Store, credentials *CredentialStore, serverVersion string, scans *library.ScanManager, playback *playback.Store) *Handler {
	return &Handler{library: store, credentials: credentials, serverVersion: serverVersion, scans: scans, playback: playback}
}

// SetMP3 configures optional conversion before serving requests.
func (h *Handler) SetMP3(mp3 *transcode.MP3) { h.mp3 = mp3 }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("f")
	w = wireWriter{ResponseWriter: w, format: format}
	if format != "" && format != "xml" && format != "json" {
		h.fail(w, 0, "Unsupported response format")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
		h.fail(w, 0, "Method not allowed")
		return
	}
	method := strings.TrimPrefix(r.URL.Path, "/rest/")
	method = strings.TrimSuffix(strings.ToLower(method), ".view")

	// Extension discovery is public; no user or library data is returned.
	if method == "getopensubsonicextensions" {
		extensions := []map[string]any{{"name": "songLyrics", "versions": []int{1}}}
		if caps := h.mp3.Capabilities().MP3; caps != nil && caps.TimeOffset {
			extensions = append(extensions, map[string]any{"name": "transcodeOffset", "versions": []int{1}})
		}
		h.ok(w, map[string]any{"openSubsonicExtensions": extensions})
		return
	}

	decided := func(error) {}
	if h.signInGate != nil {
		var allowed bool
		if decided, allowed = h.signInGate(r, r.URL.Query().Get("u")); !allowed {
			h.fail(w, 0, "Too many wrong passwords; try again later")
			return
		}
	}
	identity, err := h.authenticate(r)
	decided(err)
	if err != nil {
		if errors.Is(err, errBadCredentials) {
			h.fail(w, 40, "Wrong username or password")
		} else {
			h.fail(w, 0, "Authentication is unavailable")
		}
		return
	}

	r = r.WithContext(context.WithValue(r.Context(), identityKey{}, identity))
	switch method {
	case "ping":
		h.ok(w, nil)
	case "getmusicfolders":
		h.ok(w, map[string]any{"musicFolders": map[string]any{
			"musicFolder": []map[string]any{{"id": 1, "name": "Library"}},
		}})
	case "getartists":
		h.getArtists(w, r)
	case "getindexes":
		h.getIndexes(w, r)
	case "getartist":
		h.getArtist(w, r)
	case "getmusicdirectory":
		h.getMusicDirectory(w, r)
	case "getalbumlist2":
		h.getAlbumList2(w, r)
	case "getalbumlist":
		h.getAlbumList(w, r)
	case "getalbum":
		h.getAlbum(w, r)
	case "getsong":
		h.getSong(w, r)
	case "getgenres":
		h.getGenres(w, r)
	case "getsongsbygenre":
		h.getSongsByGenre(w, r)
	case "getrandomsongs":
		h.getRandomSongs(w, r)
	case "search":
		h.searchLegacy(w, r, "searchResult")
	case "search2":
		h.searchLegacy(w, r, "searchResult2")
	case "search3":
		h.search3(w, r)
	case "stream", "download":
		h.stream(w, r, method == "download")
	case "getpodcasts":
		h.getPodcasts(w, r)
	case "getnewestpodcasts":
		h.getNewestPodcasts(w, r)
	case "getlyricsbysongid":
		h.getLyricsBySongID(w, r)
	case "getcoverart":
		h.getCoverArt(w, r)
	case "getplaylists":
		h.getPlaylists(w, r)
	case "getplaylist":
		h.getPlaylist(w, r)
	case "createplaylist":
		h.createPlaylist(w, r)
	case "updateplaylist":
		h.updatePlaylist(w, r)
	case "deleteplaylist":
		h.deletePlaylist(w, r)
	case "star":
		h.setStarred(w, r, true)
	case "unstar":
		h.setStarred(w, r, false)
	case "getstarred":
		h.getStarred(w, r, "starred")
	case "getstarred2":
		h.getStarred(w, r, "starred2")
	case "scrobble":
		h.scrobble(w, r)
	case "getscanstatus":
		h.getScanStatus(w, r)
	case "startscan":
		if identity.userID != "" {
			h.fail(w, 50, "Not authorized to scan")
		} else {
			h.startScan(w, r)
		}
	case "getnowplaying":
		h.getNowPlaying(w, r)
	case "getplayqueue":
		h.getPlayQueue(w, r)
	case "saveplayqueue":
		h.savePlayQueue(w, r)
	default:
		h.fail(w, 0, "Method not found")
	}
}

var errBadCredentials = errors.New("bad subsonic credentials")

type identityKey struct{}

type subsonicIdentity struct{ username, userID, deviceID string }

func identityFor(r *http.Request) subsonicIdentity {
	value, _ := r.Context().Value(identityKey{}).(subsonicIdentity)
	return value
}

// SignInGate is asked before each check of a password. When it allows it, it must
// be told the result, which IsWrongPassword explains.
type SignInGate func(r *http.Request, username string) (decided func(error), allowed bool)

// SetSignInGate must be called before the handler serves requests.
func (h *Handler) SetSignInGate(gate SignInGate) { h.signInGate = gate }

// AccountSignIn checks the password of an account and returns its user ID and
// name. It reports ok=false for a wrong password and for an account that may not
// sign in with a password alone.
type AccountSignIn func(ctx context.Context, username, password string) (userID, name string, ok bool, err error)

// SetAccountSignIn lets clients that send the password itself use an account's
// own name and password. It must be called before the handler serves requests.
func (h *Handler) SetAccountSignIn(check AccountSignIn) { h.accountSignIn = check }

// IsWrongPassword tells a mistake of the client from a failure of the server.
func IsWrongPassword(err error) bool { return errors.Is(err, errBadCredentials) }

func (h *Handler) authenticate(r *http.Request) (subsonicIdentity, error) {
	query := r.URL.Query()
	username := strings.TrimSpace(query.Get("u"))
	if username == "" {
		return subsonicIdentity{}, errBadCredentials
	}
	creds, configured, err := h.credentials.lookup(r.Context(), username)
	if err != nil {
		return subsonicIdentity{}, err
	}
	known := configured && subtle.ConstantTimeCompare([]byte(username), []byte(creds.Username)) == 1

	// Subsonic token auth: t = md5(password + salt). MD5 is required by the
	// protocol, not chosen as a password hash for our own storage. It needs the
	// password itself, which is only kept for compatibility credentials.
	if token := query.Get("t"); token != "" {
		salt := query.Get("s")
		if !known || salt == "" {
			return subsonicIdentity{}, errBadCredentials
		}
		sum := md5.Sum([]byte(creds.Password + salt))
		expected := hex.EncodeToString(sum[:])
		if subtle.ConstantTimeCompare([]byte(strings.ToLower(token)), []byte(expected)) != 1 {
			return subsonicIdentity{}, errBadCredentials
		}
		return subsonicIdentity{username: creds.Username, userID: creds.UserID, deviceID: creds.DeviceID}, nil
	}

	if encoded := query.Get("p"); encoded != "" {
		password := encoded
		if raw, ok := strings.CutPrefix(encoded, "enc:"); ok {
			decoded, err := hex.DecodeString(raw)
			if err != nil {
				return subsonicIdentity{}, errBadCredentials
			}
			password = string(decoded)
		}
		if known && subtle.ConstantTimeCompare([]byte(password), []byte(creds.Password)) == 1 {
			return subsonicIdentity{username: creds.Username, userID: creds.UserID, deviceID: creds.DeviceID}, nil
		}
		if h.accountSignIn != nil {
			userID, name, ok, err := h.accountSignIn(r.Context(), username, password)
			if err != nil {
				return subsonicIdentity{}, err
			}
			if ok {
				return subsonicIdentity{username: name, userID: userID, deviceID: "account"}, nil
			}
		}
	}
	return subsonicIdentity{}, errBadCredentials
}

func (h *Handler) ok(w http.ResponseWriter, extra map[string]any) {
	body := map[string]any{
		"status":        "ok",
		"version":       apiVersion,
		"type":          "Audiofonyx",
		"serverVersion": h.serverVersion,
		"openSubsonic":  true,
	}
	for key, value := range extra {
		body[key] = value
	}
	h.writeEnvelope(w, body)
}

func (h *Handler) fail(w http.ResponseWriter, code int, message string) {
	h.writeEnvelope(w, map[string]any{
		"status":        "failed",
		"version":       apiVersion,
		"type":          "Audiofonyx",
		"serverVersion": h.serverVersion,
		"openSubsonic":  true,
		"error":         map[string]any{"code": code, "message": message},
	})
}

func (h *Handler) getArtists(w http.ResponseWriter, r *http.Request) {
	artists, err := h.library.Artists(r.Context())
	if err != nil {
		h.fail(w, 0, "Could not list artists")
		return
	}
	h.ok(w, map[string]any{"artists": map[string]any{
		"ignoredArticles": ignoredArticles,
		"index":           artistIndexes(artists),
	}})
}

func (h *Handler) getIndexes(w http.ResponseWriter, r *http.Request) {
	artists, err := h.library.Artists(r.Context())
	if err != nil {
		h.fail(w, 0, "Could not list artists")
		return
	}
	h.ok(w, map[string]any{"indexes": map[string]any{
		"ignoredArticles": ignoredArticles,
		"index":           artistIndexes(artists),
	}})
}

const ignoredArticles = "The El La Los Las Le Les"

func artistIndexes(artists []library.Artist) []map[string]any {
	groups := make(map[string][]map[string]any)
	letters := make([]string, 0)
	for _, artist := range artists {
		letter := firstLetter(artist.Name)
		if _, exists := groups[letter]; !exists {
			letters = append(letters, letter)
		}
		groups[letter] = append(groups[letter], map[string]any{
			"id": artist.ID, "name": artist.Name, "albumCount": artist.AlbumCount,
		})
	}
	sort.Strings(letters)
	indexes := make([]map[string]any, 0, len(letters))
	for _, letter := range letters {
		indexes = append(indexes, map[string]any{"name": letter, "artist": groups[letter]})
	}
	return indexes
}

func (h *Handler) getMusicDirectory(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	if id == "1" {
		artists, err := h.library.Artists(r.Context())
		if err != nil {
			h.fail(w, 0, "Could not list artists")
			return
		}
		children := make([]map[string]any, 0, len(artists))
		for _, artist := range artists {
			children = append(children, map[string]any{
				"id": artist.ID, "parent": "1", "isDir": true, "title": artist.Name, "artist": artist.Name,
			})
		}
		h.ok(w, map[string]any{"directory": map[string]any{
			"id": "1", "name": "Library", "child": children,
		}})
		return
	}
	if album, err := h.library.Album(r.Context(), id); err == nil {
		songs := make([]map[string]any, 0, len(album.Tracks))
		for _, track := range album.Tracks {
			songs = append(songs, child(track))
		}
		directory := albumID3(album.Album)
		directory["isDir"] = true
		directory["parent"] = album.ArtistID
		directory["child"] = songs
		h.ok(w, map[string]any{"directory": directory})
		return
	} else if !errors.Is(err, library.ErrNotFound) {
		h.fail(w, 0, "Could not read the album")
		return
	}
	artist, err := h.library.ArtistSummary(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Directory not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the artist")
		return
	}
	albums, err := h.library.ArtistAlbums(r.Context(), id)
	if err != nil {
		h.fail(w, 0, "Could not list artist albums")
		return
	}
	children := make([]map[string]any, 0, len(albums))
	for _, album := range albums {
		entry := albumID3(album)
		entry["isDir"] = true
		entry["parent"] = artist.ID
		children = append(children, entry)
	}
	h.ok(w, map[string]any{"directory": map[string]any{
		"id": artist.ID, "name": artist.Name, "child": children,
	}})
}

func (h *Handler) getArtist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	artist, err := h.library.ArtistSummary(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Artist not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the artist")
		return
	}
	albums, err := h.library.ArtistAlbums(r.Context(), id)
	if err != nil {
		h.fail(w, 0, "Could not list artist albums")
		return
	}
	albumItems := make([]map[string]any, 0, len(albums))
	for _, album := range albums {
		albumItems = append(albumItems, albumID3(album))
	}
	h.ok(w, map[string]any{"artist": map[string]any{
		"id": artist.ID, "name": artist.Name, "albumCount": artist.AlbumCount, "album": albumItems,
	}})
}

func (h *Handler) getAlbumList2(w http.ResponseWriter, r *http.Request) {
	h.albumList(w, r, "albumList2")
}

func (h *Handler) getAlbumList(w http.ResponseWriter, r *http.Request) {
	h.albumList(w, r, "albumList")
}

func (h *Handler) albumList(w http.ResponseWriter, r *http.Request, key string) {
	query := r.URL.Query()
	kind := strings.ToLower(strings.TrimSpace(query.Get("type")))
	size := clamp(queryInt(query.Get("size"), 10), 1, 500)
	offset := max(queryInt(query.Get("offset"), 0), 0)
	filter := library.AlbumPageFilter{Order: kind, Owner: ownerFor(r)}
	switch kind {
	case "":
		h.fail(w, 10, "Required parameter is missing: type")
		return
	case "highest":
		// Audiofonyx has no user-rating model; do not pretend alphabetical
		// results have ratings.
		h.ok(w, map[string]any{key: map[string]any{"album": []map[string]any{}}})
		return
	case "byyear":
		filter.FromYear = parseYear(query.Get("fromYear"))
		filter.ToYear = parseYear(query.Get("toYear"))
		if filter.FromYear == 0 || filter.ToYear == 0 {
			h.fail(w, 10, "Valid fromYear and toYear are required")
			return
		}
	case "bygenre":
		filter.Genre = strings.TrimSpace(query.Get("genre"))
		if filter.Genre == "" {
			h.fail(w, 10, "Required parameter is missing: genre")
			return
		}
	case "alphabeticalbyartist", "alphabeticalbyname", "random", "newest", "recent", "frequent", "starred":
	default:
		h.fail(w, 0, "Unsupported album list type")
		return
	}

	albums, err := h.library.AlbumPageFiltered(r.Context(), filter, size, offset)
	if err != nil {
		h.fail(w, 0, "Could not list albums")
		return
	}
	items := make([]map[string]any, 0, len(albums))
	for _, album := range albums {
		items = append(items, albumID3(album))
	}
	h.ok(w, map[string]any{key: map[string]any{"album": items}})
}

func (h *Handler) getAlbum(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	album, err := h.library.Album(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Album not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the album")
		return
	}
	songs := make([]map[string]any, 0, len(album.Tracks))
	var totalMs int64
	for _, track := range album.Tracks {
		songs = append(songs, child(track))
		totalMs += track.DurationMs
	}
	body := albumID3(album.Album)
	body["song"] = songs
	body["duration"] = int(totalMs / 1000)
	h.ok(w, map[string]any{"album": body})
}

func (h *Handler) getSong(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	track, err := h.library.Track(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Song not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the song")
		return
	}
	h.ok(w, map[string]any{"song": child(track)})
}

func (h *Handler) getScanStatus(w http.ResponseWriter, r *http.Request) {
	scanning := false
	var count int64
	if h.scans != nil {
		status := h.scans.Status()
		scanning = status.State == library.ScanStateRunning
		count = int64(status.Found)
	}
	h.ok(w, map[string]any{"scanStatus": map[string]any{"scanning": scanning, "count": count}})
}

func (h *Handler) startScan(w http.ResponseWriter, r *http.Request) {
	if h.scans == nil {
		h.fail(w, 0, "Scanning is unavailable")
		return
	}
	if _, err := h.scans.Start(); err != nil && !errors.Is(err, library.ErrScanInProgress) {
		h.fail(w, 0, "Could not start a scan")
		return
	}
	status := h.scans.Status()
	h.ok(w, map[string]any{"scanStatus": map[string]any{
		"scanning": status.State == library.ScanStateRunning,
		"count":    int64(status.Found),
	}})
}

func (h *Handler) getNowPlaying(w http.ResponseWriter, r *http.Request) {
	entries := []map[string]any{}
	var now string
	id := identityFor(r)
	if id.userID != "" {
		state, err := playback.ReadState(r.Context(), h.credentials.db, id.userID, "subsonic-"+id.deviceID)
		if err != nil {
			h.fail(w, 0, "Could not read playback")
			return
		}
		now = state.NowPlayingID
	} else if h.playback != nil {
		now, _, _ = h.playback.Snapshot()
	}
	if now != "" {
		if track, err := h.library.Track(r.Context(), now); err == nil {
			entries = append(entries, child(track))
		}
	}
	h.ok(w, map[string]any{"nowPlaying": map[string]any{"entry": entries}})
}

func (h *Handler) getPlayQueue(w http.ResponseWriter, r *http.Request) {
	entries := []map[string]any{}
	var current string
	var ids []string
	var position int64
	id := identityFor(r)
	if id.userID != "" {
		state, err := playback.ReadState(r.Context(), h.credentials.db, id.userID, "subsonic-"+id.deviceID)
		if err != nil {
			h.fail(w, 0, "Could not read queue")
			return
		}
		current, ids, position = state.CurrentID, state.TrackIDs, state.PositionMS
	} else if h.playback != nil {
		_, ids, current = h.playback.Snapshot()
	}
	tracks, err := h.library.TracksByID(r.Context(), ids)
	if err != nil {
		h.fail(w, 0, "Could not read queue")
		return
	}
	for _, trackID := range ids {
		if track, ok := tracks[trackID]; ok {
			entries = append(entries, child(track))
		}
	}
	queue := map[string]any{"entry": entries, "current": current}
	if id.userID != "" {
		queue["position"] = position
	}
	h.ok(w, map[string]any{"playQueue": queue})
}

func (h *Handler) savePlayQueue(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	ids := query["id"]
	if len(ids) <= 1 {
		ids = splitCSV(query.Get("id"))
	}
	current := query.Get("current")
	id := identityFor(r)
	if id.userID != "" {
		input := playback.QueueUpdate{DeviceID: "subsonic-" + id.deviceID, TrackIDs: ids, CurrentID: current}
		if raw := query.Get("position"); raw != "" {
			pos, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				h.fail(w, 10, "Invalid position")
				return
			}
			input.PositionMS = &pos
		}
		if _, err := playback.UpdateQueue(r.Context(), h.credentials.db, id.userID, input); err != nil {
			h.fail(w, 0, "Could not save queue")
			return
		}
	} else if h.playback != nil {
		// Retain the single configured legacy slot, not a native user's queue.
		h.playback.SetQueue(ids, current)
	}
	h.ok(w, nil)
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func (h *Handler) getGenres(w http.ResponseWriter, r *http.Request) {
	stats, err := h.library.GenreStats(r.Context())
	if err != nil {
		h.fail(w, 0, "Could not list genres")
		return
	}
	genres := make([]map[string]any, 0, len(stats))
	for _, stat := range stats {
		genres = append(genres, map[string]any{
			"value": stat.Name, "songCount": stat.SongCount, "albumCount": stat.AlbumCount,
		})
	}
	h.ok(w, map[string]any{"genres": map[string]any{"genre": genres}})
}

func (h *Handler) getSongsByGenre(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	genre := strings.TrimSpace(query.Get("genre"))
	if genre == "" {
		h.fail(w, 10, "Required parameter is missing: genre")
		return
	}
	count := clamp(queryInt(query.Get("count"), 50), 0, 500)
	offset := max(queryInt(query.Get("offset"), 0), 0)
	if count == 0 {
		h.ok(w, map[string]any{"songsByGenre": map[string]any{"song": []map[string]any{}}})
		return
	}
	tracks, err := h.library.TracksFiltered(r.Context(), library.TrackFilter{
		Genre: genre, Limit: count, Offset: offset,
	})
	if err != nil {
		h.fail(w, 0, "Could not list songs by genre")
		return
	}
	songs := make([]map[string]any, 0, len(tracks))
	for _, track := range tracks {
		songs = append(songs, child(track))
	}
	h.ok(w, map[string]any{"songsByGenre": map[string]any{"song": songs}})
}

func (h *Handler) getRandomSongs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	size := clamp(queryInt(query.Get("size"), 10), 0, 500)
	genre := strings.TrimSpace(query.Get("genre"))
	fromYear := queryInt(query.Get("fromYear"), 0)
	toYear := queryInt(query.Get("toYear"), 0)
	tracks, err := h.library.RandomTracks(r.Context(), genre, fromYear, toYear, size)
	if err != nil {
		h.fail(w, 0, "Could not list random songs")
		return
	}
	songs := make([]map[string]any, 0, len(tracks))
	for _, track := range tracks {
		songs = append(songs, child(track))
	}
	h.ok(w, map[string]any{"randomSongs": map[string]any{"song": songs}})
}

func (h *Handler) search3(w http.ResponseWriter, r *http.Request) {
	h.search(w, r, "searchResult3")
}

func (h *Handler) searchLegacy(w http.ResponseWriter, r *http.Request, key string) {
	h.search(w, r, key)
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request, key string) {
	query := r.URL.Query()
	if !query.Has("query") {
		h.fail(w, 10, "Required parameter is missing: query")
		return
	}
	text := strings.TrimSpace(query.Get("query"))
	if text == `""` {
		text = ""
	}
	window := func(kind string) library.SearchPage {
		return library.SearchPage{
			Limit:  clamp(queryInt(query.Get(kind+"Count"), 20), 0, 500),
			Offset: max(queryInt(query.Get(kind+"Offset"), 0), 0),
		}
	}
	results, err := h.library.SearchMediaPages(r.Context(), text, window("artist"), window("album"), window("song"))
	if err != nil {
		h.fail(w, 0, "Search failed")
		return
	}

	artists := make([]map[string]any, 0, len(results.Artists))
	for _, artist := range results.Artists {
		artists = append(artists, map[string]any{
			"id": artist.ID, "name": artist.Name, "albumCount": artist.AlbumCount,
		})
	}
	albums := make([]map[string]any, 0, len(results.Albums))
	for _, album := range results.Albums {
		albums = append(albums, albumID3(album))
	}
	songs := make([]map[string]any, 0, len(results.Tracks))
	for _, track := range results.Tracks {
		songs = append(songs, child(track))
	}
	h.ok(w, map[string]any{key: map[string]any{
		"artist": artists, "album": albums, "song": songs,
	}})
}

func (h *Handler) stream(w http.ResponseWriter, r *http.Request, download bool) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	path, title, durationMS, err := h.library.TrackStreamFile(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Song not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the song")
		return
	}
	query := r.URL.Query()
	bitrate := 0
	var startMS int64
	if !download {
		format := strings.ToLower(strings.TrimSpace(query.Get("format")))
		startMS, err = transcode.StartOffset(query["timeOffset"], 1000)
		if err != nil || startMS > 0 && (format == "raw" || durationMS <= 0 || startMS >= durationMS) {
			h.fail(w, 10, "Invalid timeOffset for this stream")
			return
		}
		bitrate, err = transcode.Request(format, query.Get("maxBitRate"))
		if err != nil {
			h.fail(w, 10, "Unsupported streaming format or bitrate; use mp3 or raw")
			return
		}
		if startMS > 0 && bitrate == 0 {
			// A client choosing the server's format still needs a converted
			// representation to restart at a media position.
			bitrate = transcode.DefaultBitrate
		}
		if startMS == 0 && bitrate > 0 {
			track, trackErr := h.library.Track(r.Context(), id)
			isMP3 := strings.EqualFold(filepath.Ext(path), ".mp3") && track.Codec == "mp3"
			limit := query.Get("maxBitRate")
			unlimited := limit == "" || limit == "0"
			// A file already in the requested format and within the requested
			// limit, if there is one, does not need re-encoding.
			if trackErr == nil && (isMP3 && unlimited ||
				track.Bitrate > 0 && track.Bitrate <= bitrate*1000 && (format == "" || isMP3)) {
				bitrate = 0
			}
		}
	}
	file, err := os.Open(path)
	if err != nil {
		h.fail(w, 70, "Song file is not available")
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		h.fail(w, 0, "Could not read the song")
		return
	}
	if bitrate > 0 {
		switch err := h.mp3.ServeFrom(w, r, file, bitrate, startMS); err {
		case nil:
		case transcode.ErrBusy:
			w.Header().Set("Retry-After", "5")
			h.fail(w, 0, "All transcoding slots are busy")
		case transcode.ErrUnavailable:
			h.fail(w, 0, "MP3 transcoding is unavailable; use raw streaming")
		default:
			h.fail(w, 0, "The audio file could not be transcoded")
		}
		return
	}
	w.Header().Set("Content-Type", audioContentType(path))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	dispositionType, filename := "inline", title
	if download {
		dispositionType = "attachment"
		filename = title + filepath.Ext(path)
	}
	if disposition := mime.FormatMediaType(dispositionType, map[string]string{"filename": filename}); disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), file)
}

func (h *Handler) getCoverArt(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	data, contentType, err := h.library.AlbumCover(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		data, contentType, err = h.library.TrackCover(r.Context(), id)
	}
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Cover art not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read cover art")
		return
	}
	if size, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil {
		data, contentType = h.library.ResizeCover(data, contentType, size)
	}
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeContent(w, r, "cover", time.Time{}, bytes.NewReader(data))
}

func albumID3(album library.Album) map[string]any {
	body := map[string]any{
		"id":            album.ID,
		"name":          album.Title,
		"artist":        album.Artist,
		"artistId":      album.ArtistID,
		"songCount":     album.TrackCount,
		"duration":      int(album.DurationMs / 1000),
		"coverArt":      album.ID,
		"isCompilation": album.Compilation,
	}
	if album.CreatedAt != "" {
		body["created"] = album.CreatedAt
	}
	if album.Genre != "" {
		body["genre"] = album.Genre
	}
	if !album.HasCover {
		delete(body, "coverArt")
	}
	if year := parseYear(album.Year); year > 0 {
		body["year"] = year
	}
	return body
}

func child(track library.Track) map[string]any {
	body := map[string]any{
		"id":          track.ID,
		"parent":      track.AlbumID,
		"isDir":       false,
		"title":       track.Title,
		"album":       track.Album,
		"artist":      track.Artist,
		"artistId":    track.ArtistID,
		"albumId":     track.AlbumID,
		"track":       track.TrackNumber,
		"discNumber":  track.DiscNumber,
		"duration":    int((track.DurationMs + 500) / 1000),
		"bitRate":     track.Bitrate / 1000,
		"sampleRate":  track.SampleRate,
		"channels":    track.Channels,
		"suffix":      strings.TrimPrefix(strings.ToLower(filepath.Ext(track.FilePath)), "."),
		"contentType": audioContentType(track.FilePath),
		"mediaType":   "song",
		"type":        "music",
		"isVideo":     false,
	}
	if track.MediaKind == "podcast" {
		body["type"] = "podcast"
		delete(body, "mediaType")
	}
	if track.AddedAt != "" {
		body["created"] = track.AddedAt
	}
	if track.Genre != "" {
		body["genre"] = track.Genre
	}
	if track.HasCover {
		body["coverArt"] = track.ID
	}
	if year := parseYear(track.Year); year > 0 {
		body["year"] = year
	}
	return body
}

func firstLetter(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "#"
	}
	r, _ := utf8.DecodeRuneInString(trimmed)
	r = unicode.ToUpper(r)
	if unicode.IsLetter(r) {
		return string(r)
	}
	return "#"
}

func parseYear(value string) int {
	year, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || year <= 0 {
		return 0
	}
	return year
}

func queryInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func audioContentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		return "audio/mpeg"
	case ".flac":
		return "audio/flac"
	case ".m4a", ".mp4":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".ogg", ".oga", ".opus":
		return "audio/ogg"
	case ".wav":
		return "audio/wav"
	default:
		return "application/octet-stream"
	}
}
