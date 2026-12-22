package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

func (a *api) browserDeviceUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := currentUser(r)
	cookie, err := r.Cookie(sessionCookieName)
	if ok && err == nil {
		browser, err := a.auth.UserBySession(r.Context(), cookie.Value)
		if err == nil && browser.ID == user.ID {
			return browser, true
		}
	}
	writeError(w, http.StatusUnauthorized, "browser_session_required", "inicia sesión en este navegador para gestionar tus dispositivos")
	return auth.User{}, false
}

func (a *api) reauthenticateDevice(w http.ResponseWriter, r *http.Request, user auth.User, password, code string) bool {
	keys := a.loginLimiterKeys(r, user.Username)
	now := time.Now()
	for _, key := range keys {
		if allowed, wait := a.loginLimit.allowed(key, now); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
			writeError(w, http.StatusTooManyRequests, "rate_limited", "demasiados intentos de acceso; inténtalo más tarde")
			return false
		}
	}
	verified, err := a.auth.AuthenticateWithTOTP(r.Context(), user.Username, password, code)
	if errors.Is(err, auth.ErrTOTPRequired) {
		writeError(w, http.StatusUnauthorized, "totp_required", "introduce el código de autenticación en dos pasos")
		return false
	}
	if errors.Is(err, auth.ErrInvalidCredentials) || err == nil && verified.ID != user.ID {
		for _, key := range keys {
			a.loginLimit.fail(key, now)
		}
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "contraseña o código incorrectos")
		return false
	}
	if err != nil {
		a.internalError(w, r, "reauthenticate browser for device credential", err)
		return false
	}
	for _, key := range keys {
		a.loginLimit.reset(key)
	}
	return true
}

func (a *api) subsonicDeviceUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, ok := a.browserDeviceUser(w, r)
	if !ok {
		return user, false
	}
	if !a.credentials.Available() {
		writeError(w, http.StatusServiceUnavailable, "subsonic_unavailable", "las credenciales OpenSubsonic no están disponibles")
		return user, false
	}
	return user, true
}

func (a *api) subsonicDeviceList(w http.ResponseWriter, r *http.Request) {
	user, ok := a.subsonicDeviceUser(w, r)
	if !ok {
		return
	}
	rows, err := a.credentials.ListDevices(r.Context(), user.ID)
	if err != nil {
		a.internalError(w, r, "list OpenSubsonic device credentials", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"credentials": rows})
}

func (a *api) subsonicDeviceCreate(w http.ResponseWriter, r *http.Request) {
	user, ok := a.subsonicDeviceUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Label    string `json:"label"`
		Password string `json:"password"`
		Code     string `json:"totp_code"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, 400, "invalid_json", "solicitud no válida")
		return
	}
	if !a.reauthenticateDevice(w, r, user, input.Password, input.Code) {
		return
	}
	row, password, err := a.credentials.CreateDevice(r.Context(), user.ID, input.Label)
	switch {
	case errors.Is(err, subsonic.ErrInvalidCredentials):
		writeError(w, http.StatusBadRequest, "invalid_input", "indica un nombre válido para el dispositivo")
	case errors.Is(err, subsonic.ErrDeviceCredentialLimit):
		writeError(w, http.StatusConflict, "device_limit", "elimina una credencial antes de crear otra")
	case err != nil:
		a.internalError(w, r, "issue OpenSubsonic device credential", err)
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"credential": row, "password": password})
	}
}

func (a *api) subsonicDeviceDelete(w http.ResponseWriter, r *http.Request) {
	user, ok := a.subsonicDeviceUser(w, r)
	if !ok {
		return
	}
	err := a.credentials.DeleteDevice(r.Context(), user.ID, r.PathValue("id"))
	switch {
	case errors.Is(err, subsonic.ErrDeviceCredentialNotFound):
		writeError(w, http.StatusNotFound, "not_found", "no se encontró la credencial")
	case err != nil:
		a.internalError(w, r, "revoke OpenSubsonic device credential", err)
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	}
}
