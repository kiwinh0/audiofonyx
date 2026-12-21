package httpapi

import (
	"errors"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func (a *api) authSessionRevokeOne(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	cookie, err := r.Cookie(sessionCookieName)
	if !ok || err != nil {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión en este navegador para gestionar tus sesiones")
		return
	}
	err = a.auth.RevokeBrowserSession(r.Context(), user.ID, cookie.Value, r.PathValue("id"))
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	case errors.Is(err, auth.ErrCurrentSession):
		writeError(w, http.StatusBadRequest, "cannot_revoke_current", "usa Cerrar sesión para salir de este navegador")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión en este navegador para gestionar tus sesiones")
	default:
		a.internalError(w, r, "revoke browser session", err)
	}
}
