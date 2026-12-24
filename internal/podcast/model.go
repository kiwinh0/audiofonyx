// Package podcast owns RSS subscriptions, their episodes and the background
// downloader that imports an episode into the local library.
package podcast

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("podcast: not found")
	ErrInvalidInput  = errors.New("podcast: invalid input")
	ErrAlreadyExists = errors.New("podcast: already subscribed")
	ErrFeed          = errors.New("podcast: feed fetch failed")
	ErrNoQueued      = errors.New("podcast: no queued episode")
	ErrInvalidState  = errors.New("podcast: invalid state")
)

const (
	StateNew         = "new"
	StateQueued      = "queued"
	StateDownloading = "downloading"
	StateImporting   = "importing"
	StateReady       = "ready"
	StateFailed      = "failed"
)

// Podcast is one RSS subscription.
type Podcast struct {
	ID            string     `json:"id"`
	FeedURL       string     `json:"feed_url"`
	Title         string     `json:"title"`
	Author        string     `json:"author"`
	Description   string     `json:"description"`
	SiteURL       string     `json:"site_url"`
	ImageURL      string     `json:"image_url"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	AutoDownload  bool       `json:"auto_download"`
	EpisodeCount  int        `json:"episode_count"`
	ReadyCount    int        `json:"ready_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// HomeEpisode is the minimal playback payload for a downloaded episode on Home.
type HomeEpisode struct {
	ID          string  `json:"id"`
	PodcastID   string  `json:"podcast_id"`
	Title       string  `json:"title"`
	TrackID     string  `json:"track_id"`
	DurationMs  int64   `json:"duration_ms"`
	PublishedAt *string `json:"published_at,omitempty"`
	// The show and how far the listener got, only in the two lists that cross every show.
	PodcastTitle string `json:"podcast_title,omitempty"`
	ImageURL     string `json:"image_url,omitempty"`
	PositionMs   int64  `json:"position_ms,omitempty"`
}

type HomePreview struct {
	Podcasts      []Podcast              `json:"podcasts"`
	ReadyEpisodes map[string]HomeEpisode `json:"ready_episodes"`
	// NewEpisodes are the latest downloaded ones the listener has not started.
	NewEpisodes []HomeEpisode `json:"new_episodes"`
	// Started is the unfinished episode heard last.
	Started *HomeEpisode `json:"started_episode,omitempty"`
}

// Episode is one item from a podcast feed and its download state. Downloaded
// episodes are imported as ordinary library tracks and point at one via
// TrackID.
type Episode struct {
	ID           string     `json:"id"`
	PodcastID    string     `json:"podcast_id"`
	GUID         string     `json:"guid"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	EnclosureURL string     `json:"enclosure_url"`
	MimeType     string     `json:"mime_type"`
	DurationMs   int64      `json:"duration_ms"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	State        string     `json:"state"`
	Progress     float64    `json:"progress"`
	Error        string     `json:"error,omitempty"`
	Attempts     int        `json:"attempts"`
	TrackID      string     `json:"track_id,omitempty"`
	FilePath     string     `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Detail is a podcast with its episodes, newest first.
type Detail struct {
	Podcast
	Episodes []Episode `json:"episodes"`
}

// Feed is the metadata parsed from an RSS document.
type Feed struct {
	Title       string
	Author      string
	Description string
	SiteURL     string
	ImageURL    string
	Episodes    []FeedEpisode
}

// FeedEpisode is one item in an RSS feed before it is stored.
type FeedEpisode struct {
	GUID         string
	Title        string
	Description  string
	EnclosureURL string
	MimeType     string
	DurationMs   int64
	PublishedAt  *time.Time
}
