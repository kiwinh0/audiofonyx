package library

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

// RandomTracks chooses from all eligible active tracks. It holds at most size
// IDs while scanning lightweight metadata, then reads only the selected rows.
func (s *Store) RandomTracks(ctx context.Context, genre string, fromYear, toYear, size int) ([]Track, error) {
	size = min(size, 500)
	if size <= 0 {
		return []Track{}, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("start random track lookup: %w", err)
	}
	defer tx.Rollback()

	ids, err := sampleTrackIDs(ctx, tx, genre, fromYear, toYear, size)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []Track{}, nil
	}
	selected, err := readRandomTracks(ctx, tx, ids)
	if err != nil {
		return nil, err
	}
	// The reservoir gives a uniform subset. Shuffle its presentation order,
	// including when the eligible catalogue is smaller than the requested size.
	rand.Shuffle(len(selected), func(i, j int) { selected[i], selected[j] = selected[j], selected[i] })
	return selected, nil
}

func sampleTrackIDs(ctx context.Context, tx *sql.Tx, genre string, fromYear, toYear, size int) ([]string, error) {
	query := `SELECT id, year FROM music_tracks WHERE missing_at IS NULL`
	var args []any
	if genre = strings.TrimSpace(genre); genre != "" {
		query += ` AND lower(genre) = lower(?)`
		args = append(args, genre)
	}
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list random track candidates: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0, size)
	seen := 0
	for rows.Next() {
		var id, rawYear string
		if err := rows.Scan(&id, &rawYear); err != nil {
			return nil, fmt.Errorf("scan random track candidate: %w", err)
		}
		if fromYear > 0 || toYear > 0 {
			// Match the protocol's existing positive integer year rules; a
			// SQLite CAST would accidentally accept malformed values by prefix.
			year, err := strconv.Atoi(strings.TrimSpace(rawYear))
			if err != nil || year <= 0 || (fromYear > 0 && year < fromYear) || (toYear > 0 && year > toYear) {
				continue
			}
		}
		seen++
		if len(ids) < size {
			ids = append(ids, id)
		} else if slot := rand.IntN(seen); slot < len(ids) {
			ids[slot] = id
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate random track candidates: %w", err)
	}
	return ids, nil
}

func readRandomTracks(ctx context.Context, tx *sql.Tx, ids []string) ([]Track, error) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	rows, err := tx.QueryContext(ctx, `SELECT `+trackColumns+`
		FROM music_tracks t JOIN artists ar ON ar.id = t.artist_id JOIN albums al ON al.id = t.album_id
		WHERE t.id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("read random tracks: %w", err)
	}
	defer rows.Close()
	return scanTracks(rows)
}
