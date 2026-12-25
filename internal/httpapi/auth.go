package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

const sessionCookieName = "audiofonyx_session"

type authContextKey struct{}
type authScopeContextKey struct{}

func (a *api) withAuth(next http.Handler) http.Handler {
	if a.auth == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if !strings.HasPrefix(path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if publicAPIPath(path) {
			if strings.HasPrefix(path, "/api/v1/auth/") && !a.allowBrowserMutation(w, r) {
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		user, browser, scope, ok, err := a.requestIdentity(r)
		if err != nil {
			a.internalError(w, r, "identify request", err)
			return
		}
		if ok && browser && !a.allowBrowserMutation(w, r) {
			return
		}
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
			return
		}
		if !adminAllowed(r, user) || scope == auth.TokenScopeMedia && !mediaTokenAllowed(r) {
			writeError(w, http.StatusForbidden, "forbidden", "tu usuario no tiene permiso para esta acción")
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, user)
		ctx = context.WithValue(ctx, authScopeContextKey{}, scope)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Browser-held session cookies are ambient credentials. Explicit API tokens and
// OpenSubsonic's own protocol remain independent of this browser-origin check.
func (a *api) allowBrowserMutation(w http.ResponseWriter, r *http.Request) bool {
	if err := a.browserOrigins.Check(r); err != nil && !forwardedSameOrigin(r) {
		if r.URL.Path == "/api/v1/auth/setup" {
			writeError(w, 403, "setup_origin_invalid", "abre la instalación desde el mismo origen")
		} else {
			writeError(w, 403, "origin_invalid", "abre Audiofonyx desde el mismo origen")
		}
		return false
	}
	return true
}

func publicAPIPath(path string) bool {
	switch path {
	case "/api/v1/health", "/api/v1/system/info",
		"/api/v1/auth/status", "/api/v1/auth/setup", "/api/v1/auth/login", "/api/v1/auth/logout",
		passkeyPath + "/login/begin", passkeyPath + "/login/finish":
		return true
	default:
		return false
	}
}

func adminAllowed(r *http.Request, user auth.User) bool {
	if user.Role == auth.RoleAdmin {
		return true
	}
	path := r.URL.Path
	for _, prefix := range []string{
		"/api/v1/users", "/api/v1/settings", "/api/v1/tools", "/api/v1/maintenance",
		"/api/v1/acquisition/wanted", "/api/v1/acquisition/queue", "/api/v1/acquisition/events",
	} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return false
		}
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	switch {
	case strings.HasPrefix(path, "/api/v1/acquisition/requests/"):
		return false
	case path == "/api/v1/podcasts" || strings.HasPrefix(path, "/api/v1/podcasts/"):
		return r.Method == http.MethodPut &&
			strings.HasPrefix(path, "/api/v1/podcasts/episodes/") && strings.HasSuffix(path, "/progress")
	case strings.HasPrefix(path, "/api/v1/library/"):
		// Favorites and listening history are distinct from media files and metadata.
		return strings.HasPrefix(path, "/api/v1/library/starred/") ||
			(path == "/api/v1/library/history" && (r.Method == http.MethodDelete || r.Method == http.MethodPost)) ||
			(strings.HasSuffix(path, "/played") && r.Method == http.MethodPost)

	}
	return true
}

// The second result identifies a browser session cookie on an authenticated
// request. Mixed cookie and bearer requests still carry ambient credentials.
// The error means that the identity could not be checked, not that it is wrong.
func (a *api) requestIdentity(r *http.Request) (auth.User, bool, string, bool, error) {
	if a.auth == nil {
		return auth.User{}, false, "", false, nil
	}
	cookie, cookieErr := r.Cookie(sessionCookieName)
	if header := strings.TrimSpace(r.Header.Get("Authorization")); header != "" {
		if parts := strings.SplitN(header, " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			user, scope, err := a.auth.UserAndScopeByAPIToken(r.Context(), strings.TrimSpace(parts[1]))
			if err == nil {
				return user, cookieErr == nil, scope, true, nil
			}
			if !errors.Is(err, auth.ErrNotFound) {
				return auth.User{}, false, "", false, err
			}
		}
	}
	if cookieErr == nil {
		user, err := a.auth.UserBySession(r.Context(), cookie.Value)
		if err == nil {
			return user, true, "", true, nil
		}
		if !errors.Is(err, auth.ErrNotFound) {
			return auth.User{}, false, "", false, err
		}
	}
	return auth.User{}, false, "", false, nil
}

func currentUser(r *http.Request) (auth.User, bool) {
	user, ok := r.Context().Value(authContextKey{}).(auth.User)
	return user, ok
}

func (a *api) writeBrowserSessionCookie(w http.ResponseWriter, token string, secure bool) {
	cookie := &http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: int(auth.SessionTTL / time.Second),
		Expires: time.Now().Add(auth.SessionTTL),
		Secure:  secure,
	}
	http.SetCookie(w, cookie)
}

func (a *api) clearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(0, 0),
		Secure: secure,
	})
}

