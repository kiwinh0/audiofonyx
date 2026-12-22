// Package catalog reads an external music catalogue (Deezer) for discovery:
// structured artists, albums, release types and tracks. It does not download
// audio; acquisition remains the yt-dlp provider chain.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidInput = errors.New("catalog: invalid input")
	ErrUpstream     = errors.New("catalog: upstream error")
)

const defaultBaseURL = "https://api.deezer.com"

type Client struct {
	provider *providerHTTP
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	return NewClientWithCache(baseURL, httpClient, nil)
}

func NewClientWithCache(baseURL string, httpClient *http.Client, cache *ResponseCache) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{provider: newProviderHTTP("Deezer", baseURL, "Audiofonyx/catalog", httpClient, cache, 250*time.Millisecond)}
}

type Artist struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	PictureSmall  string `json:"picture_small,omitempty"`
	PictureMedium string `json:"picture_medium,omitempty"`
	PictureBig    string `json:"picture_big,omitempty"`
	AlbumCount    int    `json:"album_count"`
	Fans          int    `json:"fans"`
}

type Album struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	CoverSmall  string `json:"cover_small,omitempty"`
	CoverMedium string `json:"cover_medium,omitempty"`
	CoverBig    string `json:"cover_big,omitempty"`
	ArtistID    int64  `json:"artist_id"`
	Artist      string `json:"artist"`
	ReleaseDate string `json:"release_date,omitempty"`
	Year        string `json:"year,omitempty"`
	RecordType  string `json:"record_type"`
	TrackCount  int    `json:"track_count"`
}

type Track struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	ArtistID    int64  `json:"artist_id"`
	Artist      string `json:"artist"`
	AlbumID     int64  `json:"album_id"`
	Album       string `json:"album"`
	CoverMedium string `json:"cover_medium,omitempty"`
	DurationMs  int64  `json:"duration_ms"`
	Rank        int    `json:"rank,omitempty"`
	PreviewURL  string `json:"preview_url,omitempty"`
	Explicit    bool   `json:"explicit"`
}

type SearchResults struct {
	Partial []string `json:"partial,omitempty"`
	Stale   []string `json:"stale,omitempty"`
	Query   string   `json:"query"`
	Artists []Artist `json:"artists"`
	Albums  []Album  `json:"albums"`
	Tracks  []Track  `json:"tracks"`
}

type Discovery struct {
	TopTracks  []Track  `json:"top_tracks"`
	TopAlbums  []Album  `json:"top_albums"`
	TopArtists []Artist `json:"top_artists"`
	Partial    []string `json:"partial,omitempty"`
	Stale      []string `json:"stale,omitempty"`
}

type ArtistDetail struct {
	Artist
	Albums    []Album `json:"albums"`
	TopTracks []Track `json:"top_tracks"`
}

type AlbumDetail struct {
	Album
	Tracks     []Track  `json:"tracks"`
	Label      string   `json:"label,omitempty"`
	DurationMs int64    `json:"duration_ms"`
	Fans       int      `json:"fans"`
	Genres     []string `json:"genres,omitempty"`
}

type rawArtist struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	PictureSmall  string `json:"picture_small"`
	PictureMedium string `json:"picture_medium"`
	PictureBig    string `json:"picture_big"`
	NbAlbum       int    `json:"nb_album"`
	NbFan         int    `json:"nb_fan"`
}

type rawAlbum struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	CoverSmall  string    `json:"cover_small"`
	CoverMedium string    `json:"cover_medium"`
	CoverBig    string    `json:"cover_big"`
	Artist      rawArtist `json:"artist"`
	ReleaseDate string    `json:"release_date"`
	RecordType  string    `json:"record_type"`
	NbTracks    int       `json:"nb_tracks"`
}

type rawTrack struct {
	ID       int64     `json:"id"`
	Title    string    `json:"title"`
	Duration int64     `json:"duration"`
	Rank     int       `json:"rank"`
	Preview  string    `json:"preview"`
	Explicit bool      `json:"explicit_lyrics"`
	Artist   rawArtist `json:"artist"`
	Album    rawAlbum  `json:"album"`
}

type rawAlbumPage struct {
	Data  []rawAlbum `json:"data"`
	Total int        `json:"total"`
	Next  string     `json:"next"`
}

type rawAlbumDetail struct {
	rawAlbum
	Label    string `json:"label"`
	Duration int64  `json:"duration"`
	Fans     int    `json:"fans"`
	Genres   struct {
		Data []struct {
			Name string `json:"name"`
		} `json:"data"`
	} `json:"genres"`
	Tracks struct {
		Data []rawTrack `json:"data"`
	} `json:"tracks"`
}

