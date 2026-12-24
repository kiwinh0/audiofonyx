package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/updater"
)

// A page opened by an administrator asks for new versions again after this long.
const (
	updateMaxAge = 5 * time.Minute
	updateWait   = 2 * time.Second
)

func (a *api) updateStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !updateAdmin(w, r) {
		return
	}
	if a.updater == nil {
		writeJSON(w, http.StatusOK, updater.Result{Current: a.info.Version})
		return
	}
	a.updater.RefreshIfStale(updateMaxAge, updateWait)
	writeJSON(w, http.StatusOK, a.updater.Report())
}
func updateAdmin(w http.ResponseWriter, r *http.Request) bool {
	u, ok := currentUser(r)
	if !ok || u.Role != auth.RoleAdmin {
		writeError(w, http.StatusForbidden, "forbidden", "requiere administrador")
		return false
	}
	return true
}

// setUpdateBetas answers without a beta found before betas were turned off.
func (a *api) setUpdateBetas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !updateAdmin(w, r) {
		return
	}
	if a.updater == nil {
		writeError(w, http.StatusConflict, "updates_disabled", "actualizaciones no configuradas")
		return
	}
	var request struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeJSON(w, r, &request); err != nil || request.Enabled == nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "solicitud no válida")
		return
	}
	if err := a.updater.SetBetas(r.Context(), *request.Enabled); err != nil {
		a.internalError(w, r, "set beta updates", err)
		return
	}
	writeJSON(w, http.StatusOK, a.updater.Report())
}
func (a *api) checkUpdate(w http.ResponseWriter, r *http.Request) { a.runUpdate(w, r, false) }
func (a *api) stageUpdate(w http.ResponseWriter, r *http.Request) { a.runUpdate(w, r, true) }
func (a *api) runUpdate(w http.ResponseWriter, r *http.Request, stage bool) {
	w.Header().Set("Cache-Control", "no-store")
	if !updateAdmin(w, r) {
		return
	}
	if a.updater == nil {
		writeError(w, http.StatusConflict, "updates_disabled", "actualizaciones no configuradas")
		return
	}
	var out updater.Result
	var err error
	if stage {
		out, err = a.updater.Stage(r.Context())
	} else {
		out, err = a.updater.Check(r.Context())
	}
	switch {
	case err == nil, errors.Is(err, updater.ErrNotNew):
		if !stage {
			out = a.updater.Report()
		}
		writeJSON(w, http.StatusOK, out)
	case errors.Is(err, updater.ErrDisabled):
		writeError(w, http.StatusConflict, "updates_disabled", "actualizaciones no configuradas")
	case errors.Is(err, updater.ErrLauncherOutdated):
		writeError(w, http.StatusConflict, "updates_launcher_outdated", "hay que ejecutar el instalador una vez antes de esta versión")
	case errors.Is(err, updater.ErrStageUnavailable):
		writeError(w, http.StatusConflict, "updates_notice_only", "esta instalación solo comprueba versiones")
	case errors.Is(err, updater.ErrBusy):
		writeError(w, http.StatusConflict, "updates_busy", "ya hay una operación de actualización en marcha")
	case errors.Is(err, updater.ErrUntrusted):
		a.logger.Error("release not trusted", "error", err)
		writeError(w, http.StatusBadGateway, "updates_verification_failed", "no se pudo verificar la actualización oficial")
	default:
		a.logger.Warn("release not available", "download", stage, "error", err)
		writeError(w, http.StatusBadGateway, "updates_download_failed", "no se pudo descargar la actualización")
	}
}

func (a *api) requestUpdateApply(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !updateAdmin(w, r) {
		return
	}
	if a.updater == nil || !a.updater.Status().CanApply {
		writeError(w, http.StatusConflict, "updates_apply_unavailable", "la instalación no tiene un gestor de actualizaciones activo")
		return
	}
	var request struct {
		Version             string `json:"version"`
		AllowMigration      bool   `json:"allow_schema_migration"`
		AcknowledgeRecovery bool   `json:"acknowledge_recovery"`
		Password            string `json:"password"`
		TOTPCode            string `json:"totp_code"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "solicitud no válida")
		return
	}
	schedule := a.updater.ScheduleApply
	if request.AllowMigration {
		if !request.AcknowledgeRecovery || !a.updater.Status().CanMigrate {
			writeError(w, http.StatusConflict, "updates_migration_unavailable", "la migración no está habilitada o falta confirmar la recuperación")
			return
		}
		user, ok := a.browserDeviceUser(w, r)
		if !ok || !a.reauthenticateBrowser(w, r, user, request.Password, request.TOTPCode) {
			return
		}
		schedule = a.updater.ScheduleMigration
	}
	out, err := schedule(r.Context(), request.Version)
	switch {
	case err == nil:
		writeJSON(w, http.StatusAccepted, out)
	case errors.Is(err, updater.ErrInvalidApplyVersion):
		writeError(w, http.StatusBadRequest, "updates_invalid_version", "versión de actualización no válida")
	case errors.Is(err, updater.ErrLauncherOutdated):
		writeError(w, http.StatusConflict, "updates_launcher_outdated", "hay que ejecutar el instalador una vez antes de esta versión")
	case errors.Is(err, updater.ErrMigrationRequired):
		writeError(w, http.StatusConflict, "updates_schema_migration_required", "esta versión requiere una migración de base de datos")
	case errors.Is(err, updater.ErrMigrationNotRequired):
		writeError(w, http.StatusConflict, "updates_schema_migration_not_required", "esta versión no requiere una migración de base de datos")
	case errors.Is(err, updater.ErrMigrationHistory):
		writeError(w, http.StatusConflict, "updates_schema_history_incompatible", "el historial de migraciones de esta versión no es compatible")
	case errors.Is(err, updater.ErrCompatibility):
		writeError(w, http.StatusConflict, "updates_compatibility_unavailable", "no se pudo comprobar la compatibilidad con la base de datos")
	case errors.Is(err, updater.ErrInvalidStaging):
		writeError(w, http.StatusConflict, "updates_invalid_staging", "el paquete preparado no se pudo verificar")
	case errors.Is(err, updater.ErrApplyAlreadyQueued):
		writeError(w, http.StatusConflict, "updates_apply_queued", "ya hay una actualización en espera")
	case errors.Is(err, updater.ErrBusy):
		writeError(w, http.StatusConflict, "updates_busy", "ya hay una operación de actualización en marcha")
	case errors.Is(err, updater.ErrInstall):
		a.logger.Error("update not installed", "version", request.Version, "error", err)
		switch {
		case errors.Is(err, updater.ErrUnusable):
			writeError(w, http.StatusInternalServerError, "updates_unusable", "la nueva versión no puede ejecutarse en este servidor")
		case errors.Is(err, updater.ErrBackup):
			writeError(w, http.StatusInternalServerError, "updates_backup_failed", "no se pudo copiar la base de datos; no se ha instalado nada")
		default:
			writeError(w, http.StatusInternalServerError, "updates_install_failed", "no se pudo instalar la actualización; el servidor sigue como estaba")
		}
	default:
		writeError(w, http.StatusConflict, "updates_apply_unavailable", "no se pudo programar la actualización")
	}
}
