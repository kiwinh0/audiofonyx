package podcast

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// SearchResult is a podcast directory hit. The iTunes Search API is only used
// to discover feed URLs; subscribing still fetches and validates the RSS feed.
type SearchResult struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Author       string `json:"author"`
	FeedURL      string `json:"feed_url"`
	ArtworkURL   string `json:"artwork_url,omitempty"`
	Genre        string `json:"genre,omitempty"`
	EpisodeCount int    `json:"episode_count,omitempty"`
}

// Searcher queries the iTunes podcast directory (free, no API key).
type Searcher struct {
	baseURL string
	client  *http.Client
}

func NewSearcher(client *http.Client) *Searcher {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &Searcher{baseURL: "https://itunes.apple.com", client: client}
}

func (s *Searcher) Search(ctx context.Context, term string, limit int) ([]SearchResult, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return nil, fmt.Errorf("%w: search term is required", ErrInvalidInput)
	}
	if limit <= 0 || limit > 50 {
		limit = 25
	}
	params := url.Values{
		"term":   {term},
		"media":  {"podcast"},
		"entity": {"podcast"},
		"limit":  {strconv.Itoa(limit)},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Audiofonyx/podcast-search")
	request.Header.Set("Accept", "application/json")
	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("podcast search: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("podcast search: HTTP %d", response.StatusCode)
	}
	var payload struct {
		Results []struct {
			CollectionID     int64  `json:"collectionId"`
			CollectionName   string `json:"collectionName"`
			ArtistName       string `json:"artistName"`
			FeedURL          string `json:"feedUrl"`
			ArtworkURL       string `json:"artworkUrl600"`
			PrimaryGenreName string `json:"primaryGenreName"`
			TrackCount       int    `json:"trackCount"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("podcast search: %w", err)
	}
	results := make([]SearchResult, 0, len(payload.Results))
	for _, hit := range payload.Results {
		if strings.TrimSpace(hit.FeedURL) == "" || strings.TrimSpace(hit.CollectionName) == "" {
			continue
		}
		results = append(results, SearchResult{
			ID:           hit.CollectionID,
			Title:        hit.CollectionName,
			Author:       hit.ArtistName,
			FeedURL:      hit.FeedURL,
			ArtworkURL:   hit.ArtworkURL,
			Genre:        hit.PrimaryGenreName,
			EpisodeCount: hit.TrackCount,
		})
	}
	return results, nil
}
