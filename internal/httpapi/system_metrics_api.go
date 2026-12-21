package httpapi

import (
	"github.com/kiwinho/audiofonyx/internal/auth"
	"net/http"
)

func (a *api) systemMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := currentUser(r)
	if !ok {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeError(w, 401, "unauthenticated", "inicia sesión para continuar")
		return
	}
	if user.Role != auth.RoleAdmin {
		writeError(w, 403, "forbidden", "tu usuario no tiene permiso para esta acción")
		return
	}
	writeJSON(w, http.StatusOK, a.metrics.snapshot())
}
