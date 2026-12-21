package library

import (
	"context"
	"fmt"
	"strings"
)

// AlbumPage orders the full active catalogue before returning one page.
// Random requests are independently ordered and do not form stable pages.
func (s *Store) AlbumPage(ctx context.Context, order string, limit, offset int) ([]Album, error) {
	orderBy := "ar.name_key, al.title_key, al.id"
	switch strings.ToLower(order) {
	case "alphabeticalbyname":
		orderBy = "al.title_key, ar.name_key, al.id"
	case "byyear":
		// SQLite accepts numeric prefixes (e.g. "2020-01") when casting.
		// Keep malformed and nonpositive years in the unknown-year group.
		orderBy = `CASE WHEN al.year <> '' AND al.year NOT GLOB '*[^0-9]*'
			THEN CAST(al.year AS INTEGER) ELSE 0 END DESC, al.title_key, ar.name_key, al.id`
	case "random":
		orderBy = "random(), al.id"
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+albumColumns+
		` GROUP BY al.id ORDER BY `+orderBy+` LIMIT ? OFFSET ?`,
		min(max(limit, 1), 500), max(offset, 0))
	if err != nil {
		return nil, fmt.Errorf("list album page: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}
