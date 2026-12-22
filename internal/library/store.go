package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Store answers catalogue queries from SQLite.
type Store struct {
	db     *sql.DB
	covers *coverCache
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Stats returns the number of active tracks, albums and artists.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var stats Stats
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM music_tracks`).Scan(&stats.Tracks); err != nil {
		return Stats{}, fmt.Errorf("count tracks: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(DISTINCT album_id) FROM music_tracks`).Scan(&stats.Albums); err != nil {
		return Stats{}, fmt.Errorf("count albums: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(DISTINCT artist_id) FROM music_tracks`).Scan(&stats.Artists); err != nil {
		return Stats{}, fmt.Errorf("count artists: %w", err)
	}
	return stats, nil
}

// Artists lists artists that have at least one active track.
func (s *Store) Artists(ctx context.Context) ([]Artist, error) {
	return s.ArtistsPage(ctx, -1, 0)
}

// ArtistsPage returns music artists ordered consistently across pages.
func (s *Store) ArtistsPage(ctx context.Context, limit, offset int) ([]Artist, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ar.id, ar.name,
		       count(DISTINCT CASE WHEN t.missing_at IS NULL THEN t.album_id END),
		       count(CASE WHEN t.missing_at IS NULL THEN 1 END)
		FROM artists ar
		JOIN music_tracks t ON t.artist_id = ar.id
		GROUP BY ar.id
		HAVING count(CASE WHEN t.missing_at IS NULL THEN 1 END) > 0
		ORDER BY ar.name_key, ar.name, ar.id LIMIT ? OFFSET ?`, limit, max(offset, 0))
	if err != nil {
		return nil, fmt.Errorf("list artists: %w", err)
	}
	defer rows.Close()

	artists := []Artist{}
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.AlbumCount, &a.TrackCount); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		artists = append(artists, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate artists: %w", err)
	}
	return artists, nil
}

const albumColumns = `
	al.id, al.title, al.artist_id, ar.name, al.year,
	count(t.id) AS track_count,
	max(t.has_cover) AS has_cover,
	count(DISTINCT t.artist_id) > 1 AS is_compilation,
	al.created_at, COALESCE(sum(t.duration_ms), 0),
	CASE WHEN count(DISTINCT NULLIF(trim(t.genre), '')) = 1 THEN min(NULLIF(trim(t.genre), '')) ELSE '' END
	FROM albums al
	JOIN artists ar ON ar.id = al.artist_id
	JOIN music_tracks t ON t.album_id = al.id AND t.missing_at IS NULL
`

// Albums lists albums, optionally restricted to one artist, ordered by album
// artist and title. Only albums with at least one active track are returned.
func (s *Store) Albums(ctx context.Context, artistID string, limit, offset int) ([]Album, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+albumColumns+`
		WHERE (? = '' OR al.artist_id = ?)
		GROUP BY al.id
		ORDER BY ar.name_key, al.title_key
		LIMIT ? OFFSET ?`, artistID, artistID, limit, max(offset, 0))
	if err != nil {
		return nil, fmt.Errorf("list albums: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}

// Album returns an album with its tracks in disc/track order.
func (s *Store) Album(ctx context.Context, id string) (AlbumDetail, error) {
	var album Album
	var tracksCount, hasCover, compilation int
	err := s.db.QueryRowContext(ctx, `
		SELECT al.id, al.title, al.artist_id, ar.name, al.year,
		       (SELECT count(*) FROM music_tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL),
		       EXISTS(SELECT 1 FROM music_tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL AND x.has_cover = 1),
		       (SELECT count(DISTINCT x.artist_id) FROM music_tracks x WHERE x.album_id = al.id) > 1,
		       al.created_at,
		       COALESCE((SELECT sum(x.duration_ms) FROM music_tracks x WHERE x.album_id=al.id),0),
		       (SELECT CASE WHEN count(DISTINCT NULLIF(trim(x.genre),''))=1 THEN min(NULLIF(trim(x.genre),'')) ELSE '' END FROM music_tracks x WHERE x.album_id=al.id)
		FROM albums al
		JOIN artists ar ON ar.id = al.artist_id
		WHERE al.id = ?`, id).Scan(
		&album.ID, &album.Title, &album.ArtistID, &album.Artist, &album.Year, &tracksCount, &hasCover, &compilation, &album.CreatedAt, &album.DurationMs, &album.Genre,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AlbumDetail{}, ErrNotFound
	}
	if err != nil {
		return AlbumDetail{}, fmt.Errorf("get album: %w", err)
	}
	if tracksCount == 0 {
		return AlbumDetail{}, ErrNotFound
	}
	album.TrackCount = tracksCount
	album.HasCover = hasCover != 0
	album.Compilation = compilation != 0

	rows, err := s.db.QueryContext(ctx, `
		SELECT `+trackColumns+`
		FROM music_tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE t.album_id = ? AND t.missing_at IS NULL
		ORDER BY t.disc_number,
		         CASE WHEN t.track_number = 0 THEN 1 ELSE 0 END,
		         t.track_number,
		         t.title COLLATE NOCASE`, id)
	if err != nil {
		return AlbumDetail{}, fmt.Errorf("list album tracks: %w", err)
	}
	defer rows.Close()
	tracks, err := scanTracks(rows)
	if err != nil {
		return AlbumDetail{}, err
	}
	return AlbumDetail{Album: album, Tracks: tracks}, nil
}

// Search combines artist, album and track matches. An empty query returns
// empty (non-nil) slices.
func (s *Store) Search(ctx context.Context, query string, limit int) (SearchResults, error) {
	return s.SearchFiltered(ctx, query, limit, SearchFilter{})
}

// SearchFiltered combines matches and optionally restricts them to a genre
// and/or year. An empty query returns empty (non-nil) slices.
func (s *Store) SearchFiltered(ctx context.Context, query string, limit int, filter SearchFilter) (SearchResults, error) {
	result := SearchResults{
		Query:     query,
		Artists:   []Artist{},
		Albums:    []Album{},
		Tracks:    []Track{},
		Playlists: []Playlist{},
	}
	if strings.TrimSpace(query) == "" {
		return result, nil
	}
	if limit <= 0 {
		limit = 20
	}
	var err error
	if result.Artists, err = s.searchArtists(ctx, query, limit, filter); err != nil {
		return SearchResults{}, err
	}
	if result.Albums, err = s.searchAlbums(ctx, query, limit, filter); err != nil {
		return SearchResults{}, err
	}
	if result.Tracks, err = s.searchTracks(ctx, query, limit, filter); err != nil {
		return SearchResults{}, err
	}
	if result.Playlists, err = s.searchPlaylists(ctx, query, limit, filter); err != nil {
		return SearchResults{}, err
	}
	if result.MusicBrainzRecordingIDs, err = s.searchRecordingIDs(ctx, result.Tracks); err != nil {
		return SearchResults{}, err
	}
	return result, nil
}

// LibraryCatalog returns a complete (capped) index of the active library for
// owned/missing matching, independent of a search query.
func (s *Store) LibraryCatalog(ctx context.Context) (SearchResults, error) {
	result := SearchResults{
		Query: "", Artists: []Artist{}, Albums: []Album{}, Tracks: []Track{}, Playlists: []Playlist{},
		MusicBrainzRecordingIDs: []string{},
	}
	var err error
	if result.Artists, err = s.Artists(ctx); err != nil {
		return SearchResults{}, err
	}
	if result.Albums, err = s.AlbumsFiltered(ctx, AlbumFilter{Limit: 500}); err != nil {
		return SearchResults{}, err
	}
	if result.Tracks, err = s.TracksFiltered(ctx, TrackFilter{Limit: 1000}); err != nil {
		return SearchResults{}, err
	}
	if err := s.loadMusicBrainzRecordingIDs(ctx, &result.MusicBrainzRecordingIDs); err != nil {
		return SearchResults{}, err
	}
	return result, nil
}

func (s *Store) loadMusicBrainzRecordingIDs(ctx context.Context, destination *[]string) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT ts.provider_id
		FROM track_sources ts
		JOIN music_tracks t ON t.id = ts.track_id AND t.missing_at IS NULL
		WHERE ts.provider = 'musicbrainz' AND ts.provider_id <> ''
		ORDER BY ts.provider_id`)
	if err != nil {
		return fmt.Errorf("list musicbrainz recording ids: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan musicbrainz recording id: %w", err)
		}
		*destination = append(*destination, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate musicbrainz recording ids: %w", err)
	}
	return nil
}