func (a *api) authStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	setupRequired, err := a.auth.SetupRequired(r.Context())
	if err != nil {
		a.internalError(w, r, "read auth status", err)
		return
	}
	user, _, _, authenticated, err := a.requestIdentity(r)
	if err != nil {
		a.internalError(w, r, "read auth status identity", err)
		return
	}
	if setupRequired {
		authenticated = false
	}
	response := map[string]any{
		"setup_required": setupRequired, "authenticated": authenticated,
	}
	if setupRequired && a.setupCode != "" {
		response["setup_code_required"] = true
	}
	if _, origin, ok := passkeyAddress(r); ok && !setupRequired {
		response["passkey_origin"] = origin
	}
	if authenticated {
		response["user"] = user
		if a.instanceID != "" {
			response["instance_id"] = a.instanceID
		}
	}
	writeJSON(w, http.StatusOK, response)
}

type authCredentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TotpCode string `json:"totp_code"`
}

func (a *api) authLogin(w http.ResponseWriter, r *http.Request) {
	secure := isSecureRequest(r)
	var request authCredentialsRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	attempt := a.beginLogin(w, a.loginLimiterKeys(r, request.Username))
	if attempt == nil {
		return
	}
	defer attempt.end()
	user, err := a.auth.AuthenticateWithTOTP(r.Context(), request.Username, request.Password, request.TotpCode)
	if errors.Is(err, auth.ErrTOTPRequired) {
		writeError(w, http.StatusUnauthorized, "totp_required", "introduce el código de autenticación en dos pasos")
		return
	}
	if errors.Is(err, auth.ErrInvalidCredentials) {
		attempt.failed()
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "usuario o contraseña incorrectos")
		return
	}
	if err != nil {
		a.internalError(w, r, "authenticate user", err)
		return
	}
	attempt.succeeded()
	token, err := a.auth.CreateSession(r.Context(), user.ID, auth.SessionTTL)
	if err != nil {
		a.internalError(w, r, "create session", err)
		return
	}
	a.writeBrowserSessionCookie(w, token, secure)
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (a *api) authTOTPSetup(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	_, enabled, err := a.auth.TOTPState(r.Context(), user.ID)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		a.internalError(w, r, "read totp state", err)
		return
	}
	if enabled {
		writeError(w, http.StatusBadRequest, "totp_already_enabled", "la autenticación en dos pasos ya está activada")
		return
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		a.internalError(w, r, "generate totp secret", err)
		return
	}
	if err := a.auth.SetTOTPSecret(r.Context(), user.ID, secret); err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "totp_already_enabled", "la autenticación en dos pasos ya está activada")
			return
		}
		a.internalError(w, r, "store totp secret", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"secret":      secret,
		"otpauth_uri": auth.TOTPProvisioningURI(secret, user.Username, "Audiofonyx"),
	})
}

