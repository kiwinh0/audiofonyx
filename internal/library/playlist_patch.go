package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PlaylistIndexPatch uses zero-based positions in the original playlist.
// Repeated requested indexes remove only the single referenced occurrence.
type PlaylistIndexPatch struct {
	Name          *string
	Description   *string
	AddTrackIDs   []string
	RemoveIndexes []int
}

// UpdatePlaylistByIndex handles a legacy client's combined edit as one
// transaction. Unchanged occurrences keep their identifiers and order.
func (s *Store) UpdatePlaylistByIndex(ctx context.Context, owner FavoriteOwner, id string, input PlaylistIndexPatch) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin indexed playlist edit: %w", err)
	}
	defer tx.Rollback()

	var name, description string
	err = tx.QueryRowContext(ctx, `
		SELECT name, description FROM playlists WHERE id = ? AND owner_scope = ? AND owner_id = ?`,
		id, owner.scope, owner.id).Scan(&name, &description)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("read playlist for indexed edit: %w", err)
	}
	if input.Name != nil {
		name = strings.TrimSpace(*input.Name)
		if name == "" {
			return ErrInvalidInput
		}
	}
	if input.Description != nil {
		description = strings.TrimSpace(*input.Description)
	}

	var removeIDs []int64
	if len(input.RemoveIndexes) > 0 {
		wanted := make(map[int]struct{}, len(input.RemoveIndexes))
		for _, index := range input.RemoveIndexes {
			if index < 0 {
				return ErrInvalidInput
			}
			wanted[index] = struct{}{}
		}
		removeIDs, err = indexesToPlaylistEntries(ctx, tx, id, wanted)
		if err != nil {
			return err
		}
	}
	for _, trackID := range input.AddTrackIDs {
		if err := ensureTrackExists(ctx, tx, trackID); err != nil {
			return err
		}
	}
	for _, entryID := range removeIDs {
		if _, err := tx.ExecContext(ctx, `DELETE FROM playlist_entries WHERE playlist_id = ? AND id = ?`, id, entryID); err != nil {
			return fmt.Errorf("remove indexed playlist entry: %w", err)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if len(input.AddTrackIDs) > 0 {
		var last int
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(position), -1) FROM playlist_entries WHERE playlist_id = ?`, id).Scan(&last); err != nil {
			return fmt.Errorf("find indexed playlist end: %w", err)
		}
		for index, trackID := range input.AddTrackIDs {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO playlist_entries (playlist_id, track_id, position, added_at) VALUES (?, ?, ?, ?)`,
				id, trackID, last+index+1, now); err != nil {
				return fmt.Errorf("append indexed playlist entry: %w", err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE playlists SET name = ?, description = ?, updated_at = ? WHERE id = ?`,
		name, description, now, id); err != nil {
		return fmt.Errorf("save indexed playlist details: %w", err)
	}
	return tx.Commit()
}

func indexesToPlaylistEntries(ctx context.Context, tx *sql.Tx, id string, wanted map[int]struct{}) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM playlist_entries WHERE playlist_id = ? ORDER BY position, id`, id)
	if err != nil {
		return nil, fmt.Errorf("read playlist order for indexed edit: %w", err)
	}
	defer rows.Close()
	ids := make([]int64, 0, len(wanted))
	for index := 0; rows.Next(); index++ {
		var entryID int64
		if err := rows.Scan(&entryID); err != nil {
			return nil, fmt.Errorf("read indexed playlist entry: %w", err)
		}
		if _, ok := wanted[index]; ok {
			ids = append(ids, entryID)
			if len(ids) == len(wanted) {
				return ids, nil
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate indexed playlist entries: %w", err)
	}
	return nil, ErrInvalidInput
}