func (s *Store) searchPlaylists(ctx context.Context, query string, limit int, filter SearchFilter) ([]Playlist, error) {
	pattern := "%" + escapeLike(strings.ToLower(strings.TrimSpace(query))) + "%"
	sqlText := playlistSummarySelect + `
		WHERE p.owner_scope = ? AND p.owner_id = ? AND (lower(p.name) LIKE ? ESCAPE '\' OR lower(p.description) LIKE ? ESCAPE '\')`
	args := []any{filter.CollectionOwner.scope, filter.CollectionOwner.id, pattern, pattern}
	if clause, filterArgs := searchScopeFilter(filter, "x"); clause != "" {
		sqlText += ` AND EXISTS (
			SELECT 1 FROM playlist_entries pe
			JOIN music_tracks x ON x.id = pe.track_id
			WHERE pe.playlist_id = p.id AND x.missing_at IS NULL` + clause + `)`
		args = append(args, filterArgs...)
	}
	sqlText += ` ORDER BY lower(p.name), p.id LIMIT ? OFFSET ?`
	args = append(args, limit, max(filter.Offset, 0))
	rows, err := s.db.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("search playlists: %w", err)
	}
	defer rows.Close()
	playlists := []Playlist{}
	for rows.Next() {
		playlist, err := scanPlaylist(rows)
		if err != nil {
			return nil, fmt.Errorf("scan searched playlist: %w", err)
		}
		playlists = append(playlists, playlist)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return playlists, nil
}

