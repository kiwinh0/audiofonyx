package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// RemovalKind names what a removal request targets.
type RemovalKind string

const (
	RemovalTrack  RemovalKind = "track"
	RemovalAlbum  RemovalKind = "album"
	RemovalArtist RemovalKind = "artist"
)

// RemovalFile is one catalogued file that a removal covers.
type RemovalFile struct {
	TrackID string
	Path    string
}

const (
	albumRemovalSQL  = `SELECT id, file_path FROM tracks WHERE album_id = ? AND media_kind = 'music'`
	artistRemovalSQL = `
		SELECT t.id, t.file_path FROM tracks t
		WHERE t.media_kind = 'music' AND (t.artist_id = ? OR t.album_id IN (SELECT al.id FROM albums al WHERE al.artist_id = ?))`
)

// RemovalFiles lists the files that RemoveTrack, RemoveAlbum or RemoveArtist
// would take out of the catalogue. An unknown ID yields an empty list.
func (s *Store) RemovalFiles(ctx context.Context, kind RemovalKind, id string) ([]RemovalFile, error) {
	query, args := `SELECT id, file_path FROM tracks WHERE id = ?`, []any{id}
	switch kind {
	case RemovalAlbum:
		query = albumRemovalSQL
	case RemovalArtist:
		query, args = artistRemovalSQL, []any{id, id}
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("find files to remove: %w", err)
	}
	defer rows.Close()
	files := make([]RemovalFile, 0)
	for rows.Next() {
		var file RemovalFile
		if err := rows.Scan(&file.TrackID, &file.Path); err != nil {
			return nil, fmt.Errorf("scan file to remove: %w", err)
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

// RemoveTrack removes a track from the catalogue and returns its file path.
// Derived rows (search index, stars, playlist entries, history, sources) are
// cleaned up through explicit deletes and foreign-key cascades; orphaned
// albums and artists are removed. The file on disk is left alone: callers may
// delete it or exclude the path from future scans.
func (s *Store) RemoveTrack(ctx context.Context, id string) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin remove track: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var path string
	if err := tx.QueryRowContext(ctx, `SELECT file_path FROM tracks WHERE id = ?`, id).Scan(&path); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("find track to remove: %w", err)
	}
	if err := removeTrackRows(ctx, tx, []string{id}); err != nil {
		return nil, err
	}
	if err := removeOrphans(ctx, tx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit remove track: %w", err)
	}
	return []string{path}, nil
}

// RemoveAlbum removes the music tracks of an album, returning
// the removed file paths.
func (s *Store) RemoveAlbum(ctx context.Context, id string) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin remove album: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, albumRemovalSQL, id)
	if err != nil {
		return nil, fmt.Errorf("find album tracks: %w", err)
	}
	ids := make([]string, 0)
	paths := make([]string, 0)
	for rows.Next() {
		var trackID, path string
		if err := rows.Scan(&trackID, &path); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan album track: %w", err)
		}
		ids = append(ids, trackID)
		paths = append(paths, path)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM albums WHERE id = ?`, id).Scan(&exists); err != nil {
			return nil, fmt.Errorf("check album existence: %w", err)
		}
		if exists == 0 {
			return nil, ErrNotFound
		}
	}
	if err := removeTrackRows(ctx, tx, ids); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM starred_items WHERE item_type = 'album' AND item_id = ?`, id); err != nil {
		return nil, fmt.Errorf("remove album stars: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM albums WHERE id = ? AND NOT EXISTS (SELECT 1 FROM tracks WHERE album_id = albums.id)`, id); err != nil {
		return nil, fmt.Errorf("remove album: %w", err)
	}
	if err := removeOrphans(ctx, tx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit remove album: %w", err)
	}
	return paths, nil
}

