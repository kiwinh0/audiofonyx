// Package lyrics fetches song lyrics from LRCLIB, a free, no-auth lyrics API.
package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://lrclib.net"

var ErrUpstream = errors.New("lyrics: upstream error")

type Lyrics struct {
	Plain  string `json:"plain_lyrics"`
	Synced string `json:"synced_lyrics"`
	Source string `json:"source,omitempty"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient() *Client {
	return newClient(defaultBaseURL, &http.Client{Timeout: 15 * time.Second})
}

func newClient(baseURL string, client *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: client}
}

func (c *Client) Fetch(ctx context.Context, title, artist, album string, durationMs int64) (Lyrics, error) {
	params := url.Values{}
	params.Set("track_name", strings.TrimSpace(title))
	params.Set("artist_name", strings.TrimSpace(artist))
	if album := strings.TrimSpace(album); album != "" {
		params.Set("album_name", album)
	}
	if durationMs > 0 {
		params.Set("duration", strconv.FormatInt(durationMs/1000, 10))
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/get?"+params.Encode(), nil)
	if err != nil {
		return Lyrics{}, err
	}
	request.Header.Set("User-Agent", "Audiofonyx/0.1")
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return Lyrics{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return Lyrics{}, nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Lyrics{}, fmt.Errorf("%w: LRCLIB HTTP %d", ErrUpstream, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return Lyrics{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	var payload struct {
		PlainLyrics  string `json:"plainLyrics"`
		SyncedLyrics string `json:"syncedLyrics"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Lyrics{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if strings.TrimSpace(payload.PlainLyrics) == "" && strings.TrimSpace(payload.SyncedLyrics) == "" {
		return Lyrics{}, nil
	}
	return Lyrics{Plain: payload.PlainLyrics, Synced: payload.SyncedLyrics, Source: "lrclib"}, nil
}
