package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
)

type remoteSearchResponse struct {
	Source     string                  `json:"source"`
	Query      string                  `json:"query"`
	Candidates []acquisition.Candidate `json:"candidates"`
}

func (a *api) searchRemote(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	source := strings.TrimSpace(r.URL.Query().Get("source"))
	if source == "" {
		source = "ytmusic"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	candidates, err := a.acquisitions.SearchRemote(ctx, source, q)
	if errors.Is(err, acquisition.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			writeError(w, http.StatusGatewayTimeout, "provider_search_timeout",
				"El proveedor tardó demasiado en responder. Inténtalo de nuevo.")
			return
		}
		writeError(w, http.StatusBadGateway, "provider_search_failed",
			"No se pudo buscar en el proveedor seleccionado.")
		return
	}
	if candidates == nil {
		candidates = []acquisition.Candidate{}
	}
	writeJSON(w, http.StatusOK, remoteSearchResponse{
		Source: source, Query: q, Candidates: candidates,
	})
}
