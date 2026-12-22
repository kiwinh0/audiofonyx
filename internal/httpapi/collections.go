package httpapi

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/library"
)

type playlistRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	TrackIDs    []string `json:"track_ids"`
}

type playlistAddRequest struct {
	TrackIDs []string `json:"track_ids"`
}

type playlistReplaceRequest struct {
	TrackIDs         []string `json:"track_ids"`
	ExpectedEntryIDs []int64  `json:"expected_entry_ids"`
}

func writePlaylistDetail(w http.ResponseWriter, status int, detail library.PlaylistDetail) {
	writeJSON(w, status, struct {
		library.PlaylistDetail
		GuardedReorder bool `json:"guarded_reorder"`
	}{PlaylistDetail: detail, GuardedReorder: true})
}

func (a *api) playlistList(w http.ResponseWriter, r *http.Request) {
	playlists, err := a.library.Playlists(r.Context(), nativeCollectionOwner(r))
	if err != nil {
		a.internalError(w, r, "list playlists", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"playlists": playlists})
}

func (a *api) playlistCreate(w http.ResponseWriter, r *http.Request) {
	var request playlistRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	detail, err := a.library.CreatePlaylist(r.Context(), nativeCollectionOwner(r), request.Name, request.Description, request.TrackIDs)
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "create playlist", err)
		return
	}
	writePlaylistDetail(w, http.StatusCreated, detail)
}

func (a *api) playlistDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := a.library.Playlist(r.Context(), nativeCollectionOwner(r), r.PathValue("id"))
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "get playlist", err)
		return
	}
	writePlaylistDetail(w, http.StatusOK, detail)
}

func (a *api) playlistUpdate(w http.ResponseWriter, r *http.Request) {
	var request playlistRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	id := r.PathValue("id")
	if err := a.library.UpdatePlaylist(r.Context(), nativeCollectionOwner(r), id, request.Name, request.Description); err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "update playlist", err)
		return
	}
	detail, err := a.library.Playlist(r.Context(), nativeCollectionOwner(r), id)
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "read updated playlist", err)
		return
	}
	writePlaylistDetail(w, http.StatusOK, detail)
}

func (a *api) playlistDelete(w http.ResponseWriter, r *http.Request) {
	if err := a.library.DeletePlaylist(r.Context(), nativeCollectionOwner(r), r.PathValue("id")); err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "delete playlist", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (a *api) playlistAddTracks(w http.ResponseWriter, r *http.Request) {
	var request playlistAddRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if len(request.TrackIDs) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_input", "track_ids is required")
		return
	}
	detail, err := a.library.AddPlaylistTracks(r.Context(), nativeCollectionOwner(r), r.PathValue("id"), request.TrackIDs)
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "add playlist tracks", err)
		return
	}
	writePlaylistDetail(w, http.StatusOK, detail)
}

// playlistReplaceTracks replaces the whole ordered entry list. This is what
// reordering uses; an empty list is allowed to clear the playlist.
func (a *api) playlistReplaceTracks(w http.ResponseWriter, r *http.Request) {
	var request playlistReplaceRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if request.TrackIDs == nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "track_ids is required")
		return
	}
	detail, err := a.library.ReplacePlaylistTracksIfCurrent(r.Context(), nativeCollectionOwner(r), r.PathValue("id"), request.TrackIDs, request.ExpectedEntryIDs)
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "replace playlist tracks", err)
		return
	}
	writePlaylistDetail(w, http.StatusOK, detail)
}

func (a *api) playlistRemoveEntry(w http.ResponseWriter, r *http.Request) {
	entryID, err := strconv.ParseInt(r.PathValue("entryID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "entryID must be a number")
		return
	}
	id := r.PathValue("id")
	if err := a.library.RemovePlaylistEntry(r.Context(), nativeCollectionOwner(r), id, entryID); err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "remove playlist entry", err)
		return
	}
	detail, err := a.library.Playlist(r.Context(), nativeCollectionOwner(r), id)
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "read playlist after removing entry", err)
		return
	}
	writePlaylistDetail(w, http.StatusOK, detail)
}

