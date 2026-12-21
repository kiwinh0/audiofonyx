package httpapi

import (
	"errors"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func (a *api) userUpdate(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	var changes auth.UserChanges
	if err := decodeJSON(w, r, &changes); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "envía un objeto JSON con el usuario o el rol")
		return
	}
	user, err := a.auth.EditOtherUser(r.Context(), actor.ID, r.PathValue("id"), changes)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, user)
	case errors.Is(err, auth.ErrCannotEditSelf):
		writeError(w, http.StatusBadRequest, "cannot_edit_self", "no puedes editar tu propio usuario desde este panel")
	case errors.Is(err, auth.ErrAdminRequired):
		writeError(w, http.StatusForbidden, "forbidden", "tu usuario no tiene permiso para esta acción")
	case errors.Is(err, auth.ErrLastAdmin):
		writeError(w, http.StatusConflict, "last_admin", "no se puede cambiar el rol del último administrador")
	case errors.Is(err, auth.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", "indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos) o un rol válido")
	default:
		if !writeAuthError(w, err) {
			a.internalError(w, r, "edit user", err)
		}
	}
}
