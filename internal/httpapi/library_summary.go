package httpapi

import (
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func (a *api) librarySummary(w http.ResponseWriter, r *http.Request) {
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
	if a.library == nil || a.directories == nil {
		writeError(w, 503, "library_unavailable", "No se pudo consultar la biblioteca.")
		return
	}
	dirs, err := a.directories.Get(r.Context())
	if err != nil {
		a.internalError(w, r, "load directories for library summary", err)
		return
	}
	summary, err := a.library.IndexedMusic(r.Context(), dirs)
	if err != nil {
		a.internalError(w, r, "read indexed music summary", err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
