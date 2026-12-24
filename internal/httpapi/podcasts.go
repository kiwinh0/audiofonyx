package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/podcast"
)

type podcastCreateRequest struct {
	FeedURL string `json:"feed_url"`
}

type podcastAutoDownloadRequest struct {
	Enabled bool `json:"enabled"`
}

func (a *api) podcastList(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("inicio") == "1" {
		// The API asks for a session before this. Should it ever not, no
		// playable episode goes out in the optional Home view.
		user, ok := currentUser(r)
		if !ok {
			writeJSON(w, http.StatusOK, podcast.HomePreview{
				Podcasts: []podcast.Podcast{}, ReadyEpisodes: map[string]podcast.HomeEpisode{},
				NewEpisodes: []podcast.HomeEpisode{},
			})
			return
		}
		preview, err := a.podcasts.HomePreview(r.Context(), user.ID)
		if err != nil {
			a.internalError(w, r, "list home podcasts", err)
			return
		}
		writeJSON(w, http.StatusOK, preview)
		return
	}
	podcasts, err := a.podcasts.ListPodcasts(r.Context())
	if err != nil {
		a.internalError(w, r, "list podcasts", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"podcasts": podcasts})
}

func (a *api) podcastSearch(w http.ResponseWriter, r *http.Request) {
	if a.podcastSearcher == nil {
		writeError(w, http.StatusServiceUnavailable, "search_unavailable", "La búsqueda de podcasts no está disponible.")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "invalid_input", "q is required")
		return
	}
	results, err := a.podcastSearcher.Search(r.Context(), query, 20)
	if errors.Is(err, podcast.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_input", "q is required")
		return
	}
	if err != nil {
		a.internalError(w, r, "search podcasts", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func (a *api) podcastCreate(w http.ResponseWriter, r *http.Request) {
	var request podcastCreateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	request.FeedURL = strings.TrimSpace(request.FeedURL)
	if request.FeedURL == "" {
		writeError(w, http.StatusBadRequest, "invalid_input", "feed_url is required")
		return
	}
	detail, err := a.podcasts.AddSubscription(r.Context(), request.FeedURL)
	if err != nil {
		if writePodcastError(w, err) {
			return
		}
		a.internalError(w, r, "subscribe podcast", err)
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

func (a *api) podcastDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := a.podcasts.GetPodcast(r.Context(), r.PathValue("id"))
	if err != nil {
		if writePodcastError(w, err) {
			return
		}
		a.internalError(w, r, "get podcast", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (a *api) podcastRefresh(w http.ResponseWriter, r *http.Request) {
	detail, err := a.podcasts.RefreshPodcast(r.Context(), r.PathValue("id"))
	if err != nil {
		if writePodcastError(w, err) {
			return
		}
		a.internalError(w, r, "refresh podcast", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (a *api) podcastSetAutoDownload(w http.ResponseWriter, r *http.Request) {
	var request podcastAutoDownloadRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	detail, err := a.podcasts.SetAutoDownload(r.Context(), r.PathValue("id"), request.Enabled)
	if err != nil {
		if writePodcastError(w, err) {
			return
		}
		a.internalError(w, r, "set podcast auto download", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (a *api) podcastDelete(w http.ResponseWriter, r *http.Request) {
	err := a.podcasts.RemoveSubscription(r.Context(), r.PathValue("id"))
	if errors.Is(err, podcast.ErrInvalidState) {
		writeError(w, http.StatusConflict, "downloads_active",
			"hay episodios en cola o descargándose; espera a que terminen para eliminar la suscripción")
		return
	}
	if err != nil {
		if writePodcastError(w, err) {
			return
		}
		a.internalError(w, r, "delete podcast", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (a *api) podcastDownloadEpisode(w http.ResponseWriter, r *http.Request) {
	episode, err := a.podcasts.DownloadEpisode(r.Context(), r.PathValue("id"))
	if err != nil {
		if writePodcastError(w, err) {
			return
		}
		a.internalError(w, r, "queue podcast episode", err)
		return
	}
	writeJSON(w, http.StatusAccepted, episode)
}

func writePodcastError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, podcast.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "podcast o episodio no encontrado")
	case errors.Is(err, podcast.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", "la URL del feed debe ser http o https")
	case errors.Is(err, podcast.ErrAlreadyExists):
		writeError(w, http.StatusConflict, "already_subscribed", "este feed ya está suscrito")
	case errors.Is(err, podcast.ErrInvalidState):
		writeError(w, http.StatusConflict, "invalid_state", "el episodio no está en un estado descargable")
	case errors.Is(err, podcast.ErrFeed):
		writeError(w, http.StatusBadGateway, "feed_error", err.Error())
	case errors.Is(err, podcast.ErrBlockedHost):
		writeError(w, http.StatusBadRequest, "blocked_host",
			"el feed o episodio apunta a una dirección local o privada no permitida")
	default:
		return false
	}
	return true
}