func (a *api) authTOTPConfirm(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	var request struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	secret, enabled, err := a.auth.TOTPState(r.Context(), user.ID)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		a.internalError(w, r, "read totp state", err)
		return
	}
	if enabled {
		writeError(w, http.StatusBadRequest, "totp_already_enabled", "la autenticación en dos pasos ya está activada")
		return
	}
	if secret == "" {
		writeError(w, http.StatusBadRequest, "totp_not_initialized", "genera primero un secreto")
		return
	}
	if !auth.VerifyTOTP(secret, request.Code, time.Now()) {
		writeError(w, http.StatusBadRequest, "invalid_code", "código incorrecto")
		return
	}
	if err := a.auth.EnableTOTP(r.Context(), user.ID); err != nil {
		a.internalError(w, r, "enable totp", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
}

func (a *api) authTOTPDisable(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	var request struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	attempt := a.beginLogin(w, a.loginLimiterKeys(r, user.Username))
	if attempt == nil {
		return
	}
	defer attempt.end()
	if _, err := a.auth.Authenticate(r.Context(), user.Username, request.Password); errors.Is(err, auth.ErrInvalidCredentials) {
		attempt.failed()
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "contraseña incorrecta")
		return
	} else if err != nil {
		a.internalError(w, r, "check password to disable totp", err)
		return
	}
	attempt.succeeded()
	if err := a.auth.DisableTOTP(r.Context(), user.ID); err != nil {
		a.internalError(w, r, "disable totp", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
}

type passwordChangeRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (a *api) authChangePassword(w http.ResponseWriter, r *http.Request) {
	secure := isSecureRequest(r)
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	var request passwordChangeRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	attempt := a.beginLogin(w, a.loginLimiterKeys(r, user.Username))
	if attempt == nil {
		return
	}
	defer attempt.end()
	err := a.auth.ChangePassword(r.Context(), user.ID, request.CurrentPassword, request.NewPassword)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		attempt.failed()
		writeError(w, http.StatusBadRequest, "wrong_password", "la contraseña actual no coincide")
		return
	}
	if err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "change password", err)
		return
	}
	attempt.succeeded()
	// Every old session was invalidated; keep this browser signed in with a new
	// session and cookie.
	token, err := a.auth.CreateSession(r.Context(), user.ID, auth.SessionTTL)
	if err != nil {
		a.internalError(w, r, "create session after password change", err)
		return
	}
	a.writeBrowserSessionCookie(w, token, secure)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *api) authLogout(w http.ResponseWriter, r *http.Request) {
	secure := isSecureRequest(r)
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err = a.auth.DeleteSession(r.Context(), cookie.Value); err != nil {
			a.internalError(w, r, "revoke browser session on logout", err)
			return
		}
	}
	// A device signing out ends its own token; other tokens are left alone.
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		if err := a.auth.RevokeMediaToken(r.Context(), token); err != nil {
			a.internalError(w, r, "revoke device token on logout", err)
			return
		}
	}
	a.clearSessionCookie(w, secure)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *api) authSessionList(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	currentToken := ""
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		currentToken = cookie.Value
	}
	sessions, err := a.auth.Sessions(r.Context(), user.ID, currentToken)
	if err != nil {
		a.internalError(w, r, "list browser sessions", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

func (a *api) authSessionsRevokeOthers(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		writeError(w, http.StatusBadRequest, "session_required",
			"gestiona las sesiones desde un navegador con sesión iniciada")
		return
	}
	revoked, err := a.auth.RevokeOtherSessions(r.Context(), user.ID, cookie.Value)
	if err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "revoke other browser sessions", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": revoked})
}

type tokenCreateRequest struct {
	Label         string `json:"label"`
	Scope         string `json:"scope"`
	Password      string `json:"password"`
	Code          string `json:"totp_code"`
	ExpiresInDays *int   `json:"expires_in_days"`
}

func (a *api) authTokenList(w http.ResponseWriter, r *http.Request) {
	user, ok := a.browserDeviceUser(w, r)
	if !ok {
		return
	}
	tokens, err := a.auth.Tokens(r.Context(), user.ID)
	if err != nil {
		a.internalError(w, r, "list API tokens", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": tokens})
}

func (a *api) authTokenCreate(w http.ResponseWriter, r *http.Request) {
	user, ok := a.browserDeviceUser(w, r)
	if !ok {
		return
	}
	var request tokenCreateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "solicitud no válida")
		return
	}
	if request.Scope == "" {
		request.Scope = auth.TokenScopeMedia
	}
	if request.Scope != auth.TokenScopeMedia && request.Scope != auth.TokenScopeLegacy {
		writeError(w, http.StatusBadRequest, "invalid_input", "el tipo de token no es válido")
		return
	}
	if request.Scope == auth.TokenScopeLegacy && request.ExpiresInDays != nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "la caducidad solo se admite en tokens multimedia")
		return
	}
	if !a.reauthenticateBrowser(w, r, user, request.Password, request.Code) {
		return
	}
	var raw string
	var token auth.APIToken
	var err error
	if request.Scope == auth.TokenScopeLegacy {
		raw, token, err = a.auth.CreateAPIToken(r.Context(), user.ID, request.Label)
	} else {
		days := 90
		if request.ExpiresInDays != nil {
			days = *request.ExpiresInDays
		}
		raw, token, err = a.auth.CreateMediaToken(r.Context(), user.ID, request.Label, days)
	}
	if err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "create API token", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": raw, "token_info": token})
}

func (a *api) authTokenDelete(w http.ResponseWriter, r *http.Request) {
	user, ok := a.browserDeviceUser(w, r)
	if !ok {
		return
	}
	if err := a.auth.DeleteAPIToken(r.Context(), user.ID, r.PathValue("id")); err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "delete API token", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

type userCreateRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (a *api) userList(w http.ResponseWriter, r *http.Request) {
	users, err := a.auth.Users(r.Context())
	if err != nil {
		a.internalError(w, r, "list users", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (a *api) userCreate(w http.ResponseWriter, r *http.Request) {
	var request userCreateRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if request.Role == "" {
		request.Role = auth.RoleListener
	}
	user, err := a.auth.CreateUser(r.Context(), request.Username, request.Password, request.Role)
	if err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "create user", err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func (a *api) userDelete(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	if user.ID == r.PathValue("id") {
		writeError(w, http.StatusBadRequest, "cannot_delete_self", "no puedes borrar tu propio usuario")
		return
	}
	if err := a.auth.DeleteUser(r.Context(), r.PathValue("id")); err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "delete user", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func writeAuthError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, auth.ErrAlreadyExists):
		writeError(w, http.StatusConflict, "already_exists", "el usuario ya existe")
	case errors.Is(err, auth.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "usuario o token no encontrado")
	case errors.Is(err, auth.ErrLastAdmin):
		writeError(w, http.StatusConflict, "last_admin", "no se puede borrar al último administrador")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "usuario o contraseña incorrectos")
	default:
		return false
	}
	return true
}
