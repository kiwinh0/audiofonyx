package subsonic

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/playback"
)

func (h *Handler) ownerName(r *http.Request) string {
	if name := identityFor(r).username; name != "" {
		return name
	}
	return "audiofonyx"
}

func ownerFor(r *http.Request) library.FavoriteOwner {
	if identity := identityFor(r); identity.userID != "" {
		return library.NativeFavoriteOwner(identity.userID)
	}
	return library.SubsonicFavoriteOwner()
}

func subsonicTime(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05.000Z")
}

func playlistSummary(playlist library.Playlist, owner string) map[string]any {
	return map[string]any{
		"id":        playlist.ID,
		"name":      playlist.Name,
		"comment":   playlist.Description,
		"owner":     owner,
		"public":    false,
		"songCount": playlist.TrackCount,
		"duration":  int(playlist.DurationMs / 1000),
		"created":   subsonicTime(playlist.CreatedAt),
		"changed":   subsonicTime(playlist.UpdatedAt),
	}
}

func playlistDetailPayload(detail library.PlaylistDetail, owner string) map[string]any {
	body := playlistSummary(detail.Playlist, owner)
	entries := make([]map[string]any, 0, len(detail.Entries))
	for _, entry := range detail.Entries {
		entries = append(entries, child(entry.Track))
	}
	body["entry"] = entries
	return body
}

func (h *Handler) getPlaylists(w http.ResponseWriter, r *http.Request) {
	playlists, err := h.library.Playlists(r.Context(), ownerFor(r))
	if err != nil {
		h.fail(w, 0, "Could not list playlists")
		return
	}
	owner := h.ownerName(r)
	items := make([]map[string]any, 0, len(playlists))
	for _, playlist := range playlists {
		items = append(items, playlistSummary(playlist, owner))
	}
	h.ok(w, map[string]any{"playlists": map[string]any{"playlist": items}})
}

func (h *Handler) getPlaylist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	detail, err := h.library.Playlist(r.Context(), ownerFor(r), id)
	if errors.Is(err, library.ErrNotFound) {
		h.fail(w, 70, "Playlist not found")
		return
	}
	if err != nil {
		h.fail(w, 0, "Could not read the playlist")
		return
	}
	h.ok(w, map[string]any{"playlist": playlistDetailPayload(detail, h.ownerName(r))})
}

func (h *Handler) createPlaylist(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	songIDs := query["songId"]
	playlistID := query.Get("playlistId")
	if playlistID != "" {
		detail, err := h.library.ReplacePlaylistTracks(r.Context(), ownerFor(r), playlistID, songIDs)
		if err != nil {
			h.failPlaylistError(w, err)
			return
		}
		h.ok(w, map[string]any{"playlist": playlistDetailPayload(detail, h.ownerName(r))})
		return
	}
	name := strings.TrimSpace(query.Get("name"))
	if name == "" {
		h.fail(w, 10, "Required parameter is missing: name")
		return
	}
	detail, err := h.library.CreatePlaylist(r.Context(), ownerFor(r), name, "", songIDs)
	if err != nil {
		h.failPlaylistError(w, err)
		return
	}
	h.ok(w, map[string]any{"playlist": playlistDetailPayload(detail, h.ownerName(r))})
}

func (h *Handler) updatePlaylist(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	id := query.Get("playlistId")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: playlistId")
		return
	}
	detail, err := h.library.Playlist(r.Context(), ownerFor(r), id)
	if err != nil {
		h.failPlaylistError(w, err)
		return
	}
	name := detail.Name
	if query.Has("name") {
		name = query.Get("name")
	}
	description := detail.Description
	if query.Has("comment") {
		description = query.Get("comment")
	}
	if err := h.library.UpdatePlaylist(r.Context(), ownerFor(r), id, name, description); err != nil {
		h.failPlaylistError(w, err)
		return
	}
	if additions := query["songIdToAdd"]; len(additions) > 0 {
		if _, err := h.library.AddPlaylistTracks(r.Context(), ownerFor(r), id, additions); err != nil {
			h.failPlaylistError(w, err)
			return
		}
	}
	removeIndexes := make([]int, 0, len(query["songIndexToRemove"]))
	for _, raw := range query["songIndexToRemove"] {
		index, err := strconv.Atoi(raw)
		if err == nil && index >= 0 && index < len(detail.Entries) {
			removeIndexes = append(removeIndexes, index)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(removeIndexes)))
	for _, index := range removeIndexes {
		if err := h.library.RemovePlaylistEntry(r.Context(), ownerFor(r), id, detail.Entries[index].EntryID); err != nil {
			h.failPlaylistError(w, err)
			return
		}
	}
	h.ok(w, nil)
}