func (s *Store) searchArtists(ctx context.Context, query string, limit int, filter SearchFilter) ([]Artist, error) {
	pattern := "%" + escapeLike(normalizeKey(query)) + "%"
	sqlText := `
		SELECT ar.id, ar.name,
		       count(DISTINCT CASE WHEN t.missing_at IS NULL THEN t.album_id END),
		       count(CASE WHEN t.missing_at IS NULL THEN 1 END)
		FROM artists ar
		JOIN music_tracks t ON t.artist_id = ar.id
		WHERE ar.name_key LIKE ? ESCAPE '\'`
	args := []any{pattern}
	if clause, filterArgs := searchScopeFilter(filter, "t"); clause != "" {
		sqlText += clause
		args = append(args, filterArgs...)
	}
	sqlText += `
		GROUP BY ar.id
		HAVING count(CASE WHEN t.missing_at IS NULL THEN 1 END) > 0
		ORDER BY ar.name_key, ar.name, ar.id
		LIMIT ? OFFSET ?`
	args = append(args, limit, max(filter.Offset, 0))
	rows, err := s.db.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("search artists: %w", err)
	}
	defer rows.Close()
	artists := []Artist{}
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.AlbumCount, &a.TrackCount); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		artists = append(artists, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate artists: %w", err)
	}
	return artists, nil
}

func (s *Store) searchAlbums(ctx context.Context, query string, limit int, filter SearchFilter) ([]Album, error) {
	pattern := "%" + escapeLike(normalizeKey(query)) + "%"
	sqlText := `
		SELECT ` + albumColumns + `
		WHERE (al.title_key LIKE ? ESCAPE '\' OR ar.name_key LIKE ? ESCAPE '\')`
	args := []any{pattern, pattern}
	if clause, filterArgs := searchScopeFilter(filter, "t"); clause != "" {
		sqlText += clause
		args = append(args, filterArgs...)
	}
	sqlText += ` GROUP BY al.id ORDER BY ar.name_key, al.title_key, al.id LIMIT ? OFFSET ?`
	args = append(args, limit, max(filter.Offset, 0))
	rows, err := s.db.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("search albums: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}

func (s *Store) searchTracks(ctx context.Context, query string, limit int, filter SearchFilter) ([]Track, error) {
	match := ftsQuery(query)
	if match == "" {
		return []Track{}, nil
	}
	sqlText := `
		SELECT ` + trackColumns + `
		FROM tracks_fts
		JOIN music_tracks t ON t.id = tracks_fts.track_id
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE tracks_fts MATCH ? AND t.missing_at IS NULL`
	args := []any{match}
	if clause, filterArgs := searchScopeFilter(filter, "t"); clause != "" {
		sqlText += clause
		args = append(args, filterArgs...)
	}
	sqlText += ` ORDER BY bm25(tracks_fts), t.id LIMIT ? OFFSET ?`
	args = append(args, limit, max(filter.Offset, 0))
	rows, err := s.db.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("search tracks: %w", err)
	}
	defer rows.Close()
	return scanTracks(rows)
}

// TrackFile returns the path and title of an active track for streaming.
func (s *Store) TrackFile(ctx context.Context, id string) (path, title string, err error) {
	path, title, _, err = s.TrackStreamFile(ctx, id)
	return
}

// TrackStreamFile returns active media and its indexed timeline length.
func (s *Store) TrackStreamFile(ctx context.Context, id string) (path, title string, durationMS int64, err error) {
	err = s.db.QueryRowContext(ctx,
		`SELECT file_path, title, duration_ms FROM tracks WHERE id = ? AND missing_at IS NULL`, id,
	).Scan(&path, &title, &durationMS)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", 0, ErrNotFound
	}
	if err != nil {
		return "", "", 0, fmt.Errorf("find track file: %w", err)
	}
	return path, title, durationMS, nil
}

