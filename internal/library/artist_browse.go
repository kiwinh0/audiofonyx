package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ArtistSummary reads one artist under the same active-track rules as Artists.
func (s *Store) ArtistSummary(ctx context.Context, id string) (Artist, error) {
	var artist Artist
	err := s.db.QueryRowContext(ctx, `
		SELECT ar.id, ar.name, count(DISTINCT t.album_id), count(t.id)
		FROM artists ar
		JOIN music_tracks t ON t.artist_id = ar.id AND t.missing_at IS NULL
		WHERE ar.id = ?
		GROUP BY ar.id`, id).Scan(&artist.ID, &artist.Name, &artist.AlbumCount, &artist.TrackCount)
	if errors.Is(err, sql.ErrNoRows) {
		return Artist{}, ErrNotFound
	}
	if err != nil {
		return Artist{}, fmt.Errorf("read artist summary: %w", err)
	}
	return artist, nil
}

// ArtistAlbums lists the albums credited to one artist for unpaged protocol
// responses. It reads only album summaries with active tracks.
func (s *Store) ArtistAlbums(ctx context.Context, id string) ([]Album, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+albumColumns+`
		WHERE al.artist_id = ?
		GROUP BY al.id
		ORDER BY al.title_key, al.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list artist albums: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}