func (h *Handler) deletePlaylist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	if err := h.library.DeletePlaylist(r.Context(), ownerFor(r), id); err != nil {
		h.failPlaylistError(w, err)
		return
	}
	h.ok(w, nil)
}

func (h *Handler) failPlaylistError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, library.ErrNotFound):
		h.fail(w, 70, "Playlist or track not found")
	case errors.Is(err, library.ErrInvalidInput):
		h.fail(w, 10, "Invalid playlist parameters")
	default:
		h.fail(w, 0, "Could not update the playlist")
	}
}

func (h *Handler) setStarred(w http.ResponseWriter, r *http.Request, starred bool) {
	query := r.URL.Query()
	type item struct{ kind, id string }
	items := make([]item, 0, len(query["id"])+len(query["albumId"])+len(query["artistId"]))
	for _, id := range query["id"] {
		items = append(items, item{"track", id})
	}
	for _, id := range query["albumId"] {
		items = append(items, item{"album", id})
	}
	for _, id := range query["artistId"] {
		items = append(items, item{"artist", id})
	}
	if len(items) == 0 {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	for _, entry := range items {
		if err := h.library.SetStarred(r.Context(), ownerFor(r), entry.kind, entry.id, starred); err != nil {
			switch {
			case errors.Is(err, library.ErrNotFound):
				h.fail(w, 70, "Item not found")
			case errors.Is(err, library.ErrInvalidInput):
				h.fail(w, 10, "Invalid star parameters")
			default:
				h.fail(w, 0, "Could not update starred items")
			}
			return
		}
	}
	h.ok(w, nil)
}

func (h *Handler) getStarred(w http.ResponseWriter, r *http.Request, key string) {
	starred, err := h.library.Starred(r.Context(), ownerFor(r))
	if err != nil {
		h.fail(w, 0, "Could not read starred items")
		return
	}
	artists := make([]map[string]any, 0, len(starred.Artists))
	for _, artist := range starred.Artists {
		artists = append(artists, map[string]any{
			"id": artist.ID, "name": artist.Name, "albumCount": artist.AlbumCount,
		})
	}
	albums := make([]map[string]any, 0, len(starred.Albums))
	for _, album := range starred.Albums {
		albums = append(albums, albumID3(album))
	}
	songs := make([]map[string]any, 0, len(starred.Tracks))
	for _, track := range starred.Tracks {
		songs = append(songs, child(track))
	}
	h.ok(w, map[string]any{key: map[string]any{
		"artist": artists, "album": albums, "song": songs,
	}})
}

func (h *Handler) scrobble(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	ids := query["id"]
	if len(ids) == 0 {
		h.fail(w, 10, "Required parameter is missing: id")
		return
	}
	submission := true
	if raw, present := query["submission"]; present {
		if len(raw) != 1 {
			h.fail(w, 10, "Invalid submission parameter")
			return
		}
		value, err := strconv.ParseBool(raw[0])
		if err != nil {
			h.fail(w, 10, "Invalid submission parameter")
			return
		}
		submission = value
	}
	if !submission {
		if id := identityFor(r); id.userID != "" {
			if _, err := playback.UpdateNowPlaying(r.Context(), h.credentials.db, id.userID,
				playback.NowPlayingUpdate{DeviceID: "subsonic-" + id.deviceID, TrackID: ids[0]}); err != nil {
				h.fail(w, 0, "Could not record now playing")
				return
			}
		}
		h.ok(w, nil)
		return
	}
	playedAt := time.Now().UTC()
	if raw := query.Get("time"); raw != "" {
		if mills, err := strconv.ParseInt(raw, 10, 64); err == nil && mills > 0 {
			playedAt = time.UnixMilli(mills).UTC()
		}
	}
	for _, id := range ids {
		if err := h.library.RecordListen(r.Context(), ownerFor(r), id, playedAt); err != nil {
			if errors.Is(err, library.ErrNotFound) {
				h.fail(w, 70, "Song not found")
			} else {
				h.fail(w, 0, "Could not record the scrobble")
			}
			return
		}
	}
	h.ok(w, nil)
}
