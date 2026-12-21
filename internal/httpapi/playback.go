package httpapi

import "net/http"

func (a *api) playbackNowPlaying(w http.ResponseWriter, r *http.Request) {
	if a.playback == nil {
		writeError(w, http.StatusServiceUnavailable, "playback_unavailable", "El estado de reproducción no está disponible.")
		return
	}
	var request struct {
		TrackID string `json:"track_id"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	a.playback.SetNowPlaying(request.TrackID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *api) playbackQueue(w http.ResponseWriter, r *http.Request) {
	if a.playback == nil {
		writeError(w, http.StatusServiceUnavailable, "playback_unavailable", "El estado de reproducción no está disponible.")
		return
	}
	var request struct {
		TrackIDs  []string `json:"track_ids"`
		CurrentID string   `json:"current_id"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	a.playback.SetQueue(request.TrackIDs, request.CurrentID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