func mapArtist(raw rawArtist) Artist {
	return Artist{
		ID: raw.ID, Name: raw.Name, PictureSmall: raw.PictureSmall,
		PictureMedium: raw.PictureMedium, PictureBig: raw.PictureBig,
		AlbumCount: raw.NbAlbum, Fans: raw.NbFan,
	}
}

func mapAlbum(raw rawAlbum) Album {
	album := Album{
		ID: raw.ID, Title: raw.Title, CoverSmall: raw.CoverSmall,
		CoverMedium: raw.CoverMedium, CoverBig: raw.CoverBig,
		ArtistID: raw.Artist.ID, Artist: raw.Artist.Name,
		ReleaseDate: raw.ReleaseDate, RecordType: raw.RecordType, TrackCount: raw.NbTracks,
	}
	if len(raw.ReleaseDate) >= 4 {
		album.Year = raw.ReleaseDate[:4]
	}
	return album
}

func mapTrack(raw rawTrack) Track {
	return Track{
		ID: raw.ID, Title: raw.Title, ArtistID: raw.Artist.ID, Artist: raw.Artist.Name,
		AlbumID: raw.Album.ID, Album: raw.Album.Title, CoverMedium: raw.Album.CoverMedium,
		DurationMs: raw.Duration * 1000, Rank: raw.Rank, PreviewURL: raw.Preview,
		Explicit: raw.Explicit,
	}
}

type apiEnvelope struct {
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error"`
}

