package library

import (
	"context"
	"fmt"
	"strings"
)

// AlbumPageFilter narrows an OpenSubsonic album listing.
type AlbumPageFilter struct {
	Order    string
	Genre    string
	FromYear int
	ToYear   int
	Owner    FavoriteOwner
}

// AlbumPage orders the full active catalogue before returning one page.
func (s *Store) AlbumPage(ctx context.Context, order string, limit, offset int) ([]Album, error) {
	return s.AlbumPageFiltered(ctx, AlbumPageFilter{Order: order}, limit, offset)
}

// AlbumPageFiltered applies filters and ordering before SQL pagination.
func (s *Store) AlbumPageFiltered(ctx context.Context, filter AlbumPageFilter, limit, offset int) ([]Album, error) {
	orderBy := "ar.name_key, al.title_key, al.id"
	const yearSQL = `CASE WHEN al.year <> '' AND al.year NOT GLOB '*[^0-9]*'
		THEN CAST(al.year AS INTEGER) ELSE 0 END`
	var where string
	var prefix string
	var args []any
	switch strings.ToLower(filter.Order) {
	case "alphabeticalbyname":
		orderBy = "al.title_key, ar.name_key, al.id"
	case "newest":
		orderBy = "julianday(al.created_at) DESC, al.created_at DESC, al.title_key, ar.name_key, al.id"
	case "byyear":
		direction := "ASC"
		if filter.FromYear > filter.ToYear {
			direction = "DESC"
		}
		where = " WHERE (" + yearSQL + ") BETWEEN ? AND ?"
		args = append(args, min(filter.FromYear, filter.ToYear), max(filter.FromYear, filter.ToYear))
		orderBy = "(" + yearSQL + ") " + direction + ", al.title_key, ar.name_key, al.id"
	case "bygenre":
		where = ` WHERE EXISTS (SELECT 1 FROM music_tracks g
			WHERE g.album_id = al.id AND lower(trim(g.genre)) = lower(?))`
		args = append(args, strings.TrimSpace(filter.Genre))
		orderBy = "al.title_key, ar.name_key, al.id"
	case "starred":
		where = ` WHERE EXISTS (SELECT 1 FROM account_starred_items si
			WHERE si.item_type='album' AND si.item_id=al.id AND si.owner_scope=? AND si.owner_id=?)`
		args = append(args, filter.Owner.scope, filter.Owner.id)
	case "recent", "frequent":
		// Aggregate history once before joining albums; scoped to the caller.
		prefix = `WITH album_plays AS (
			SELECT listened.album_id, count(*) AS plays, max(julianday(h.played_at)) AS last_played
			FROM listen_history h JOIN music_tracks listened ON listened.id = h.track_id
			WHERE h.owner_scope = ? AND h.owner_id = ? GROUP BY listened.album_id
		) `
		args = append(args, filter.Owner.scope, filter.Owner.id)
		where = " JOIN album_plays ON album_plays.album_id = al.id"
		if strings.EqualFold(filter.Order, "frequent") {
			orderBy = "album_plays.plays DESC, album_plays.last_played DESC, al.title_key, al.id"
		} else {
			orderBy = "album_plays.last_played DESC, al.title_key, al.id"
		}
	case "random":
		orderBy = "random(), al.id"
	}
	args = append(args, min(max(limit, 1), 500), max(offset, 0))
	rows, err := s.db.QueryContext(ctx, prefix+"SELECT "+albumColumns+where+
		" GROUP BY al.id ORDER BY "+orderBy+" LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, fmt.Errorf("list album page: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}
