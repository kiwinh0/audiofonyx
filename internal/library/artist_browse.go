package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// artistCreditsSQL pairs every active music track with its own artist and, when
// it is another one, with the artist of its album. It decides which artists are
// listed and what they count.
const artistCreditsSQL = `(
	SELECT t.artist_id, t.album_id, t.genre, t.year FROM music_tracks t
	UNION ALL
	SELECT owner.artist_id, t.album_id, t.genre, t.year
	FROM music_tracks t JOIN albums owner ON owner.id = t.album_id
	WHERE owner.artist_id <> t.artist_id
)`

// artistAlbumsSQL and artistTracksSQL follow the same rule for one artist. Each
// takes the artist ID twice.
const (
	artistAlbumsSQL = `(al.artist_id = ? OR al.id IN (SELECT own.album_id FROM music_tracks own WHERE own.artist_id = ?))`
	artistTracksSQL = `(t.artist_id = ? OR t.album_id IN (SELECT own.id FROM albums own WHERE own.artist_id = ?))`
)

// ArtistSummary reads one artist under the same active-track rules as Artists.
func (s *Store) ArtistSummary(ctx context.Context, id string) (Artist, error) {
	var artist Artist
	err := s.db.QueryRowContext(ctx, `
		SELECT ar.id, ar.name, count(DISTINCT c.album_id), count(*)
		FROM artists ar
		JOIN `+artistCreditsSQL+` c ON c.artist_id = ar.id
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

// ArtistAlbums lists the albums of one artist, and those with a track of theirs,
// for unpaged protocol responses. It reads only albums with active tracks.
func (s *Store) ArtistAlbums(ctx context.Context, id string) ([]Album, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+albumColumns+`
		WHERE `+artistAlbumsSQL+`
		GROUP BY al.id
		ORDER BY al.title_key, al.id`, id, id)
	if err != nil {
		return nil, fmt.Errorf("list artist albums: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}
