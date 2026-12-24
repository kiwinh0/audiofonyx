// Package acquisition owns the acquisition spine: wanted tracks, provider
// candidates, the durable job state machine and the importer that lands a
// verified file in the library.
package acquisition

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("acquisition: not found")
	ErrNoQueued      = errors.New("acquisition: no queued job")
	ErrInvalidInput  = errors.New("acquisition: invalid input")
	ErrImportPending = errors.New("acquisition: import pending")
	ErrInvalidState  = errors.New("acquisition: invalid state")
)

const (
	StateQueued      = "queued"
	StateResolving   = "resolving"
	StateSearching   = "searching"
	StateDownloading = "downloading"
	StateVerifying   = "verifying"
	StateTagging     = "tagging"
	StateImporting   = "importing"
	StateReady       = "ready"
	StateFailed      = "failed"
	StateCancelled   = "cancelled"
)

// IsTerminal reports whether a state ends the life of a wanted item.
func IsTerminal(state string) bool {
	return state == StateReady || state == StateFailed || state == StateCancelled
}

// IsActive reports whether a state is one of the pipeline stages.
func IsActive(state string) bool {
	switch state {
	case StateResolving, StateSearching, StateDownloading, StateVerifying, StateTagging, StateImporting:
		return true
	default:
		return false
	}
}

// Input creates a wanted item. Either SourceURL or Title must be present.
type Input struct {
	SourceURL string `json:"source_url"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Album     string `json:"album"`
	// AlbumArtist is whose record it is; Artist when empty.
	AlbumArtist               string `json:"album_artist"`
	DurationMs                int64  `json:"duration_ms"`
	MusicBrainzRecordingID    string `json:"musicbrainz_recording_id"`
	MusicBrainzReleaseID      string `json:"musicbrainz_release_id"`
	MusicBrainzReleaseGroupID string `json:"musicbrainz_release_group_id"`
	MusicBrainzArtistID       string `json:"musicbrainz_artist_id"`
	// CoverURL and Year come from the catalogue the song was asked for from.
	CoverURL string `json:"cover_url"`
	Year     string `json:"year"`
}

// Wanted is one requested track and its current state. It is both the wanted
// item and the job that carries it through the pipeline.
type Wanted struct {
	ID                        string  `json:"id"`
	SourceURL                 string  `json:"source_url,omitempty"`
	Title                     string  `json:"title"`
	Artist                    string  `json:"artist"`
	Album                     string  `json:"album,omitempty"`
	AlbumArtist               string  `json:"album_artist,omitempty"`
	DurationMs                int64   `json:"duration_ms"`
	State                     string  `json:"state"`
	Progress                  float64 `json:"progress"`
	Error                     string  `json:"error,omitempty"`
	TrackID                   string  `json:"track_id,omitempty"`
	Attempts                  int     `json:"attempts"`
	NextAttemptAt             *int64  `json:"next_attempt_at,omitempty"`
	ToolVersions              string  `json:"tool_versions,omitempty"`
	MusicBrainzRecordingID    string  `json:"musicbrainz_recording_id,omitempty"`
	MusicBrainzReleaseID      string  `json:"musicbrainz_release_id,omitempty"`
	MusicBrainzReleaseGroupID string  `json:"musicbrainz_release_group_id,omitempty"`
	MusicBrainzArtistID       string  `json:"musicbrainz_artist_id,omitempty"`
	ImportPending             bool    `json:"import_pending,omitempty"`
	// Source names where the audio comes from, once a result has been chosen.
	Source   string `json:"source,omitempty"`
	CoverURL string `json:"cover_url,omitempty"`
	Year     string `json:"year,omitempty"`
	// Codec, Bitrate and SizeBytes describe the file, once there is one.
	Codec     string `json:"codec,omitempty"`
	Bitrate   int    `json:"bitrate,omitempty"`
	SizeBytes int64  `json:"size_bytes,omitempty"`
	// DownloadedBytes, TotalBytes and Speed (bytes per second) are only sent
	// while the song is on its way; they are not stored.
	DownloadedBytes int64     `json:"downloaded_bytes,omitempty"`
	TotalBytes      int64     `json:"total_bytes,omitempty"`
	Speed           int64     `json:"speed,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Candidate is a provider result together with its explainable score.
type Candidate struct {
	ID             int64     `json:"id,omitempty"`
	Provider       string    `json:"provider"`
	ProviderID     string    `json:"provider_id,omitempty"`
	URL            string    `json:"url"`
	Title          string    `json:"title"`
	Artist         string    `json:"artist"`
	Album          string    `json:"album,omitempty"`
	Uploader       string    `json:"uploader,omitempty"`
	DurationMs     int64     `json:"duration_ms"`
	Score          float64   `json:"score"`
	Accepted       bool      `json:"accepted"`
	Reasons        []string  `json:"reasons"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	probeDirectMP3 bool      // A locally verified duration is still required before import.
}

// Event is an audit-trail entry for a wanted item.
type Event struct {
	Timing    *Timing   `json:"timing,omitempty"`
	ID        int64     `json:"id"`
	State     string    `json:"state"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// Detail is a wanted item with its candidate decisions and its state history.
type Detail struct {
	Wanted
	Candidates []Candidate `json:"candidates"`
	Events     []Event     `json:"events"`
}

// The kinds of Update.
const (
	UpdateWanted = "wanted"
	UpdateQueue  = "queue"
)

// Update is what SSE subscribers are told: a wanted item, or whether the queue
// is paused.
type Update struct {
	Type   string `json:"type"`
	Wanted Wanted `json:"wanted"`
	Paused bool   `json:"-"`
}