// Track returns one active track by ID.
func (s *Store) Track(ctx context.Context, id string) (Track, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+trackColumns+`
		FROM tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE t.id = ? AND t.missing_at IS NULL`, id)
	track, err := scanTrack(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Track{}, ErrNotFound
	}
	if err != nil {
		return Track{}, fmt.Errorf("get track: %w", err)
	}
	return track, nil
}

// TracksByID returns the visible tracks among ids, keyed by ID.
func (s *Store) TracksByID(ctx context.Context, ids []string) (map[string]Track, error) {
	if len(ids) == 0 {
		return map[string]Track{}, nil
	}
	list, err := json.Marshal(ids)
	if err != nil {
		return nil, fmt.Errorf("encode track ids: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+trackColumns+`
		FROM tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE t.id IN (SELECT value FROM json_each(?)) AND t.missing_at IS NULL`, string(list))
	if err != nil {
		return nil, fmt.Errorf("get tracks by id: %w", err)
	}
	defer rows.Close()
	tracks, err := scanTracks(rows)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]Track, len(tracks))
	for _, track := range tracks {
		byID[track.ID] = track
	}
	return byID, nil
}

// AddTrackSource records where an imported track came from. Repeated imports of
// the same provider item update the URL and timestamp instead of duplicating.
func (s *Store) AddTrackSource(ctx context.Context, trackID, provider, providerID, url string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO track_sources (track_id, provider, provider_id, url, acquired_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(track_id, provider, provider_id) DO UPDATE SET
			url = excluded.url, acquired_at = excluded.acquired_at`,
		trackID, provider, providerID, url, time.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("record track source: %w", err)
	}
	return nil
}

// trackColumns is the shared SELECT list used by every Track query. The order
// must match scanTrack exactly.
const trackColumns = `
	t.id, t.title, t.artist_id, ar.name, t.album_id, al.title,
	t.track_number, t.disc_number, t.year, t.genre, t.duration_ms, t.codec,
	t.bitrate, t.sample_rate, t.channels, t.has_cover, t.file_path, t.fingerprint,
	t.media_kind,
	COALESCE((SELECT e.podcast_id FROM podcast_episodes e WHERE e.track_id = t.id ORDER BY e.id LIMIT 1), ''),
	COALESCE((SELECT e.id FROM podcast_episodes e WHERE e.track_id = t.id ORDER BY e.id LIMIT 1), ''),
	COALESCE((SELECT p.title FROM podcast_episodes e JOIN podcasts p ON p.id = e.podcast_id
		  WHERE e.track_id = t.id ORDER BY e.id LIMIT 1), ''), t.added_at
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTrack(row rowScanner) (Track, error) {
	var t Track
	var hasCover int
	err := row.Scan(
		&t.ID, &t.Title, &t.ArtistID, &t.Artist, &t.AlbumID, &t.Album,
		&t.TrackNumber, &t.DiscNumber, &t.Year, &t.Genre, &t.DurationMs, &t.Codec,
		&t.Bitrate, &t.SampleRate, &t.Channels, &hasCover, &t.FilePath,
		&t.Fingerprint, &t.MediaKind, &t.PodcastID, &t.EpisodeID, &t.PodcastTitle, &t.AddedAt,
	)
	t.HasCover = hasCover != 0
	return t, err
}

func scanTracks(rows *sql.Rows) ([]Track, error) {
	tracks := []Track{}
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, fmt.Errorf("scan track: %w", err)
		}
		tracks = append(tracks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tracks: %w", err)
	}
	return tracks, nil
}

func scanAlbums(rows *sql.Rows) ([]Album, error) {
	albums := []Album{}
	for rows.Next() {
		var a Album
		var hasCover, compilation int
		if err := rows.Scan(&a.ID, &a.Title, &a.ArtistID, &a.Artist, &a.Year, &a.TrackCount, &hasCover, &compilation, &a.CreatedAt, &a.DurationMs, &a.Genre); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		a.HasCover = hasCover != 0
		a.Compilation = compilation != 0
		albums = append(albums, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate albums: %w", err)
	}
	return albums, nil
}

// ftsQuery turns free-form user text into a safe FTS5 query: every token is
// quoted, so FTS operators typed by the user cannot alter the query.
func ftsQuery(input string) string {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return ""
	}
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.ReplaceAll(field, `"`, `""`)
		parts = append(parts, `"`+field+`"`)
	}
	return strings.Join(parts, " ")
}

func normalizeKey(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}
