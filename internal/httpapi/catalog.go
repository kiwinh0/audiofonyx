package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/catalog"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func (a *api) catalogClient(w http.ResponseWriter) (*catalog.Client, bool) {
	if a.catalog == nil {
		writeError(w, http.StatusServiceUnavailable, "catalog_unavailable",
			"El catálogo externo no está disponible.")
		return nil, false
	}
	return a.catalog, true
}

func writeCatalogError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, catalog.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "catalog_timeout",
			"El catálogo tardó demasiado en responder.")
	default:
		writeError(w, http.StatusBadGateway, "catalog_unavailable",
			"No se pudo consultar el catálogo externo.")
	}
}

func (a *api) catalogSearch(w http.ResponseWriter, r *http.Request) {
	client, ok := a.catalogClient(w)
	if !ok {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := 12
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_input", "limit no es un número válido")
			return
		}
		limit = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	results, err := client.Search(ctx, query, limit)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func parseCatalogID(w http.ResponseWriter, raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_id", "El identificador del catálogo no es válido.")
		return 0, false
	}
	return id, true
}

func (a *api) catalogArtist(w http.ResponseWriter, r *http.Request) {
	client, ok := a.catalogClient(w)
	if !ok {
		return
	}
	id, ok := parseCatalogID(w, r.PathValue("id"))
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if r.URL.Query().Get("profile") == "1" {
		artist, err := client.ArtistProfile(ctx, id)
		if err != nil {
			writeCatalogError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, artist)
		return
	}
	artist, err := client.Artist(ctx, id)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, artist)
}

func (a *api) catalogAlbum(w http.ResponseWriter, r *http.Request) {
	client, ok := a.catalogClient(w)
	if !ok {
		return
	}
	id, ok := parseCatalogID(w, r.PathValue("id"))
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	album, err := client.Album(ctx, id)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, album)
}

func (a *api) catalogDiscovery(w http.ResponseWriter, r *http.Request) {
	client, ok := a.catalogClient(w)
	if !ok {
		return
	}
	limit := 24
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_input", "limit no es un número válido")
			return
		}
		limit = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	discovery, err := client.Charts(ctx, limit)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	candidates := library.MembershipCandidates{}
	for _, track := range discovery.TopTracks {
		candidates.Tracks = append(candidates.Tracks, library.MembershipCandidate{ID: track.ID, Title: track.Title, Artist: track.Artist})
	}
	for _, album := range discovery.TopAlbums {
		candidates.Albums = append(candidates.Albums, library.MembershipCandidate{ID: album.ID, Title: album.Title, Artist: album.Artist})
	}
	for _, artist := range discovery.TopArtists {
		candidates.Artists = append(candidates.Artists, library.MembershipCandidate{ID: artist.ID, Artist: artist.Name})
	}
	payload := struct {
		catalog.Discovery
		LibraryMembership *library.Membership `json:"library_membership,omitempty"`
	}{Discovery: discovery}
	if a.library == nil {
		writeJSON(w, http.StatusOK, payload)
		return
	}
	localCtx, cancelLocal := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancelLocal()
	membership, err := a.library.MatchMembership(localCtx, candidates)
	if err != nil {
		a.logger.Warn("catalog discovery library membership", "error", err)
	} else {
		payload.LibraryMembership = &membership
	}
	writeJSON(w, http.StatusOK, payload)
}
