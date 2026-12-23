package library

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

const playlistSummarySelect = `
	SELECT p.id, p.name, p.description, p.created_at, p.updated_at,
	       (SELECT count(*) FROM playlist_entries pe WHERE pe.playlist_id = p.id),
	       COALESCE((SELECT sum(t.duration_ms) FROM playlist_entries pe
	                 JOIN tracks t ON t.id = pe.track_id
	                 WHERE pe.playlist_id = p.id), 0)
	FROM playlists p`

// Playlists lists the owner’s playlists with its entry count and total duration.
func (s *Store) Playlists(ctx context.Context, owner FavoriteOwner) ([]Playlist, error) {
	rows, err := s.db.QueryContext(ctx, playlistSummarySelect+` WHERE p.owner_scope = ? AND p.owner_id = ? ORDER BY lower(p.name), p.created_at`, owner.scope, owner.id)
	if err != nil {
		return nil, fmt.Errorf("list playlists: %w", err)
	}
	defer rows.Close()
	playlists := []Playlist{}
	for rows.Next() {
		playlist, err := scanPlaylist(rows)
		if err != nil {
			return nil, fmt.Errorf("scan playlist: %w", err)
		}
		playlists = append(playlists, playlist)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate playlists: %w", err)
	}
	// Release the connection before the second query.
	rows.Close()
	covers, err := s.playlistCovers(ctx, owner)
	if err != nil {
		return nil, err
	}
	for i := range playlists {
		playlists[i].CoverTrackIDs = covers[playlists[i].ID]
	}
	return playlists, nil
}

// playlistCovers picks, for each of the owner's playlists, the first four albums
// that have a cover, in playlist order, and one track of each.
func (s *Store) playlistCovers(ctx context.Context, owner FavoriteOwner) (map[string][]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT playlist_id, track_id FROM (
			SELECT pe.playlist_id, pe.track_id,
			       row_number() OVER (PARTITION BY pe.playlist_id ORDER BY min(pe.position)) AS n
			FROM playlist_entries pe
			JOIN playlists p ON p.id = pe.playlist_id
			JOIN tracks t ON t.id = pe.track_id
			WHERE p.owner_scope = ? AND p.owner_id = ? AND t.has_cover = 1 AND t.missing_at IS NULL
			GROUP BY pe.playlist_id, t.album_id
		) WHERE n <= 4 ORDER BY playlist_id, n`, owner.scope, owner.id)
	if err != nil {
		return nil, fmt.Errorf("list playlist covers: %w", err)
	}
	defer rows.Close()
	covers := map[string][]string{}
	for rows.Next() {
		var playlist, track string
		if err := rows.Scan(&playlist, &track); err != nil {
			return nil, fmt.Errorf("scan playlist cover: %w", err)
		}
		covers[playlist] = append(covers[playlist], track)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate playlist covers: %w", err)
	}
	return covers, nil
}

// Playlist returns one playlist and its ordered entries.
func (s *Store) Playlist(ctx context.Context, owner FavoriteOwner, id string) (PlaylistDetail, error) {
	playlist, err := scanPlaylist(s.db.QueryRowContext(ctx, playlistSummarySelect+` WHERE p.id = ? AND p.owner_scope = ? AND p.owner_id = ?`, id, owner.scope, owner.id))
	if errors.Is(err, sql.ErrNoRows) {
		return PlaylistDetail{}, ErrNotFound
	}
	if err != nil {
		return PlaylistDetail{}, fmt.Errorf("get playlist: %w", err)
	}
	entries, err := s.playlistEntries(ctx, id)
	if err != nil {
		return PlaylistDetail{}, err
	}
	return PlaylistDetail{Playlist: playlist, Entries: entries}, nil
}

func (s *Store) playlistEntries(ctx context.Context, id string) ([]PlaylistEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT pe.id, `+trackColumns+`
		FROM playlist_entries pe
		JOIN tracks t ON t.id = pe.track_id
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE pe.playlist_id = ?
		ORDER BY pe.position, pe.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list playlist entries: %w", err)
	}
	defer rows.Close()
	entries := []PlaylistEntry{}
	for rows.Next() {
		var entry PlaylistEntry
		var track Track
		var hasCover int
		if err := rows.Scan(
			&entry.EntryID, &track.ID, &track.Title, &track.ArtistID, &track.Artist,
			&track.AlbumID, &track.Album, &track.TrackNumber, &track.DiscNumber, &track.Year,
			&track.Genre,
			&track.DurationMs, &track.Codec, &track.Bitrate, &track.SampleRate, &track.Channels,
			&hasCover, &track.FilePath, &track.Fingerprint, &track.MediaKind, &track.PodcastID, &track.EpisodeID, &track.PodcastTitle, &track.AddedAt,
		); err != nil {
			return nil, fmt.Errorf("scan playlist entry: %w", err)
		}
		track.HasCover = hasCover != 0
		entry.Track = track
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate playlist entries: %w", err)
	}
	return entries, nil
}

// CreatePlaylist creates a playlist, optionally populated with track IDs.
func (s *Store) CreatePlaylist(ctx context.Context, owner FavoriteOwner, name, description string, trackIDs []string) (PlaylistDetail, error) {
	if owner.id == "" {
		return PlaylistDetail{}, ErrInvalidInput
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return PlaylistDetail{}, ErrInvalidInput
	}
	id, err := newCollectionID("pl_")
	if err != nil {
		return PlaylistDetail{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PlaylistDetail{}, fmt.Errorf("begin playlist create: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO playlists (id, name, description, created_at, updated_at, owner_scope, owner_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, id, name, strings.TrimSpace(description), now, now, owner.scope, owner.id); err != nil {
		return PlaylistDetail{}, fmt.Errorf("create playlist: %w", err)
	}
	position := 0
	for _, trackID := range trackIDs {
		if err := ensureTrackExists(ctx, tx, trackID); err != nil {
			return PlaylistDetail{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO playlist_entries (playlist_id, track_id, position, added_at)
			VALUES (?, ?, ?, ?)`, id, trackID, position, now); err != nil {
			return PlaylistDetail{}, fmt.Errorf("add playlist entry: %w", err)
		}
		position++
	}
	if err := tx.Commit(); err != nil {
		return PlaylistDetail{}, fmt.Errorf("commit playlist create: %w", err)
	}
	return s.Playlist(ctx, owner, id)
}

