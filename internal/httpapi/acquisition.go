package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
)

func (a *api) acquisitionCreate(w http.ResponseWriter, r *http.Request) {
	var input acquisition.Input
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	wanted, err := a.acquisitions.Enqueue(r.Context(), input)
	if errors.Is(err, acquisition.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if err != nil {
		a.internalError(w, r, "create wanted track", err)
		return
	}
	writeJSON(w, http.StatusCreated, wanted)
}

func (a *api) acquisitionList(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r.URL.Query().Get("limit"), 100, 500)
	list := a.acquisitions.List
	if r.URL.Query().Get("each") == "status" {
		list = a.acquisitions.ListByStatus
	}
	items, err := list(r.Context(), limit)
	if err != nil {
		a.internalError(w, r, "list wanted tracks", err)
		return
	}
	paused, err := a.acquisitions.Paused(r.Context())
	if err != nil {
		a.internalError(w, r, "read queue pause", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"wanted": items, "paused": paused})
}

// acquisitionQueue pauses or resumes the queue.
func (a *api) acquisitionQueue(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Paused *bool `json:"paused"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if input.Paused == nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "paused is required")
		return
	}
	if err := a.acquisitions.SetPaused(r.Context(), *input.Paused); err != nil {
		a.internalError(w, r, "pause queue", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"paused": *input.Paused})
}

func (a *api) acquisitionDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := a.acquisitions.Detail(r.Context(), r.PathValue("id"))
	if errors.Is(err, acquisition.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "wanted track not found")
		return
	}
	if err != nil {
		a.internalError(w, r, "get wanted track", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (a *api) acquisitionCancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := a.acquisitions.Cancel(r.Context(), id)
	if errors.Is(err, acquisition.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "wanted track not found")
		return
	}
	if errors.Is(err, acquisition.ErrImportPending) {
		writeError(w, http.StatusConflict, "import_pending", "La importación ya se está guardando en la biblioteca.")
		return
	}
	if errors.Is(err, acquisition.ErrInvalidState) {
		writeError(w, http.StatusConflict, "invalid_state", "this item cannot be cancelled in its current state")
		return
	}
	if err != nil {
		a.internalError(w, r, "cancel wanted track", err)
		return
	}
	wanted, err := a.acquisitions.Get(r.Context(), id)
	if err != nil {
		a.internalError(w, r, "read cancelled wanted track", err)
		return
	}
	writeJSON(w, http.StatusOK, wanted)
}

func (a *api) acquisitionRetry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := a.acquisitions.Retry(r.Context(), id)
	if errors.Is(err, acquisition.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "wanted track not found")
		return
	}
	if errors.Is(err, acquisition.ErrInvalidState) {
		writeError(w, http.StatusConflict, "invalid_state", "only failed or cancelled items can be retried")
		return
	}
	if err != nil {
		a.internalError(w, r, "retry wanted track", err)
		return
	}
	wanted, err := a.acquisitions.Get(r.Context(), id)
	if err != nil {
		a.internalError(w, r, "read retried wanted track", err)
		return
	}
	writeJSON(w, http.StatusOK, wanted)
}

func (a *api) acquisitionDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := a.acquisitions.Delete(r.Context(), id); errors.Is(err, acquisition.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "wanted track not found")
		return
	} else if errors.Is(err, acquisition.ErrInvalidState) {
		writeError(w, http.StatusConflict, "invalid_state", "solo se pueden borrar descargas terminadas; cancélala primero")
		return
	} else if err != nil {
		a.internalError(w, r, "delete wanted track", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (a *api) acquisitionClearHistory(w http.ResponseWriter, r *http.Request) {
	removed, err := a.acquisitions.ClearHistory(r.Context(), r.URL.Query().Get("state"))
	if errors.Is(err, acquisition.ErrInvalidState) {
		writeError(w, http.StatusBadRequest, "invalid_state", "only finished downloads can be cleared")
		return
	}
	if err != nil {
		a.internalError(w, r, "clear acquisition history", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": removed})
}

// acquisitionEvents is a Server-Sent Events stream of wanted item snapshots and
// of the pause of the queue.
// The UI loads the full list first and then applies these updates by id.
func (a *api) acquisitionEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming_unavailable", "streaming is not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	updates, unsubscribe := a.acquisitions.Subscribe()
	defer unsubscribe()
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	flusher.Flush()

	keepAlive := time.NewTicker(15 * time.Second)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-a.stopping:
			return
		case update, open := <-updates:
			if !open {
				return
			}
			var body any = update
			if update.Type == acquisition.UpdateQueue {
				body = map[string]any{"type": update.Type, "paused": update.Paused}
			}
			payload, err := json.Marshal(body)
			if err != nil {
				continue
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", update.Type, payload); err != nil {
				return
			}
			flusher.Flush()
		case <-keepAlive.C:
			if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
