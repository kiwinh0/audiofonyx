package subsonic

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/lyrics"
	"github.com/kiwinho/audiofonyx/internal/podcast"
)

type podcastReader interface {
	ListPodcasts(context.Context) ([]podcast.Podcast, error)
	Episodes(context.Context, string) ([]podcast.Episode, error)
}

type lyricsReader interface {
	Fetch(context.Context, string, string, string, int64) (lyrics.Lyrics, error)
}

// SetReadOnlyMedia attaches the stores before the handler begins serving.
func (h *Handler) SetReadOnlyMedia(podcasts podcastReader, lyrics lyricsReader) {
	h.podcasts, h.lyrics = podcasts, lyrics
}

func (h *Handler) getPodcasts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	include := true
	if raw := query.Get("includeEpisodes"); raw != "" {
		var err error
		include, err = strconv.ParseBool(raw)
		if err != nil {
			h.fail(w, 0, "Invalid includeEpisodes")
			return
		}
	}
	channels := []map[string]any{}
	if h.podcasts != nil {
		subscriptions, err := h.podcasts.ListPodcasts(r.Context())
		if err != nil {
			h.fail(w, 0, "Could not read podcast subscriptions")
			return
		}
		for _, sub := range subscriptions {
			if id := query.Get("id"); id != "" && sub.ID != id {
				continue
			}
			channel := map[string]any{
				"id": sub.ID, "url": sub.FeedURL, "title": sub.Title,
				"description": sub.Description, "status": "completed",
			}
			if sub.ImageURL != "" {
				channel["originalImageUrl"] = sub.ImageURL
			}
			if sub.LastError != "" {
				channel["status"] = "error"
			}
			if include {
				episodes, err := h.podcasts.Episodes(r.Context(), sub.ID)
				if err != nil {
					h.fail(w, 0, "Could not read podcast episodes")
					return
				}
				channel["episode"] = h.episodePayloads(r.Context(), episodes, map[string]podcast.Podcast{sub.ID: sub})
			}
			channels = append(channels, channel)
		}
	}
	if len(channels) == 0 && query.Get("id") != "" {
		h.fail(w, 70, "Podcast channel not found")
		return
	}
	h.ok(w, map[string]any{"podcasts": map[string]any{"channel": channels}})
}

