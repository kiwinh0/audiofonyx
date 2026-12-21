package httpapi

import (
	"errors"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/toolchain"
)

type toolVersionRequest struct {
	Version string `json:"version"`
}

type toolInstallRequest struct {
	Version  string `json:"version"`
	Activate bool   `json:"activate"`
}

func (a *api) toolsStatus(w http.ResponseWriter, r *http.Request) {
	status, err := a.toolchain.Status(r.Context())
	if err != nil {
		a.internalError(w, r, "read toolchain status", err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *api) toolsCheckUpdates(w http.ResponseWriter, r *http.Request) {
	status, err := a.toolchain.CheckUpdates(r.Context())
	if err != nil {
		if writeToolError(w, err) {
			return
		}
		a.internalError(w, r, "check tool updates", err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *api) toolsDoctor(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.toolchain.Doctor(r.Context()))
}

func (a *api) toolsAutoUpdateStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"enabled": a.toolchain.AutoUpdateEnabled(r.Context())})
}

func (a *api) toolsAutoUpdateSet(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := a.toolchain.SetAutoUpdate(r.Context(), request.Enabled); err != nil {
		a.internalError(w, r, "set tool auto-update", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": request.Enabled})
}

func (a *api) toolsInstall(w http.ResponseWriter, r *http.Request) {
	var request toolInstallRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	name := r.PathValue("name")
	installed, err := a.toolchain.Install(r.Context(), name, request.Version)
	if err != nil {
		if writeToolError(w, err) {
			return
		}
		a.internalError(w, r, "install tool", err)
		return
	}
	if request.Activate {
		if err := a.toolchain.Activate(r.Context(), name, installed.Version); err != nil {
			if writeToolError(w, err) {
				return
			}
			a.internalError(w, r, "activate installed tool", err)
			return
		}
	}
	a.writeToolsStatus(w, r)
}

func (a *api) toolsActivate(w http.ResponseWriter, r *http.Request) {
	var request toolVersionRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := a.toolchain.Activate(r.Context(), r.PathValue("name"), request.Version); err != nil {
		if writeToolError(w, err) {
			return
		}
		a.internalError(w, r, "activate tool", err)
		return
	}
	a.writeToolsStatus(w, r)
}

func (a *api) toolsPin(w http.ResponseWriter, r *http.Request) {
	var request toolVersionRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := a.toolchain.Pin(r.Context(), r.PathValue("name"), request.Version); err != nil {
		if writeToolError(w, err) {
			return
		}
		a.internalError(w, r, "pin tool", err)
		return
	}
	a.writeToolsStatus(w, r)
}

func (a *api) toolsUnpin(w http.ResponseWriter, r *http.Request) {
	if err := a.toolchain.Unpin(r.Context(), r.PathValue("name")); err != nil {
		if writeToolError(w, err) {
			return
		}
		a.internalError(w, r, "unpin tool", err)
		return
	}
	a.writeToolsStatus(w, r)
}

func (a *api) toolsRollback(w http.ResponseWriter, r *http.Request) {
	if err := a.toolchain.Rollback(r.Context(), r.PathValue("name")); err != nil {
		if writeToolError(w, err) {
			return
		}
		a.internalError(w, r, "rollback tool", err)
		return
	}
	a.writeToolsStatus(w, r)
}

func (a *api) writeToolsStatus(w http.ResponseWriter, r *http.Request) {
	status, err := a.toolchain.Status(r.Context())
	if err != nil {
		a.internalError(w, r, "read toolchain status", err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func writeToolError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, toolchain.ErrUnknownTool):
		writeError(w, http.StatusNotFound, "unknown_tool", "herramienta desconocida")
	case errors.Is(err, toolchain.ErrUnsupportedPlatform):
		writeError(w, http.StatusBadRequest, "unsupported_platform", "no hay binarios para esta plataforma")
	case errors.Is(err, toolchain.ErrNoAsset):
		writeError(w, http.StatusBadRequest, "no_asset", "la release no tiene un asset para esta plataforma")
	case errors.Is(err, toolchain.ErrVersionNotFound):
		writeError(w, http.StatusNotFound, "version_not_found", "versión no encontrada")
	case errors.Is(err, toolchain.ErrNotInstalled):
		writeError(w, http.StatusNotFound, "not_installed", "versión no instalada")
	case errors.Is(err, toolchain.ErrInvalidVersion):
		writeError(w, http.StatusBadRequest, "invalid_version", "versión no válida")
	case errors.Is(err, toolchain.ErrPinned):
		writeError(w, http.StatusConflict, "pinned", "la herramienta está fijada; quita el pin antes de cambiar de versión")
	case errors.Is(err, toolchain.ErrNoPrevious):
		writeError(w, http.StatusConflict, "no_previous", "no hay una versión anterior a la que volver")
	default:
		return false
	}
	return true
}