// RemoveArtist removes music tracks and empty albums attributed to an artist and the
// artist row itself, returning the removed file paths.
func (s *Store) RemoveArtist(ctx context.Context, id string) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin remove artist: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, artistRemovalSQL, id, id)
	if err != nil {
		return nil, fmt.Errorf("find artist tracks: %w", err)
	}
	ids := make([]string, 0)
	paths := make([]string, 0)
	for rows.Next() {
		var trackID, path string
		if err := rows.Scan(&trackID, &path); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan artist track: %w", err)
		}
		ids = append(ids, trackID)
		paths = append(paths, path)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM artists WHERE id = ?`, id).Scan(&exists); err != nil {
			return nil, fmt.Errorf("check artist existence: %w", err)
		}
		if exists == 0 {
			return nil, ErrNotFound
		}
	}
	if err := removeTrackRows(ctx, tx, ids); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM starred_items WHERE item_type = 'album'
		AND item_id IN (SELECT id FROM albums WHERE artist_id = ?)`, id); err != nil {
		return nil, fmt.Errorf("remove album stars: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM albums WHERE artist_id = ? AND NOT EXISTS (SELECT 1 FROM tracks WHERE album_id = albums.id)`, id); err != nil {
		return nil, fmt.Errorf("remove artist albums: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM starred_items WHERE item_type = 'artist' AND item_id = ?`, id); err != nil {
		return nil, fmt.Errorf("remove artist stars: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM artists WHERE id = ? AND NOT EXISTS (SELECT 1 FROM tracks WHERE artist_id = artists.id) AND NOT EXISTS (SELECT 1 FROM albums WHERE artist_id = artists.id)`, id); err != nil {
		return nil, fmt.Errorf("remove artist: %w", err)
	}
	if err := removeOrphans(ctx, tx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit remove artist: %w", err)
	}
	return paths, nil
}

// ExcludePaths records paths as excluded so future scans skip them.
func (s *Store) ExcludePaths(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin exclude paths: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO library_exclusions (path, created_at) VALUES (?, ?)`, path, now); err != nil {
			return fmt.Errorf("exclude path: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit exclude paths: %w", err)
	}
	return nil
}

func removeTrackRows(ctx context.Context, tx *sql.Tx, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tracks_fts WHERE track_id IN (`+placeholders+`)`, args...); err != nil {
		return fmt.Errorf("remove track search rows: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM starred_items WHERE item_type = 'track' AND item_id IN (`+placeholders+`)`, args...); err != nil {
		return fmt.Errorf("remove track stars: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wanted_tracks SET track_id = NULL WHERE track_id IN (`+placeholders+`)`, args...); err != nil {
		return fmt.Errorf("detach wanted tracks: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tracks WHERE id IN (`+placeholders+`)`, args...); err != nil {
		return fmt.Errorf("remove tracks: %w", err)
	}
	return nil
}

// removeOrphans deletes albums without tracks and artists without tracks or
// albums, together with their starred markers.
func removeOrphans(ctx context.Context, tx *sql.Tx) error {
	albumRows, err := tx.QueryContext(ctx, `
		SELECT id FROM albums al WHERE NOT EXISTS (SELECT 1 FROM tracks t WHERE t.album_id = al.id)`)
	if err != nil {
		return fmt.Errorf("find orphan albums: %w", err)
	}
	albumIDs := make([]string, 0)
	for albumRows.Next() {
		var id string
		if err := albumRows.Scan(&id); err != nil {
			_ = albumRows.Close()
			return fmt.Errorf("scan orphan album: %w", err)
		}
		albumIDs = append(albumIDs, id)
	}
	if err := albumRows.Close(); err != nil {
		return err
	}
	for _, id := range albumIDs {
		if _, err := tx.ExecContext(ctx, `DELETE FROM starred_items WHERE item_type = 'album' AND item_id = ?`, id); err != nil {
			return fmt.Errorf("remove orphan album stars: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM albums WHERE id = ?`, id); err != nil {
			return fmt.Errorf("remove orphan album: %w", err)
		}
	}
	artistRows, err := tx.QueryContext(ctx, `
		SELECT id FROM artists ar
		WHERE NOT EXISTS (SELECT 1 FROM tracks t WHERE t.artist_id = ar.id)
		AND NOT EXISTS (SELECT 1 FROM albums al WHERE al.artist_id = ar.id)`)
	if err != nil {
		return fmt.Errorf("find orphan artists: %w", err)
	}
	artistIDs := make([]string, 0)
	for artistRows.Next() {
		var id string
		if err := artistRows.Scan(&id); err != nil {
			_ = artistRows.Close()
			return fmt.Errorf("scan orphan artist: %w", err)
		}
		artistIDs = append(artistIDs, id)
	}
	if err := artistRows.Close(); err != nil {
		return err
	}
	for _, id := range artistIDs {
		if _, err := tx.ExecContext(ctx, `DELETE FROM starred_items WHERE item_type = 'artist' AND item_id = ?`, id); err != nil {
			return fmt.Errorf("remove orphan artist stars: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM artists WHERE id = ?`, id); err != nil {
			return fmt.Errorf("remove orphan artist: %w", err)
		}
	}
	return nil
}
