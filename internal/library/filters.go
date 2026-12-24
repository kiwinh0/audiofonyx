package library

import (
	"context"
	"fmt"
	"strings"
)

// AlbumFilter narrows and orders the album browser. Empty values mean no
// filter; Sort is whitelisted (artist, title, year, tracks).
type AlbumFilter struct {
	ArtistID string
	Genre    string
	Year     string
	Sort     string
	Limit    int
	Offset   int
}

// TrackFilter narrows and orders the track browser. Sort is whitelisted
// (artist, title, album, year, recent, duration).
type TrackFilter struct {
	ArtistID string
	AlbumID  string
	Genre    string
	Year     string
	Sort     string
	Limit    int
	Offset   int
}

// Facets are the filter values available in the active library.
type Facets struct {
	Genres []string `json:"genres"`
	Years  []string `json:"years"`
}

// GenreStat is one genre with active track/album counts.
type GenreStat struct {
	Name       string `json:"name"`
	SongCount  int    `json:"song_count"`
	AlbumCount int    `json:"album_count"`
}

// SearchFilter narrows text-search results to a genre and/or year.
type SearchFilter struct {
	Offset          int
	CollectionOwner FavoriteOwner
	Genre           string
	Year            string
}

func searchScopeFilter(filter SearchFilter, alias string) (string, []any) {
	var clause strings.Builder
	var args []any
	if genre := strings.TrimSpace(filter.Genre); genre != "" {
		clause.WriteString(" AND lower(" + alias + ".genre) = lower(?)")
		args = append(args, genre)
	}
	if year := strings.TrimSpace(filter.Year); year != "" {
		clause.WriteString(" AND " + alias + ".year = ?")
		args = append(args, year)
	}
	return clause.String(), args
}

func (s *Store) AlbumsFiltered(ctx context.Context, filter AlbumFilter) ([]Album, error) {
	if filter.Limit <= 0 {
		filter.Limit = 100
	}
	if filter.Limit > 500 {
		filter.Limit = 500
	}
	query := `SELECT ` + albumColumns + ` WHERE 1 = 1`
	args := []any{}
	if artistID := strings.TrimSpace(filter.ArtistID); artistID != "" {
		query += ` AND ` + artistAlbumsSQL
		args = append(args, artistID, artistID)
	}
	if genre := strings.TrimSpace(filter.Genre); genre != "" {
		query += ` AND EXISTS (SELECT 1 FROM music_tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL AND lower(x.genre) = lower(?))`
		args = append(args, genre)
	}
	if year := strings.TrimSpace(filter.Year); year != "" {
		query += ` AND EXISTS (SELECT 1 FROM music_tracks x WHERE x.album_id = al.id AND x.missing_at IS NULL AND x.year = ?)`
		args = append(args, year)
	}
	order := "ar.name_key, al.title_key"
	switch strings.ToLower(filter.Sort) {
	case "title":
		order = "al.title_key, ar.name_key"
	case "year":
		order = "CASE WHEN al.year = '' THEN 1 ELSE 0 END, CAST(al.year AS INTEGER) DESC, ar.name_key, al.title_key"
	case "tracks":
		order = "count(t.id) DESC, ar.name_key, al.title_key"
	case "recent":
		order = "max(t.added_at) DESC, ar.name_key, al.title_key"
	}
	query += ` GROUP BY al.id ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	args = append(args, filter.Limit, max(filter.Offset, 0))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list filtered albums: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}

func (s *Store) TracksFiltered(ctx context.Context, filter TrackFilter) ([]Track, error) {
	if filter.Limit <= 0 {
		filter.Limit = 200
	}
	if filter.Limit > 1000 {
		filter.Limit = 1000
	}
	query := `SELECT ` + trackColumns + `
		FROM music_tracks t
		JOIN artists ar ON ar.id = t.artist_id
		JOIN albums al ON al.id = t.album_id
		WHERE t.missing_at IS NULL`
	args := []any{}
	if artistID := strings.TrimSpace(filter.ArtistID); artistID != "" {
		query += ` AND ` + artistTracksSQL
		args = append(args, artistID, artistID)
	}
	if albumID := strings.TrimSpace(filter.AlbumID); albumID != "" {
		query += ` AND t.album_id = ?`
		args = append(args, albumID)
	}
	if genre := strings.TrimSpace(filter.Genre); genre != "" {
		query += ` AND lower(t.genre) = lower(?)`
		args = append(args, genre)
	}
	if year := strings.TrimSpace(filter.Year); year != "" {
		query += ` AND t.year = ?`
		args = append(args, year)
	}
	order := "ar.name_key, al.title_key, t.disc_number, t.track_number, lower(t.title)"
	switch strings.ToLower(filter.Sort) {
	case "title":
		order = "lower(t.title), ar.name_key, al.title_key"
	case "album":
		order = "ar.name_key, al.title_key, t.disc_number, t.track_number, lower(t.title)"
	case "year":
		order = "CASE WHEN t.year = '' THEN 1 ELSE 0 END, CAST(t.year AS INTEGER) DESC, lower(t.title)"
	case "recent":
		order = "t.added_at DESC, lower(t.title)"
	case "duration":
		order = "t.duration_ms DESC, lower(t.title)"
	}
	// Make OFFSET deterministic for exact sort ties in an unchanged library.
	query += ` ORDER BY ` + order + `, t.id LIMIT ? OFFSET ?`
	args = append(args, filter.Limit, max(filter.Offset, 0))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list filtered tracks: %w", err)
	}
	defer rows.Close()
	return scanTracks(rows)
}

func (s *Store) Facets(ctx context.Context) (Facets, error) {
	facets := Facets{Genres: []string{}, Years: []string{}}
	for _, spec := range []struct {
		query string
		dest  *[]string
	}{
		{`SELECT DISTINCT genre FROM music_tracks WHERE missing_at IS NULL AND trim(genre) <> '' ORDER BY lower(genre)`, &facets.Genres},
		{`SELECT DISTINCT year FROM music_tracks WHERE missing_at IS NULL AND trim(year) <> '' ORDER BY year DESC`, &facets.Years},
	} {
		rows, err := s.db.QueryContext(ctx, spec.query)
		if err != nil {
			return Facets{}, fmt.Errorf("read library facets: %w", err)
		}
		for rows.Next() {
			var value string
			if err := rows.Scan(&value); err != nil {
				_ = rows.Close()
				return Facets{}, fmt.Errorf("scan library facet: %w", err)
			}
			*spec.dest = append(*spec.dest, value)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return Facets{}, fmt.Errorf("iterate library facets: %w", err)
		}
		_ = rows.Close()
	}
	return facets, nil
}

func (s *Store) GenreStats(ctx context.Context) ([]GenreStat, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT min(genre), count(*), count(DISTINCT album_id)
		FROM music_tracks
		WHERE missing_at IS NULL AND trim(genre) <> ''
		GROUP BY lower(genre)
		ORDER BY lower(genre)`)
	if err != nil {
		return nil, fmt.Errorf("list genre stats: %w", err)
	}
	defer rows.Close()
	stats := []GenreStat{}
	for rows.Next() {
		var stat GenreStat
		if err := rows.Scan(&stat.Name, &stat.SongCount, &stat.AlbumCount); err != nil {
			return nil, fmt.Errorf("scan genre stat: %w", err)
		}
		stats = append(stats, stat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate genre stats: %w", err)
	}
	return stats, nil
}