// UpdatePlaylist changes the name and description of a playlist.
func (s *Store) UpdatePlaylist(ctx context.Context, owner FavoriteOwner, id, name, description string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrInvalidInput
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE playlists SET name = ?, description = ?, updated_at = ? WHERE id = ? AND owner_scope = ? AND owner_id = ?`,
		name, strings.TrimSpace(description), time.Now().UTC().Format(time.RFC3339Nano), id, owner.scope, owner.id)
	if err != nil {
		return fmt.Errorf("update playlist: %w", err)
	}
	changed, err := result.RowsAffected()
	if err == nil && changed == 0 {
		return ErrNotFound
	}
	return err
}

// DeletePlaylist removes a playlist and its entries (never the library tracks).
func (s *Store) DeletePlaylist(ctx context.Context, owner FavoriteOwner, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM playlists WHERE id = ? AND owner_scope = ? AND owner_id = ?`, id, owner.scope, owner.id)
	if err != nil {
		return fmt.Errorf("delete playlist: %w", err)
	}
	changed, err := result.RowsAffected()
	if err == nil && changed == 0 {
		return ErrNotFound
	}
	return err
}

// AddPlaylistTracks appends tracks to a playlist. Duplicate track IDs are
// allowed as distinct entries.
func (s *Store) AddPlaylistTracks(ctx context.Context, owner FavoriteOwner, id string, trackIDs []string) (PlaylistDetail, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PlaylistDetail{}, fmt.Errorf("begin playlist add: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM playlists WHERE id = ? AND owner_scope = ? AND owner_id = ?`, id, owner.scope, owner.id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return PlaylistDetail{}, ErrNotFound
	} else if err != nil {
		return PlaylistDetail{}, fmt.Errorf("look up playlist: %w", err)
	}
	var position int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) FROM playlist_entries WHERE playlist_id = ?`, id,
	).Scan(&position); err != nil {
		return PlaylistDetail{}, fmt.Errorf("find playlist end: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, trackID := range trackIDs {
		if err := ensureTrackExists(ctx, tx, trackID); err != nil {
			return PlaylistDetail{}, err
		}
		position++
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO playlist_entries (playlist_id, track_id, position, added_at)
			VALUES (?, ?, ?, ?)`, id, trackID, position, now); err != nil {
			return PlaylistDetail{}, fmt.Errorf("add playlist entry: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, now, id); err != nil {
		return PlaylistDetail{}, fmt.Errorf("touch playlist: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return PlaylistDetail{}, fmt.Errorf("commit playlist add: %w", err)
	}
	return s.Playlist(ctx, owner, id)
}

// ReplacePlaylistTracks replaces every entry without a precondition. Legacy
// OpenSubsonic clients use this compatibility operation.
func (s *Store) ReplacePlaylistTracks(ctx context.Context, owner FavoriteOwner, id string, trackIDs []string) (PlaylistDetail, error) {
	return s.ReplacePlaylistTracksIfCurrent(ctx, owner, id, trackIDs, nil)
}

// ReplacePlaylistTracksIfCurrent compares the observed entry IDs in order, then
// replaces the tracks, all inside one transaction. A nil expectation keeps the
// legacy behavior; an empty non-nil expectation requires an empty playlist.
func (s *Store) ReplacePlaylistTracksIfCurrent(ctx context.Context, owner FavoriteOwner, id string, trackIDs []string, expected []int64) (PlaylistDetail, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PlaylistDetail{}, fmt.Errorf("begin playlist replace: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM playlists WHERE id = ? AND owner_scope = ? AND owner_id = ?`, id, owner.scope, owner.id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return PlaylistDetail{}, ErrNotFound
	} else if err != nil {
		return PlaylistDetail{}, fmt.Errorf("look up playlist for replace: %w", err)
	}
	if expected != nil {
		for _, entryID := range expected {
			if entryID <= 0 {
				return PlaylistDetail{}, ErrInvalidInput
			}
		}
		if err := comparePlaylistEntryOrder(ctx, tx, id, expected); err != nil {
			return PlaylistDetail{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM playlist_entries WHERE playlist_id = ?`, id); err != nil {
		return PlaylistDetail{}, fmt.Errorf("clear playlist entries: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for position, trackID := range trackIDs {
		if err := ensureTrackExists(ctx, tx, trackID); err != nil {
			return PlaylistDetail{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO playlist_entries (playlist_id, track_id, position, added_at)
			VALUES (?, ?, ?, ?)`, id, trackID, position, now); err != nil {
			return PlaylistDetail{}, fmt.Errorf("replace playlist entry: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, now, id); err != nil {
		return PlaylistDetail{}, fmt.Errorf("touch replaced playlist: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return PlaylistDetail{}, fmt.Errorf("commit playlist replace: %w", err)
	}
	return s.Playlist(ctx, owner, id)
}

func comparePlaylistEntryOrder(ctx context.Context, tx *sql.Tx, id string, expected []int64) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM playlist_entries WHERE playlist_id = ? ORDER BY position, id`, id)
	if err != nil {
		return fmt.Errorf("read playlist entry order: %w", err)
	}
	defer rows.Close()
	index := 0
	for rows.Next() {
		var entryID int64
		if err := rows.Scan(&entryID); err != nil {
			return fmt.Errorf("read playlist entry identifier: %w", err)
		}
		if index >= len(expected) || expected[index] != entryID {
			return ErrPlaylistChanged
		}
		index++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate playlist entry order: %w", err)
	}
	if index != len(expected) {
		return ErrPlaylistChanged
	}
	return nil
}

// RemovePlaylistEntry removes one ordered entry by its entry ID.
func (s *Store) RemovePlaylistEntry(ctx context.Context, owner FavoriteOwner, playlistID string, entryID int64) error {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM playlist_entries WHERE id = ? AND playlist_id = ?
		AND EXISTS (SELECT 1 FROM playlists p WHERE p.id = playlist_entries.playlist_id AND p.owner_scope = ? AND p.owner_id = ?)`, entryID, playlistID, owner.scope, owner.id)
	if err != nil {
		return fmt.Errorf("remove playlist entry: %w", err)
	}
	changed, err := result.RowsAffected()
	if err == nil && changed == 0 {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ? AND owner_scope = ? AND owner_id = ?`,
		time.Now().UTC().Format(time.RFC3339Nano), playlistID, owner.scope, owner.id)
	return err
}

func ensureTrackExists(ctx context.Context, tx *sql.Tx, trackID string) error {
	var exists int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM tracks WHERE id = ?`, trackID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("look up track: %w", err)
	}
	return nil
}

// FavoriteOwner names a verified identity's private favorites namespace.
type FavoriteOwner struct{ scope, id string }

func NativeFavoriteOwner(userID string) FavoriteOwner { return FavoriteOwner{"native", userID} }

// SubsonicFavoriteOwner is the current single configured OpenSubsonic account
// slot. Renaming or rotating that slot does not link it to a native user.
func SubsonicFavoriteOwner() FavoriteOwner { return FavoriteOwner{"subsonic", "configured-account"} }

// SetStarred marks or unmarks a track, album or artist as a favorite.
func (s *Store) SetStarred(ctx context.Context, owner FavoriteOwner, kind, id string, starred bool) error {
	if owner.id == "" {
		return ErrInvalidInput
	}
	var table string
	switch kind {
	case "track":
		table = "tracks"
	case "album":
		table = "albums"
	case "artist":
		table = "artists"
	default:
		return ErrInvalidInput
	}
	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM `+table+` WHERE id = ?`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("look up starred item: %w", err)
	}
	if starred {
		_, err = s.db.ExecContext(ctx, `
			INSERT INTO account_starred_items (owner_scope, owner_id, item_type, item_id, starred_at) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(owner_scope, owner_id, item_type, item_id) DO NOTHING`,
			owner.scope, owner.id, kind, id, time.Now().UTC().Format(time.RFC3339Nano))
	} else {
		_, err = s.db.ExecContext(ctx,
			`DELETE FROM account_starred_items WHERE owner_scope = ? AND owner_id = ? AND item_type = ? AND item_id = ?`, owner.scope, owner.id, kind, id)
	}
	if err != nil {
		return fmt.Errorf("set starred item: %w", err)
	}
	return nil
}

// Starred returns starred tracks, albums and artists, most recently starred
// first.
func (s *Store) Starred(ctx context.Context, owner FavoriteOwner) (Starred, error) {
	if owner.id == "" {
		return Starred{}, ErrInvalidInput
	}
	result := Starred{Tracks: []Track{}, Albums: []Album{}, Artists: []Artist{}}
	trackRows, err := s.db.QueryContext(ctx, `
		SELECT `+trackColumns+`
		FROM account_starred_items si
		JOIN tracks t ON t.id = si.item_id AND si.item_type = 'track'
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE si.owner_scope = ? AND si.owner_id = ?
		ORDER BY si.starred_at DESC`, owner.scope, owner.id)
	if err != nil {
		return Starred{}, fmt.Errorf("list starred tracks: %w", err)
	}
	tracks, err := scanTracks(trackRows)
	_ = trackRows.Close()
	if err != nil {
		return Starred{}, err
	}
	result.Tracks = tracks

	albumRows, err := s.db.QueryContext(ctx, `
		SELECT al.id, al.title, al.artist_id, ar.name, al.year,
		       (SELECT count(*) FROM tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL),
		       EXISTS(SELECT 1 FROM tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL AND x.has_cover = 1),
		       (SELECT count(DISTINCT x.artist_id) FROM tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL) > 1,
		       al.created_at,
		       COALESCE((SELECT sum(x.duration_ms) FROM tracks x WHERE x.album_id=al.id AND x.missing_at IS NULL),0),
		       (SELECT CASE WHEN count(DISTINCT NULLIF(trim(x.genre),''))=1 THEN min(NULLIF(trim(x.genre),'')) ELSE '' END FROM tracks x WHERE x.album_id=al.id AND x.missing_at IS NULL)
		FROM account_starred_items si
		JOIN albums al ON al.id = si.item_id AND si.item_type = 'album'
		JOIN artists ar ON ar.id = al.artist_id
		WHERE si.owner_scope = ? AND si.owner_id = ?
		ORDER BY si.starred_at DESC`, owner.scope, owner.id)
	if err != nil {
		return Starred{}, fmt.Errorf("list starred albums: %w", err)
	}
	albums, err := scanAlbums(albumRows)
	_ = albumRows.Close()
	if err != nil {
		return Starred{}, err
	}
	result.Albums = albums

	artistRows, err := s.db.QueryContext(ctx, `
		SELECT ar.id, ar.name,
		       (SELECT count(DISTINCT t.album_id) FROM tracks t WHERE t.artist_id = ar.id AND t.missing_at IS NULL),
		       (SELECT count(*) FROM tracks t WHERE t.artist_id = ar.id AND t.missing_at IS NULL)
		FROM account_starred_items si
		JOIN artists ar ON ar.id = si.item_id AND si.item_type = 'artist'
		WHERE si.owner_scope = ? AND si.owner_id = ?
		ORDER BY si.starred_at DESC`, owner.scope, owner.id)
	if err != nil {
		return Starred{}, fmt.Errorf("list starred artists: %w", err)
	}
	defer artistRows.Close()
	for artistRows.Next() {
		var artist Artist
		if err := artistRows.Scan(&artist.ID, &artist.Name, &artist.AlbumCount, &artist.TrackCount); err != nil {
			return Starred{}, fmt.Errorf("scan starred artist: %w", err)
		}
		result.Artists = append(result.Artists, artist)
	}
	if err := artistRows.Err(); err != nil {
		return Starred{}, fmt.Errorf("iterate starred artists: %w", err)
	}
	return result, nil
}

// RecordListen appends one playback event for a track.
func (s *Store) RecordListen(ctx context.Context, owner FavoriteOwner, trackID string, playedAt time.Time) error {
	if owner.id == "" {
		return ErrInvalidInput
	}
	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM tracks WHERE id = ? AND missing_at IS NULL`, trackID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("look up listened track: %w", err)
	}
	if playedAt.IsZero() {
		playedAt = time.Now().UTC()
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO listen_history (track_id, played_at, submission, owner_scope, owner_id) VALUES (?, ?, 1, ?, ?)`,
		trackID, playedAt.UTC().Format(time.RFC3339Nano), owner.scope, owner.id); err != nil {
		return fmt.Errorf("record listen: %w", err)
	}
	return nil
}

// History returns the most recent listen events, newest first.
func (s *Store) History(ctx context.Context, owner FavoriteOwner, limit int) ([]HistoryEntry, error) {
	return s.HistoryPage(ctx, owner, limit, 0)
}

// HistoryPage uses the account-local order of UTC timestamp and event ID.
// Stored RFC3339Nano timestamps have optional fractional seconds. Comparing
// without the trailing Z correctly orders whole seconds and fractional values.
func (s *Store) HistoryPage(ctx context.Context, owner FavoriteOwner, limit, offset int) ([]HistoryEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT h.id, h.played_at, `+trackColumns+`
		FROM listen_history h
		JOIN tracks t ON t.id = h.track_id
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE h.owner_scope = ? AND h.owner_id = ?
		ORDER BY rtrim(h.played_at, 'Z') DESC, h.id DESC
		LIMIT ? OFFSET ?`, owner.scope, owner.id, limit, max(offset, 0))
	if err != nil {
		return nil, fmt.Errorf("list listen history: %w", err)
	}
	defer rows.Close()
	entries := []HistoryEntry{}
	for rows.Next() {
		var entry HistoryEntry
		var track Track
		var hasCover int
		var playedAt string
		if err := rows.Scan(
			&entry.ID, &playedAt, &track.ID, &track.Title, &track.ArtistID, &track.Artist,
			&track.AlbumID, &track.Album, &track.TrackNumber, &track.DiscNumber, &track.Year,
			&track.Genre,
			&track.DurationMs, &track.Codec, &track.Bitrate, &track.SampleRate, &track.Channels,
			&hasCover, &track.FilePath, &track.Fingerprint, &track.MediaKind, &track.PodcastID, &track.EpisodeID, &track.PodcastTitle, &track.AddedAt,
		); err != nil {
			return nil, fmt.Errorf("scan listen history: %w", err)
		}
		track.HasCover = hasCover != 0
		entry.Track = track
		entry.PlayedAt, _ = time.Parse(time.RFC3339Nano, playedAt)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate listen history: %w", err)
	}
	return entries, nil
}

// ClearHistory removes the owner’s listen-history events and returns how many rows
// were deleted. Tracks, favorites and playlists are untouched.
func (s *Store) ClearHistory(ctx context.Context, owner FavoriteOwner) (int64, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM listen_history WHERE owner_scope = ? AND owner_id = ?`, owner.scope, owner.id)
	if err != nil {
		return 0, fmt.Errorf("clear listen history: %w", err)
	}
	cleared, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count cleared history: %w", err)
	}
	return cleared, nil
}

func scanPlaylist(row rowScanner) (Playlist, error) {
	var playlist Playlist
	var created, updated string
	if err := row.Scan(
		&playlist.ID, &playlist.Name, &playlist.Description, &created, &updated,
		&playlist.TrackCount, &playlist.DurationMs,
	); err != nil {
		return Playlist{}, err
	}
	playlist.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	playlist.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return playlist, nil
}

func newCollectionID(prefix string) (string, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate collection id: %w", err)
	}
	return prefix + hex.EncodeToString(buf[:]), nil
}
