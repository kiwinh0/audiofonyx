package library

import (
	"context"
	"strings"
)

// SearchPage is an independently bounded window for one type of search result.
type SearchPage struct {
	Limit  int
	Offset int
}

// SearchMediaPages provides independent artist, album and track offsets, including
// the full music catalogue for an empty query. It never loads an earlier page.
func (s *Store) SearchMediaPages(ctx context.Context, query string, artist, album, track SearchPage) (SearchResults, error) {
	result := SearchResults{Query: query, Artists: []Artist{}, Albums: []Album{}, Tracks: []Track{}, Playlists: []Playlist{}}
	empty := strings.TrimSpace(query) == ""
	var err error
	if artist.Limit > 0 {
		limit := min(artist.Limit, 500)
		if empty {
			result.Artists, err = s.ArtistsPage(ctx, limit, artist.Offset)
		} else {
			result.Artists, err = s.searchArtists(ctx, query, limit, SearchFilter{Offset: artist.Offset})
		}
		if err != nil {
			return SearchResults{}, err
		}
	}
	if album.Limit > 0 {
		limit := min(album.Limit, 500)
		if empty {
			result.Albums, err = s.AlbumPage(ctx, "alphabeticalByName", limit, album.Offset)
		} else {
			result.Albums, err = s.searchAlbums(ctx, query, limit, SearchFilter{Offset: album.Offset})
		}
		if err != nil {
			return SearchResults{}, err
		}
	}
	if track.Limit > 0 {
		limit := min(track.Limit, 500)
		if empty {
			result.Tracks, err = s.TracksFiltered(ctx, TrackFilter{Limit: limit, Offset: track.Offset})
		} else {
			result.Tracks, err = s.searchTracks(ctx, query, limit, SearchFilter{Offset: track.Offset})
		}
		if err != nil {
			return SearchResults{}, err
		}
	}
	return result, nil
}