func (h *Handler) getNewestPodcasts(w http.ResponseWriter, r *http.Request) {
	episodes := []podcast.Episode{}
	channels := map[string]podcast.Podcast{}
	if h.podcasts != nil {
		subscriptions, err := h.podcasts.ListPodcasts(r.Context())
		if err != nil {
			h.fail(w, 0, "Could not read podcast subscriptions")
			return
		}
		for _, sub := range subscriptions {
			channels[sub.ID] = sub
			items, err := h.podcasts.Episodes(r.Context(), sub.ID)
			if err != nil {
				h.fail(w, 0, "Could not read podcast episodes")
				return
			}
			episodes = append(episodes, items...)
		}
	}
	slices.SortFunc(episodes, func(a, b podcast.Episode) int {
		ap, bp := a.CreatedAt, b.CreatedAt
		if a.PublishedAt != nil {
			ap = *a.PublishedAt
		}
		if b.PublishedAt != nil {
			bp = *b.PublishedAt
		}
		if order := bp.Compare(ap); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	count := clamp(queryInt(r.URL.Query().Get("count"), 20), 0, 500)
	payload := h.episodePayloads(r.Context(), episodes[:min(count, len(episodes))], channels)
	h.ok(w, map[string]any{"newestPodcasts": map[string]any{"episode": payload}})
}

func (h *Handler) episodePayloads(ctx context.Context, episodes []podcast.Episode, channels map[string]podcast.Podcast) []map[string]any {
	items := make([]map[string]any, 0, len(episodes))
	for _, episode := range episodes {
		status := "new"
		payload := map[string]any{}
		switch episode.State {
		case podcast.StateDownloading, podcast.StateImporting:
			status = "downloading"
		case podcast.StateFailed:
			status = "error"
		case podcast.StateReady:
			if track, err := h.library.Track(ctx, episode.TrackID); err == nil {
				payload = child(track)
				payload["streamId"] = track.ID
				status = "completed"
			} else {
				status = "error"
			}
		}
		channel := channels[episode.PodcastID]
		payload["id"], payload["channelId"] = episode.ID, episode.PodcastID
		payload["parent"], payload["isDir"] = episode.PodcastID, false
		payload["title"], payload["description"] = episode.Title, episode.Description
		payload["album"], payload["artist"] = channel.Title, channel.Author
		payload["type"], payload["mediaType"] = "podcast", "podcast"
		payload["status"] = status
		if episode.DurationMs > 0 {
			payload["duration"] = (episode.DurationMs + 500) / 1000
		}
		if episode.PublishedAt != nil {
			payload["publishDate"] = subsonicTime(*episode.PublishedAt)
		}
		items = append(items, payload)
	}
	return items
}

func (h *Handler) getLyricsBySongID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	track, err := h.library.Track(r.Context(), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Song not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the song")
		return
	}
	override, found, err := h.library.LyricsOverride(r.Context(), id)
	if err != nil {
		h.fail(w, 0, "Could not read lyrics")
		return
	}
	plain, synced := override.Plain, override.Synced
	if !found && h.lyrics != nil {
		result, err := h.lyrics.Fetch(r.Context(), track.Title, track.Artist, track.Album, track.DurationMs)
		if err != nil {
			h.fail(w, 0, "Could not retrieve lyrics")
			return
		}
		plain, synced = result.Plain, result.Synced
	}
	lines, timed := lyricsLines(plain, synced)
	structured := []map[string]any{}
	if len(lines) != 0 {
		structured = append(structured, map[string]any{
			"displayArtist": track.Artist, "displayTitle": track.Title,
			"lang": "und", "synced": timed, "line": lines,
		})
	}
	h.ok(w, map[string]any{"lyricsList": map[string]any{"structuredLyrics": structured}})
}

var lrcTime = regexp.MustCompile(`^\[(\d{1,4}):(\d{2})(?:[.:](\d{1,3}))?\]`)
var lrcOffset = regexp.MustCompile(`^\[offset:([+-]?\d{1,7})\]$`)

func lyricsLines(plain, synced string) ([]map[string]any, bool) {
	lines := []map[string]any{}
	offsetMs := int64(0)
	for _, raw := range strings.Split(synced, "\n") {
		if match := lrcOffset.FindStringSubmatch(strings.TrimSpace(raw)); match != nil {
			offsetMs, _ = strconv.ParseInt(match[1], 10, 64)
		}
	}
	for _, raw := range strings.Split(synced, "\n") {
		value := strings.TrimSpace(raw)
		var times []int64
		for {
			match := lrcTime.FindStringSubmatch(value)
			if match == nil {
				break
			}
			value = value[len(match[0]):]
			minutes, _ := strconv.ParseInt(match[1], 10, 64)
			seconds, _ := strconv.ParseInt(match[2], 10, 64)
			fraction, _ := strconv.ParseInt((match[3] + "000")[:3], 10, 64)
			if seconds < 60 {
				times = append(times, max(0, minutes*60000+seconds*1000+fraction+offsetMs))
			}
		}
		for _, ms := range times {
			lines = append(lines, map[string]any{"start": ms, "value": strings.TrimSpace(value)})
		}
	}
	if len(lines) != 0 {
		slices.SortStableFunc(lines, func(a, b map[string]any) int { return int(a["start"].(int64) - b["start"].(int64)) })
		return lines, true
	}
	for _, value := range strings.Split(strings.TrimSpace(plain), "\n") {
		if value = strings.TrimSuffix(value, "\r"); value != "" {
			lines = append(lines, map[string]any{"value": value})
		}
	}
	return lines, false
}