func (c *Client) getJSON(ctx context.Context, path string, out any) error {
	ttl := 6 * time.Hour
	if strings.HasPrefix(path, "/search/") || strings.HasPrefix(path, "/chart/") {
		ttl = 30 * time.Minute
	}
	body, err := c.provider.get(ctx, path, ttl, func(body []byte) error {
		var envelope apiEnvelope
		if err := json.Unmarshal(body, &envelope); err == nil && envelope.Error != nil {
			return fmt.Errorf("%w: %s", ErrUpstream, envelope.Error.Message)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	return nil
}

// searchJSON may return expired lists with explicit provenance.
// Detail endpoints continue using fresh data only.
func searchJSON[T any](c *Client, ctx context.Context, path string) ([]T, bool, error) {
	decode := func(body []byte) ([]T, error) {
		var result struct {
			apiEnvelope
			Data []T `json:"data"`
		}
		if err := json.Unmarshal(body, &result); err != nil || result.Error != nil || result.Data == nil {
			return nil, fmt.Errorf("%w: invalid Deezer list response", ErrUpstream)
		}
		return result.Data, nil
	}
	body, err := c.provider.get(ctx, path, 30*time.Minute, func(body []byte) error {
		_, err := decode(body)
		return err
	})
	if err == nil {
		entries, err := decode(body)
		return entries, false, err
	}
	if errors.Is(err, errTransientProvider) && ctx.Err() == nil {
		key, now := c.provider.baseURL+path, c.provider.now()
		if fresh := c.provider.cache.get(ctx, c.provider.name, key, now); fresh != nil {
			if entries, decodeErr := decode(fresh); decodeErr == nil && ctx.Err() == nil {
				return entries, false, nil
			}
		}
		if cached := c.provider.cache.stale(ctx, c.provider.name, key, now); cached != nil {
			if entries, decodeErr := decode(cached); decodeErr == nil && ctx.Err() == nil {
				return entries, true, nil
			}
		}
	}
	return nil, false, err
}

func queryLimit(limit int) int {
	if limit <= 0 {
		return 12
	}
	if limit > 50 {
		return 50
	}
	return limit
}

func (c *Client) Search(ctx context.Context, query string, limit int) (SearchResults, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return SearchResults{}, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}
	limit = queryLimit(limit)
	params := url.Values{"q": {query}, "limit": {strconv.Itoa(limit)}}
	result := SearchResults{
		Query: query, Artists: []Artist{}, Albums: []Album{}, Tracks: []Track{},
	}
	var firstErr error
	record := func(part string, stale bool, err error) {
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			result.Partial = append(result.Partial, part)
		} else if stale {
			result.Stale = append(result.Stale, part)
		}
	}
	artists, stale, err := searchJSON[rawArtist](c, ctx, "/search/artist?"+params.Encode())
	record("artists", stale, err)
	albums, stale, err := searchJSON[rawAlbum](c, ctx, "/search/album?"+params.Encode())
	record("albums", stale, err)
	tracks, stale, err := searchJSON[rawTrack](c, ctx, "/search/track?"+params.Encode())
	record("tracks", stale, err)
	if err := ctx.Err(); err != nil {
		return SearchResults{}, err
	}
	if len(result.Partial) == 3 {
		return SearchResults{}, firstErr
	}
	for _, raw := range artists {
		result.Artists = append(result.Artists, mapArtist(raw))
	}
	for _, raw := range albums {
		result.Albums = append(result.Albums, mapAlbum(raw))
	}
	for _, raw := range tracks {
		result.Tracks = append(result.Tracks, mapTrack(raw))
	}
	rankSearchResults(query, &result)
	return result, nil
}

func (c *Client) ArtistProfile(ctx context.Context, id int64) (Artist, error) {
	var raw rawArtist
	if err := c.getJSON(ctx, "/artist/"+strconv.FormatInt(id, 10), &raw); err != nil {
		return Artist{}, err
	}
	return mapArtist(raw), nil
}

func (c *Client) Artist(ctx context.Context, id int64) (ArtistDetail, error) {
	artist, err := c.ArtistProfile(ctx, id)
	if err != nil {
		return ArtistDetail{}, err
	}
	albums := []Album{}
	for index := 0; index < 1000; {
		var page rawAlbumPage
		path := "/artist/" + strconv.FormatInt(id, 10) + "/albums?limit=100&index=" + strconv.Itoa(index)
		if err := c.getJSON(ctx, path, &page); err != nil {
			return ArtistDetail{}, err
		}
		for _, rawAlbum := range page.Data {
			albums = append(albums, mapAlbum(rawAlbum))
		}
		if len(page.Data) == 0 {
			break
		}
		index += len(page.Data)
		if page.Total > 0 && len(albums) >= page.Total {
			break
		}
	}
	var top struct {
		Data []rawTrack `json:"data"`
	}
	if err := c.getJSON(ctx, "/artist/"+strconv.FormatInt(id, 10)+"/top?limit=50", &top); err != nil {
		return ArtistDetail{}, err
	}
	topTracks := make([]Track, 0, len(top.Data))
	for _, rawTrack := range top.Data {
		topTracks = append(topTracks, mapTrack(rawTrack))
	}
	return ArtistDetail{Artist: artist, Albums: albums, TopTracks: topTracks}, nil
}

func (c *Client) Album(ctx context.Context, id int64) (AlbumDetail, error) {
	var raw rawAlbumDetail
	if err := c.getJSON(ctx, "/album/"+strconv.FormatInt(id, 10), &raw); err != nil {
		return AlbumDetail{}, err
	}
	detail := AlbumDetail{
		Album: mapAlbum(raw.rawAlbum), Label: raw.Label, DurationMs: raw.Duration * 1000,
		Fans: raw.Fans, Tracks: []Track{},
	}
	for _, rawTrack := range raw.Tracks.Data {
		track := mapTrack(rawTrack)
		if track.AlbumID == 0 {
			track.AlbumID = detail.ID
			track.Album = detail.Title
			track.CoverMedium = detail.CoverMedium
		}
		if track.ArtistID == 0 {
			track.ArtistID = detail.ArtistID
			track.Artist = detail.Artist
		}
		detail.Tracks = append(detail.Tracks, track)
	}
	for _, genre := range raw.Genres.Data {
		detail.Genres = append(detail.Genres, genre.Name)
	}
	return detail, nil
}

// Charts returns Deezer's global charts, used for the editorial discovery home.
func (c *Client) Charts(ctx context.Context, limit int) (Discovery, error) {
	if limit <= 0 {
		limit = 24
	}
	if limit > 50 {
		limit = 50
	}
	discovery := Discovery{
		TopTracks: []Track{}, TopAlbums: []Album{}, TopArtists: []Artist{},
	}
	var firstErr error
	record := func(category string, stale bool, err error) {
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			discovery.Partial = append(discovery.Partial, category)
		} else if stale {
			discovery.Stale = append(discovery.Stale, category)
		}
	}
	tracks, stale, err := searchJSON[rawTrack](c, ctx, "/chart/0/tracks?limit="+strconv.Itoa(limit))
	record("tracks", stale, err)
	albums, stale, err := searchJSON[rawAlbum](c, ctx, "/chart/0/albums?limit="+strconv.Itoa(limit))
	record("albums", stale, err)
	artists, stale, err := searchJSON[rawArtist](c, ctx, "/chart/0/artists?limit="+strconv.Itoa(min(limit, 12)))
	record("artists", stale, err)
	if err := ctx.Err(); err != nil {
		return Discovery{}, err
	}
	if len(discovery.Partial) == 3 {
		return Discovery{}, firstErr
	}
	for _, track := range tracks {
		discovery.TopTracks = append(discovery.TopTracks, mapTrack(track))
	}
	for _, album := range albums {
		discovery.TopAlbums = append(discovery.TopAlbums, mapAlbum(album))
	}
	for _, artist := range artists {
		discovery.TopArtists = append(discovery.TopArtists, mapArtist(artist))
	}
	return discovery, nil
}
