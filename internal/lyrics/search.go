package lyrics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Candidate is one LRCLIB search hit with its full lyrics.
type Candidate struct {
	ID           int64   `json:"id"`
	TrackName    string  `json:"track_name"`
	ArtistName   string  `json:"artist_name"`
	AlbumName    string  `json:"album_name"`
	Duration     float64 `json:"duration"`
	PlainLyrics  string  `json:"plain_lyrics"`
	SyncedLyrics string  `json:"synced_lyrics"`
}

// Search returns LRCLIB candidates for a track. The caller decides which one
// is right (same title can exist in several languages).
func (c *Client) Search(ctx context.Context, trackName, artistName string) ([]Candidate, error) {
	params := url.Values{}
	params.Set("track_name", strings.TrimSpace(trackName))
	if artist := strings.TrimSpace(artistName); artist != "" {
		params.Set("artist_name", artist)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+"/api/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Audiofonyx/0.1")
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: LRCLIB search HTTP %d", ErrUpstream, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	var hits []struct {
		ID           int64   `json:"id"`
		TrackName    string  `json:"trackName"`
		ArtistName   string  `json:"artistName"`
		AlbumName    string  `json:"albumName"`
		Duration     float64 `json:"duration"`
		PlainLyrics  string  `json:"plainLyrics"`
		SyncedLyrics string  `json:"syncedLyrics"`
	}
	if err := json.Unmarshal(body, &hits); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	candidates := make([]Candidate, 0, len(hits))
	for _, hit := range hits {
		if strings.TrimSpace(hit.PlainLyrics) == "" && strings.TrimSpace(hit.SyncedLyrics) == "" {
			continue
		}
		candidates = append(candidates, Candidate{
			ID:           hit.ID,
			TrackName:    hit.TrackName,
			ArtistName:   hit.ArtistName,
			AlbumName:    hit.AlbumName,
			Duration:     hit.Duration,
			PlainLyrics:  hit.PlainLyrics,
			SyncedLyrics: hit.SyncedLyrics,
		})
	}
	return candidates, nil
}
