package httpapi

import (
	"errors"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

type subsonicSettingsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *api) subsonicSettingsGet(w http.ResponseWriter, r *http.Request) {
	status, err := a.credentials.Status(r.Context())
	if err != nil {
		a.internalError(w, r, "read subsonic settings", err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *api) subsonicSettingsPut(w http.ResponseWriter, r *http.Request) {
	var input subsonicSettingsRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := a.credentials.Set(r.Context(), input.Username, input.Password); err != nil {
		if errors.Is(err, subsonic.ErrInvalidCredentials) {
			writeError(w, http.StatusBadRequest, "invalid_credentials", "username and password are required")
			return
		}
		a.internalError(w, r, "save subsonic settings", err)
		return
	}
	status, err := a.credentials.Status(r.Context())
	if err != nil {
		a.internalError(w, r, "read subsonic settings", err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}
