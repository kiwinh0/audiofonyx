// Package library owns the music catalogue: folders, metadata scanning,
// browse/search queries, embedded artwork and audio streaming metadata.
package library

import (
	"errors"
	"time"
)

// Sentinel errors returned by the library store.
var (
	ErrNotFound        = errors.New("library: not found")
	ErrScanInProgress  = errors.New("library: scan already in progress")
	ErrFolderEmpty     = errors.New("library: folder is empty but has catalogued tracks")
	ErrInvalidInput    = errors.New("library: invalid input")
	ErrPlaylistChanged = errors.New("library: playlist entries changed")
)

const (
	UnknownArtist = "Unknown Artist"
	UnknownAlbum  = "Unknown Album"
)

// Artist is a track artist with counts over the active (non-missing) library.
type Artist struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	AlbumCount int    `json:"album_count"`
	TrackCount int    `json:"track_count"`
}

// Album is an album with its album artist and counts over active tracks.
type Album struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ArtistID    string `json:"artist_id"`
	Artist      string `json:"artist"`
	Year        string `json:"year"`
	TrackCount  int    `json:"track_count"`
	HasCover    bool   `json:"has_cover"`
	Compilation bool   `json:"is_compilation"`
	CreatedAt   string `json:"created_at,omitempty"`
	DurationMs  int64  `json:"duration_ms"`
	Genre       string `json:"genre,omitempty"`
}

// AlbumDetail is an album with its tracks in playing order.
type AlbumDetail struct {
	Album
	Tracks []Track `json:"tracks"`
}

// Track is a playable song. FilePath is intentionally never serialized.
type Track struct {
	MediaKind    string `json:"media_kind"`
	PodcastID    string `json:"podcast_id,omitempty"`
	EpisodeID    string `json:"episode_id,omitempty"`
	PodcastTitle string `json:"podcast_title,omitempty"`
	ID           string `json:"id"`
	Title        string `json:"title"`
	ArtistID     string `json:"artist_id"`
	Artist       string `json:"artist"`
	AlbumID      string `json:"album_id"`
	Album        string `json:"album"`
	TrackNumber  int    `json:"track_number"`
	DiscNumber   int    `json:"disc_number"`
	Year         string `json:"year"`
	Genre        string `json:"genre"`
	DurationMs   int64  `json:"duration_ms"`
	Codec        string `json:"codec"`
	Bitrate      int    `json:"bitrate"`
	SampleRate   int    `json:"sample_rate"`
	Channels     int    `json:"channels"`
	HasCover     bool   `json:"has_cover"`
	FilePath     string `json:"-"`
	Fingerprint  string `json:"fingerprint,omitempty"`
	AddedAt      string `json:"added_at,omitempty"`
}

// Stats are the active library totals shown on the dashboard.
type Stats struct {
	Tracks  int `json:"tracks"`
	Albums  int `json:"albums"`
	Artists int `json:"artists"`
}

// SearchResults groups the three catalogue search result types.
type SearchResults struct {
	Query                   string     `json:"query"`
	Artists                 []Artist   `json:"artists"`
	Albums                  []Album    `json:"albums"`
	Tracks                  []Track    `json:"tracks"`
	Playlists               []Playlist `json:"playlists"`
	MusicBrainzRecordingIDs []string   `json:"musicbrainz_recording_ids,omitempty"`
}

// Playlist is the summary of a named collection of tracks.
type Playlist struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TrackCount  int       `json:"track_count"`
	DurationMs  int64     `json:"duration_ms"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// CoverTrackIDs names up to four tracks, each from a different album, whose
	// covers stand for the playlist. Only the playlist listing fills it in.
	CoverTrackIDs []string `json:"cover_track_ids,omitempty"`
}

// PlaylistEntry is one ordered occurrence of a track in a playlist. Duplicate
// tracks are allowed and have distinct EntryID values.
type PlaylistEntry struct {
	EntryID int64 `json:"entry_id"`
	Track   Track `json:"track"`
}

// PlaylistDetail is a playlist with its ordered entries.
type PlaylistDetail struct {
	Playlist
	Entries []PlaylistEntry `json:"entries"`
}

// Starred groups the items the user marked as favorites.
type Starred struct {
	Tracks  []Track  `json:"tracks"`
	Albums  []Album  `json:"albums"`
	Artists []Artist `json:"artists"`
}

// HistoryEntry is one recorded listen of a track.
type HistoryEntry struct {
	ID       int64     `json:"id"`
	Track    Track     `json:"track"`
	PlayedAt time.Time `json:"played_at"`
}
