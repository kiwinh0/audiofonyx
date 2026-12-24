package httpapi

import (
	"errors"
	"mime"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/maintenance"
)

func (a *api) maintenanceStorage(w http.ResponseWriter, r *http.Request) {
	report, err := a.maintenance.Report(r.Context())
	if err != nil {
		a.internalError(w, r, "read storage report", err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

type backupScheduleRequest struct {
	IntervalHours int `json:"interval_hours"`
}

func (a *api) maintenanceBackupScheduleGet(w http.ResponseWriter, r *http.Request) {
	hours, err := a.maintenance.BackupScheduleHours(r.Context())
	if err != nil {
		a.internalError(w, r, "read backup schedule", err)
		return
	}
	writeJSON(w, http.StatusOK, backupScheduleRequest{IntervalHours: hours})
}

func (a *api) maintenanceBackupSchedulePut(w http.ResponseWriter, r *http.Request) {
	var request backupScheduleRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := a.maintenance.SetBackupScheduleHours(r.Context(), request.IntervalHours); err != nil {
		if writeMaintenanceError(w, err) {
			return
		}
		a.internalError(w, r, "set backup schedule", err)
		return
	}
	writeJSON(w, http.StatusOK, request)
}

func (a *api) maintenanceBackups(w http.ResponseWriter, r *http.Request) {
	backups, err := a.maintenance.Backups()
	if err != nil {
		a.internalError(w, r, "list backups", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"backups": backups})
}

func (a *api) maintenanceCreateBackup(w http.ResponseWriter, r *http.Request) {
	backup, err := a.maintenance.CreateBackup(r.Context())
	if err != nil {
		a.internalError(w, r, "create backup", err)
		return
	}
	writeJSON(w, http.StatusCreated, backup)
}

func (a *api) maintenanceDeleteBackup(w http.ResponseWriter, r *http.Request) {
	if err := a.maintenance.DeleteBackup(r.PathValue("name")); err != nil {
		if writeMaintenanceError(w, err) {
			return
		}
		a.internalError(w, r, "delete backup", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (a *api) maintenanceDownloadBackup(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	path, err := a.maintenance.BackupPath(name)
	if err != nil {
		if writeMaintenanceError(w, err) {
			return
		}
		a.internalError(w, r, "download backup", err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	if disposition := mime.FormatMediaType("attachment", map[string]string{"filename": name}); disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	http.ServeFile(w, r, path)
}

func (a *api) maintenanceVerifyBackup(w http.ResponseWriter, r *http.Request) {
	verification, err := a.maintenance.VerifyBackup(r.Context(), r.PathValue("name"))
	if err != nil {
		if writeMaintenanceError(w, err) {
			return
		}
		a.internalError(w, r, "verify backup", err)
		return
	}
	writeJSON(w, http.StatusOK, verification)
}

func (a *api) maintenanceScheduleRestore(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Confirm bool `json:"confirm"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if !request.Confirm {
		writeError(w, http.StatusBadRequest, "confirmation_required",
			"confirma explícitamente la restauración")
		return
	}
	name := r.PathValue("name")
	if err := a.maintenance.ScheduleRestore(r.Context(), name); err != nil {
		if writeMaintenanceError(w, err) {
			return
		}
		a.internalError(w, r, "schedule restore", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"scheduled": true, "backup": name})
}

func (a *api) maintenanceCancelRestore(w http.ResponseWriter, r *http.Request) {
	if err := a.maintenance.CancelPendingRestore(); err != nil {
		a.internalError(w, r, "cancel pending restore", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cancelled": true})
}

func (a *api) maintenanceClearCoverCache(w http.ResponseWriter, r *http.Request) {
	removed, err := a.maintenance.ClearCoverCache()
	if err != nil {
		a.internalError(w, r, "clear cover cache", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed_bytes": removed})
}

func (a *api) maintenanceCoverRepair(w http.ResponseWriter, _ *http.Request) {
	if a.acquisitions == nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", "downloads are not available")
		return
	}
	writeJSON(w, http.StatusOK, a.acquisitions.CoverRepairStatus())
}

func (a *api) maintenanceStartCoverRepair(w http.ResponseWriter, r *http.Request) {
	if a.acquisitions == nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", "downloads are not available")
		return
	}
	status, err := a.acquisitions.StartCoverRepair(r.Context())
	if errors.Is(err, acquisition.ErrRepairRunning) {
		writeError(w, http.StatusConflict, "repair_running", "the covers are already being repaired")
		return
	}
	if err != nil {
		a.internalError(w, r, "repair covers", err)
		return
	}
	writeJSON(w, http.StatusAccepted, status)
}

func (a *api) maintenanceOptimize(w http.ResponseWriter, r *http.Request) {
	if err := a.maintenance.Optimize(r.Context()); err != nil {
		a.internalError(w, r, "optimize database", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writeMaintenanceError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, maintenance.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "copia de seguridad no encontrada")
	case errors.Is(err, maintenance.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid_input", "nombre de copia no válido")
	case errors.Is(err, maintenance.ErrInvalidSchedule):
		writeError(w, http.StatusBadRequest, "invalid_schedule",
			"el intervalo de copias debe estar entre 0 (desactivado) y 720 horas")
	case errors.Is(err, maintenance.ErrInvalidBackup):
		writeError(w, http.StatusBadRequest, "invalid_backup",
			"la copia no es una base de datos SQLite válida")
	default:
		return false
	}
	return true
}
