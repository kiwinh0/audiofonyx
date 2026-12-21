package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StoredLyrics is a user-selected or hand-written lyric override.
type StoredLyrics struct {
	Plain  string `json:"plain_lyrics"`
	Synced string `json:"synced_lyrics"`
	Source string `json:"source"`
}

// LyricsOverride returns the stored override for a track, if any.
func (s *Store) LyricsOverride(ctx context.Context, trackID string) (StoredLyrics, bool, error) {
	var lyrics StoredLyrics
	err := s.db.QueryRowContext(ctx,
		`SELECT plain, synced, source FROM track_lyrics WHERE track_id = ?`, trackID).
		Scan(&lyrics.Plain, &lyrics.Synced, &lyrics.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return StoredLyrics{}, false, nil
	}
	if err != nil {
		return StoredLyrics{}, false, fmt.Errorf("read lyrics override: %w", err)
	}
	return lyrics, true, nil
}

// SaveLyricsOverride stores the lyrics the user chose or wrote, replacing any
// previous override for the track.
func (s *Store) SaveLyricsOverride(ctx context.Context, trackID string, lyrics StoredLyrics) error {
	if strings.TrimSpace(lyrics.Plain) == "" && strings.TrimSpace(lyrics.Synced) == "" {
		return ErrInvalidInput
	}
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM tracks WHERE id = ?`, trackID).Scan(&exists); err != nil {
		return fmt.Errorf("check track for lyrics: %w", err)
	}
	if exists == 0 {
		return ErrNotFound
	}
	source := strings.TrimSpace(lyrics.Source)
	if source == "" {
		source = "manual"
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO track_lyrics (track_id, plain, synced, source, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(track_id) DO UPDATE SET
			plain = excluded.plain, synced = excluded.synced, source = excluded.source, updated_at = excluded.updated_at`,
		trackID, lyrics.Plain, lyrics.Synced, source, now)
	if err != nil {
		return fmt.Errorf("save lyrics override: %w", err)
	}
	return nil
}

// DeleteLyricsOverride removes the override so the automatic match is used.
func (s *Store) DeleteLyricsOverride(ctx context.Context, trackID string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM track_lyrics WHERE track_id = ?`, trackID); err != nil {
		return fmt.Errorf("delete lyrics override: %w", err)
	}
	return nil
}
