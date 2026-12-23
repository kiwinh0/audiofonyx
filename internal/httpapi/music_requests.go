package httpapi

import (
	"errors"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/auth"
)

func (a *api) musicRequests(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	if r.Method == http.MethodPost {
		var input acquisition.Input
		if err := decodeJSON(w, r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_json", "envía los datos de la canción")
			return
		}
		item, err := a.acquisitions.CreateMusicRequest(r.Context(), actor.ID, input)
		if err != nil {
			a.musicRequestError(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	query := r.URL.Query()
	items, err := a.acquisitions.MusicRequests(r.Context(), actor.ID, query.Get("mine") == "1", parseLimit(query.Get("limit"), 100, 500))
	if err != nil {
		a.musicRequestError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": items})
}

func (a *api) musicRequestReview(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	if actor.Role != auth.RoleAdmin {
		writeError(w, http.StatusForbidden, "forbidden", "solo un administrador puede revisar peticiones")
		return
	}
	var input struct {
		Decision string `json:"decision"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "elige aprobar o rechazar la petición")
		return
	}
	item, err := a.acquisitions.ReviewMusicRequest(r.Context(), actor.ID, r.PathValue("id"), input.Decision)
	if err != nil {
		a.musicRequestError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (a *api) musicRequestError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, acquisition.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", "revisa los datos de la canción o la decisión de revisión")
	case errors.Is(err, acquisition.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "no se encontró la petición")
	case errors.Is(err, acquisition.ErrRequestReviewed):
		writeError(w, http.StatusConflict, "request_already_reviewed", "esta petición ya se ha revisado")
	case errors.Is(err, acquisition.ErrRequestPermission):
		writeError(w, http.StatusForbidden, "forbidden", "tu usuario no tiene permiso para esta acción")
	default:
		a.internalError(w, r, "music request", err)
	}
}
