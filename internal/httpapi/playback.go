package httpapi

import (
	"errors"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/playback"
)

func (a *api) playbackUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return user, false
	}
	if a.db == nil {
		writeError(w, http.StatusServiceUnavailable, "playback_unavailable", "El estado de reproducción no está disponible.")
		return user, false
	}
	w.Header().Set("Cache-Control", "no-store")
	return user, true
}

func (a *api) writePlaybackError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, playback.ErrConflict):
		writeError(w, http.StatusConflict, "playback_conflict", "El estado de reproducción ha cambiado.")
	case errors.Is(err, playback.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid_playback", "El estado de reproducción no es válido.")
	case errors.Is(err, playback.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "El episodio no existe.")
	default:
		a.internalError(w, r, "store personal playback", err)
	}
}

func (a *api) playbackState(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	state, err := playback.ReadState(r.Context(), a.db, user.ID, r.URL.Query().Get("device_id"))
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (a *api) playbackNowPlaying(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	var request playback.NowPlayingUpdate
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	state, err := playback.UpdateNowPlaying(r.Context(), a.db, user.ID, request)
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK bool `json:"ok"`
		playback.State
	}{true, state})
}

func (a *api) playbackQueue(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	var request struct {
		AccountID  *string `json:"account_id"`
		InstanceID *string `json:"instance_id"`
		playback.QueueUpdate
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	save := playback.UpdateQueue
	if request.AccountID != nil || request.InstanceID != nil {
		if request.AccountID == nil || request.InstanceID == nil {
			writeError(w, http.StatusBadRequest, "invalid_playback", "publish requires account and instance identity")
			return
		}
		if *request.AccountID != user.ID || a.instanceID == "" || *request.InstanceID != a.instanceID {
			writeError(w, http.StatusForbidden, "playback_publish_scope_mismatch", "playback queue belongs to another account or instance")
			return
		}
		save = playback.PublishQueue
	}
	state, err := save(r.Context(), a.db, user.ID, request.QueueUpdate)
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK bool `json:"ok"`
		playback.State
	}{true, state})
}

func (a *api) playbackDevices(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	devices, err := playback.ListDevices(r.Context(), a.db, user.ID)
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "copy_supported": true, "instance_guarded": a.instanceID != "", "publish_guarded": a.instanceID != ""})
}

func (a *api) playbackCopyDevice(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	var request struct {
		AccountID  string  `json:"account_id"`
		InstanceID *string `json:"instance_id"`
		playback.DeviceCopy
	}
	if err := decodeJSON(w, r, &request); err != nil || request.AccountID == "" {
		writeError(w, http.StatusBadRequest, "invalid_playback", "invalid playback copy request")
		return
	}
	if request.AccountID != user.ID {
		writeError(w, http.StatusForbidden, "playback_account_mismatch", "playback copy belongs to another account")
		return
	}
	if request.InstanceID != nil && (a.instanceID == "" || *request.InstanceID != a.instanceID) {
		writeError(w, http.StatusForbidden, "playback_instance_mismatch", "playback copy belongs to another instance")
		return
	}
	state, err := playback.CopyDevice(r.Context(), a.db, user.ID, request.DeviceCopy)
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (a *api) podcastProgressList(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	rows, err := playback.ListEpisodes(r.Context(), a.db, user.ID)
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"progress": rows})
}

func (a *api) podcastProgressGet(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	row, err := playback.ReadEpisode(r.Context(), a.db, user.ID, r.PathValue("id"))
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *api) podcastProgressPut(w http.ResponseWriter, r *http.Request) {
	user, ok := a.playbackUser(w, r)
	if !ok {
		return
	}
	var request playback.EpisodeUpdate
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	row, err := playback.UpdateEpisode(r.Context(), a.db, user.ID, r.PathValue("id"), request)
	if err != nil {
		a.writePlaybackError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, row)
}
