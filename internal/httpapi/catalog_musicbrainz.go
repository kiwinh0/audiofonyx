package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/catalog"
)

func (a *api) musicBrainzClient(w http.ResponseWriter) (*catalog.MusicBrainz, bool) {
	if a.musicbrainz == nil {
		writeError(w, http.StatusServiceUnavailable, "catalog_unavailable",
			"El catálogo canónico no está disponible.")
		return nil, false
	}
	return a.musicbrainz, true
}

func (a *api) musicBrainzSearch(w http.ResponseWriter, r *http.Request) {
	client, ok := a.musicBrainzClient(w)
	if !ok {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := 25
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_input", "limit no es un número válido")
			return
		}
		limit = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	results, err := client.Search(ctx, query, limit)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (a *api) musicBrainzArtist(w http.ResponseWriter, r *http.Request) {
	client, ok := a.musicBrainzClient(w)
	if !ok {
		return
	}
	mbid := strings.TrimSpace(r.PathValue("mbid"))
	if mbid == "" {
		writeError(w, http.StatusBadRequest, "invalid_id", "El identificador del artista no es válido.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	artist, err := client.Artist(ctx, mbid)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	if r.URL.Query().Get("profile") == "1" {
		writeJSON(w, http.StatusOK, artist)
		return
	}
	groups, err := client.ArtistReleaseGroups(ctx, mbid)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, catalog.MBArtistDetail{MBArtist: artist, ReleaseGroups: groups})
}

func (a *api) musicBrainzReleaseGroup(w http.ResponseWriter, r *http.Request) {
	client, ok := a.musicBrainzClient(w)
	if !ok {
		return
	}
	mbid := strings.TrimSpace(r.PathValue("mbid"))
	if mbid == "" {
		writeError(w, http.StatusBadRequest, "invalid_id", "El identificador del lanzamiento no es válido.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	group, err := client.ReleaseGroup(ctx, mbid)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	releases, err := client.ReleaseGroupReleases(ctx, mbid)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, catalog.MBReleaseGroupDetail{MBReleaseGroup: group, Releases: releases})
}

func (a *api) musicBrainzRelease(w http.ResponseWriter, r *http.Request) {
	client, ok := a.musicBrainzClient(w)
	if !ok {
		return
	}
	mbid := strings.TrimSpace(r.PathValue("mbid"))
	if mbid == "" {
		writeError(w, http.StatusBadRequest, "invalid_id", "El identificador de la edición no es válido.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	release, err := client.Release(ctx, mbid)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, release)
}
