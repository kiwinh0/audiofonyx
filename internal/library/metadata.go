package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// TrackMetadataInput holds the manual edits for a track. Empty strings clear a
// field; title falls back to "Unknown Title".
type TrackMetadataInput struct {
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	Year        string `json:"year"`
	Genre       string `json:"genre"`
	TrackNumber int    `json:"track_number"`
	DiscNumber  int    `json:"disc_number"`
}

// UpdateTrackMetadata applies manual edits and locks the track so rescans keep
// them (the file's tags stop overriding the catalogue row).
func (s *Store) UpdateTrackMetadata(ctx context.Context, id string, input TrackMetadataInput) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update metadata: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM tracks WHERE id = ?`, id).Scan(&exists); err != nil {
		return fmt.Errorf("check track: %w", err)
	}
	if exists == 0 {
		return ErrNotFound
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = "Unknown Title"
	}
	artistName := strings.TrimSpace(input.Artist)
	if artistName == "" {
		artistName = UnknownArtist
	}
	albumTitle := strings.TrimSpace(input.Album)
	if albumTitle == "" {
		albumTitle = UnknownAlbum
	}
	year := strings.TrimSpace(input.Year)
	genre := strings.TrimSpace(input.Genre)

	artistID, err := ensureArtist(ctx, tx, artistName, now)
	if err != nil {
		return err
	}
	albumID, err := ensureAlbum(ctx, tx, artistID, albumTitle, year, now)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tracks SET title = ?, artist_id = ?, album_id = ?, year = ?, genre = ?,
			track_number = ?, disc_number = ?, metadata_locked = 1, updated_at = ?
		WHERE id = ?`,
		title, artistID, albumID, year, genre, max(input.TrackNumber, 0), max(input.DiscNumber, 0), now, id,
	); err != nil {
		return fmt.Errorf("update track metadata: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tracks_fts WHERE track_id = ?`, id); err != nil {
		return fmt.Errorf("delete old search row: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tracks_fts (track_id, title, artist, album) VALUES (?, ?, ?, ?)`,
		id, title, artistName, albumTitle,
	); err != nil {
		return fmt.Errorf("insert search row: %w", err)
	}
	if err := removeOrphans(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update metadata: %w", err)
	}
	return nil
}

// TrackMetadata returns the stored editable fields of a track.
func (s *Store) TrackMetadata(ctx context.Context, id string) (TrackMetadataInput, error) {
	var input TrackMetadataInput
	err := s.db.QueryRowContext(ctx, `
		SELECT t.title, ar.name, al.title, t.year, t.genre, t.track_number, t.disc_number
		FROM tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE t.id = ?`, id).Scan(&input.Title, &input.Artist, &input.Album, &input.Year, &input.Genre, &input.TrackNumber, &input.DiscNumber)
	if errors.Is(err, sql.ErrNoRows) {
		return TrackMetadataInput{}, ErrNotFound
	}
	if err != nil {
		return TrackMetadataInput{}, fmt.Errorf("read track metadata: %w", err)
	}
	return input, nil
}