// playlistExport renders the playlist as an M3U file with absolute file paths.
func (a *api) playlistExport(w http.ResponseWriter, r *http.Request) {
	detail, err := a.library.Playlist(r.Context(), nativeCollectionOwner(r), r.PathValue("id"))
	if err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "read playlist for export", err)
		return
	}
	var builder strings.Builder
	builder.WriteString("#EXTM3U\n")
	for _, entry := range detail.Entries {
		track := entry.Track
		fmt.Fprintf(&builder, "#EXTINF:%d,%s - %s\n%s\n", track.DurationMs/1000, track.Artist, track.Title, track.FilePath)
	}
	name := strings.TrimSpace(detail.Name)
	if name == "" {
		name = "playlist"
	}
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return '-'
		}
		return r
	}, name)
	if disposition := mime.FormatMediaType("attachment", map[string]string{"filename": name + ".m3u"}); disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(builder.String()))
}

func (a *api) libraryStarred(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	owner := library.NativeFavoriteOwner(user.ID)
	starred, err := a.library.Starred(r.Context(), owner)
	if err != nil {
		a.internalError(w, r, "read starred items", err)
		return
	}
	writeJSON(w, http.StatusOK, starred)
}

func (a *api) librarySetStarred(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	owner := library.NativeFavoriteOwner(user.ID)
	starred := r.Method == http.MethodPut
	if err := a.library.SetStarred(r.Context(), owner, r.PathValue("kind"), r.PathValue("id"), starred); err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "set starred item", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"starred": starred})
}

func (a *api) libraryHistory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit := parseLimit(query.Get("limit"), 50, 500)
	history, err := a.library.HistoryPage(r.Context(), nativeCollectionOwner(r), limit, parseOffset(query.Get("offset")))
	if err != nil {
		a.internalError(w, r, "read listen history", err)
		return
	}
	response := map[string]any{"history": history, "qualified_events": true}
	if query.Has("limit") || query.Has("offset") {
		response["paginated"] = true
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *api) libraryClearHistory(w http.ResponseWriter, r *http.Request) {
	cleared, err := a.library.ClearHistory(r.Context(), nativeCollectionOwner(r))
	if err != nil {
		a.internalError(w, r, "clear listen history", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cleared": cleared})
}

func (a *api) libraryRecordQualifiedListen(w http.ResponseWriter, r *http.Request) {
	var request struct {
		AccountID  string  `json:"account_id"`
		InstanceID *string `json:"instance_id"`
		library.QualifiedListen
	}
	if err := decodeJSON(w, r, &request); err != nil || request.AccountID == "" {
		writeError(w, http.StatusBadRequest, "invalid_listen_event", "invalid listening event")
		return
	}
	user, ok := currentUser(r)
	if !ok || request.AccountID != user.ID {
		writeError(w, http.StatusForbidden, "listen_account_mismatch", "listening event belongs to another account")
		return
	}
	if request.InstanceID != nil && (a.instanceID == "" || *request.InstanceID != a.instanceID) {
		writeError(w, http.StatusForbidden, "listen_instance_mismatch", "listening event belongs to another instance")
		return
	}
	created, err := a.library.RecordQualifiedListen(r.Context(), user.ID, request.QualifiedListen, time.Now())
	switch {
	case errors.Is(err, library.ErrInvalidListenEvent):
		writeError(w, http.StatusBadRequest, "invalid_listen_event", "invalid listening event")
	case errors.Is(err, library.ErrListenThreshold):
		writeError(w, http.StatusUnprocessableEntity, "listen_threshold_not_met", "listening threshold not reached")
	case errors.Is(err, library.ErrListenConflict):
		writeError(w, http.StatusConflict, "listen_event_conflict", "listening event ID already used")
	case err != nil:
		if !writeCollectionError(w, err) {
			a.internalError(w, r, "record qualified listen", err)
		}
	default:
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		writeJSON(w, status, map[string]any{"recorded": true})
	}
}

func (a *api) libraryRecordListen(w http.ResponseWriter, r *http.Request) {
	if err := a.library.RecordListen(r.Context(), nativeCollectionOwner(r), r.PathValue("id"), time.Now().UTC()); err != nil {
		if writeCollectionError(w, err) {
			return
		}
		a.internalError(w, r, "record listen", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"recorded": true})
}

func writeCollectionError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "recurso no encontrado")
	case errors.Is(err, library.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", "entrada no válida")
	case errors.Is(err, library.ErrPlaylistChanged):
		writeError(w, http.StatusConflict, "playlist_changed", "la lista ha cambiado; recárgala antes de ordenar")
	default:
		return false
	}
	return true
}

func nativeCollectionOwner(r *http.Request) library.FavoriteOwner {
	user, _ := currentUser(r)
	return library.NativeFavoriteOwner(user.ID)
}
