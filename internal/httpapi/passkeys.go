package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/passkeys"
)

const passkeyPath = "/api/v1/auth/passkeys"

type passkeyAPI struct {
	library      *webauthn.WebAuthn
	store        *passkeys.Store
	ceremonies   passkeys.Ceremonies
	origin, host string
	secure       bool
	proxy        *config.BrowserProxyPolicy
}

func (a *api) registerPasskeyRoutes(mux *http.ServeMux, cfg config.Passkeys, library *webauthn.WebAuthn) {
	if library == nil || a.auth == nil || a.db == nil {
		return
	}
	origin, err := url.Parse(cfg.Origin)
	if err != nil {
		return
	}
	a.passkeys = &passkeyAPI{library: library, store: passkeys.NewStore(a.db, cfg.RPID), origin: cfg.Origin, host: origin.Host, secure: origin.Scheme == "https", proxy: a.browserProxy}
	mux.HandleFunc(passkeyPath, getOnly(a.passkeyList))
	mux.HandleFunc(passkeyPath+"/register/begin", only(http.MethodPost)(a.passkeyRegisterBegin))
	mux.HandleFunc(passkeyPath+"/register/finish", only(http.MethodPost)(a.passkeyRegisterFinish))
	mux.HandleFunc(passkeyPath+"/login/begin", only(http.MethodPost)(a.passkeyLoginBegin))
	mux.HandleFunc(passkeyPath+"/login/finish", only(http.MethodPost)(a.passkeyLoginFinish))
	mux.HandleFunc(passkeyPath+"/{id}/remove", only(http.MethodPost)(a.passkeyRemove))
}
func (p *passkeyAPI) cookieName(stage passkeys.Stage) string {
	suffix := "login"
	if stage == passkeys.Register {
		suffix = "register"
	}
	if p.secure {
		return "__Host-audiofonyx-passkey-" + suffix
	}
	return "audiofonyx-passkey-local-" + suffix
}
func (p *passkeyAPI) setCookie(w http.ResponseWriter, stage passkeys.Stage, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: p.cookieName(stage), Value: value, Path: "/", HttpOnly: true, Secure: p.secure, SameSite: http.SameSiteStrictMode, MaxAge: maxAge})
}
func (p *passkeyAPI) begin(w http.ResponseWriter, r *http.Request, c passkeys.Ceremony, options any) {
	if old, err := r.Cookie(p.cookieName(c.Stage)); err == nil {
		p.ceremonies.Discard(old.Value, c.Stage, c.Binding)
	}
	c.Issuer = clientAddress(r, p.proxy)
	id, err := p.ceremonies.Put(c)
	if err != nil {
		writeError(w, 503, "passkey_try_later", "inténtalo de nuevo más tarde")
		return
	}
	p.setCookie(w, c.Stage, id, 180)
	writeJSON(w, 200, options)
}
func (p *passkeyAPI) finish(w http.ResponseWriter, r *http.Request, stage passkeys.Stage, binding string) (passkeys.Ceremony, bool) {
	cookie, err := r.Cookie(p.cookieName(stage))
	p.setCookie(w, stage, "", -1)
	if err == nil {
		if c, e := p.ceremonies.Take(cookie.Value, stage, binding); e == nil {
			return c, true
		}
	}
	writeError(w, 400, "passkey_expired", "inicia de nuevo la operación con la clave de acceso")
	return passkeys.Ceremony{}, false
}
func (p *passkeyAPI) allowed(w http.ResponseWriter, r *http.Request, mutation bool) bool {
	w.Header().Set("Cache-Control", "no-store")
	if !strings.EqualFold(r.Host, p.host) || (mutation && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != p.origin)) {
		writeError(w, 403, "passkey_origin", "usa la dirección configurada para las claves de acceso")
		return false
	}
	return true
}
func (a *api) passkeyIdentity(w http.ResponseWriter, r *http.Request) (auth.User, string, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		user, e := a.auth.UserBySession(r.Context(), cookie.Value)
		if e == nil {
			bind, e := a.auth.BrowserSessionID(r.Context(), user.ID, cookie.Value)
			if e == nil {
				return user, bind, true
			}
			err = e
		} else {
			err = e
		}
		if !errors.Is(err, auth.ErrNotFound) {
			a.internalError(w, r, "check browser session for passkeys", err)
			return auth.User{}, "", false
		}
	}
	writeError(w, 401, "unauthenticated", "inicia sesión en el navegador para gestionar tus claves de acceso")
	return auth.User{}, "", false
}
func (a *api) passkeyList(w http.ResponseWriter, r *http.Request) {
	if !a.passkeys.allowed(w, r, false) {
		return
	}
	u, _, ok := a.passkeyIdentity(w, r)
	if !ok {
		return
	}
	list, err := a.passkeys.store.List(r.Context(), u.ID)
	if err != nil {
		a.internalError(w, r, "list passkeys", err)
		return
	}
	writeJSON(w, 200, list)
}

type passkeyAuthorization struct {
	Password string `json:"password"`
	TOTP     string `json:"totp_code"`
	Label    string `json:"label"`
}

func (a *api) passkeyReauth(w http.ResponseWriter, r *http.Request, u auth.User) (passkeyAuthorization, bool) {
	var body passkeyAuthorization
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, 400, "invalid_json", "solicitud no válida")
		return body, false
	}
	keys := a.loginLimiterKeys(r, u.Username)
	if !a.loginAllowed(w, keys) {
		return body, false
	}
	verified, err := a.auth.AuthenticateWithTOTP(r.Context(), u.Username, body.Password, body.TOTP)
	if errors.Is(err, auth.ErrTOTPRequired) {
		writeError(w, 401, "totp_required", "introduce el código de autenticación en dos pasos")
		return body, false
	}
	if err != nil && !errors.Is(err, auth.ErrInvalidCredentials) {
		a.internalError(w, r, "reauthenticate browser for passkeys", err)
		return body, false
	}
	if err != nil || verified.ID != u.ID {
		a.loginFailed(keys)
		writeError(w, 401, "invalid_credentials", "contraseña o código incorrecto")
		return body, false
	}
	return body, true
}
func (a *api) passkeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	p := a.passkeys
	if !p.allowed(w, r, true) {
		return
	}
	u, bind, ok := a.passkeyIdentity(w, r)
	if !ok {
		return
	}
	body, ok := a.passkeyReauth(w, r, u)
	if !ok {
		return
	}
	label := strings.TrimSpace(body.Label)
	if label == "" || utf8.RuneCountInString(label) > 80 || strings.ContainsFunc(label, unicode.IsControl) {
		writeError(w, 400, "invalid_passkey_label", "escribe un nombre de hasta 80 caracteres para la clave")
		return
	}
	enrolling, err := p.store.EnrollmentUser(r.Context(), u)
	if err != nil {
		a.internalError(w, r, "load passkey enrollment", err)
		return
	}
	exclusions := make([]protocol.CredentialDescriptor, 0, len(enrolling.Credentials))
	for _, c := range enrolling.Credentials {
		exclusions = append(exclusions, c.Descriptor())
	}
	options, data, err := p.library.BeginRegistration(enrolling, webauthn.WithRegistrationOrigin(p.origin), webauthn.WithExclusions(exclusions))
	if err != nil {
		a.internalError(w, r, "prepare passkey registration", err)
		return
	}
	p.begin(w, r, passkeys.Ceremony{Stage: passkeys.Register, Binding: bind, Data: *data, Label: label}, options)
}
func (a *api) passkeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	p := a.passkeys
	if !p.allowed(w, r, true) {
		return
	}
	u, bind, ok := a.passkeyIdentity(w, r)
	if !ok {
		return
	}
	c, ok := p.finish(w, r, passkeys.Register, bind)
	if !ok {
		return
	}
	enrolling, err := p.store.EnrollmentUser(r.Context(), u)
	if err != nil {
		a.internalError(w, r, "load passkey enrollment", err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	key, err := p.library.FinishRegistration(enrolling, c.Data, r)
	if err != nil {
		writeError(w, 400, "passkey_registration", "no se pudo guardar la clave de acceso")
		return
	}
	if err = p.store.Add(r.Context(), u.ID, c.Label, key); err != nil {
		if errors.Is(err, passkeys.ErrCredentialLimit) {
			writeError(w, 409, "passkey_limit", "has alcanzado el límite de claves de acceso")
			return
		}
		a.internalError(w, r, "save passkey", err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
func (a *api) passkeyRemove(w http.ResponseWriter, r *http.Request) {
	p := a.passkeys
	if !p.allowed(w, r, true) {
		return
	}
	u, _, ok := a.passkeyIdentity(w, r)
	if !ok {
		return
	}
	if _, ok := a.passkeyReauth(w, r, u); !ok {
		return
	}
	if err := p.store.Remove(r.Context(), u.ID, r.PathValue("id")); err != nil {
		if errors.Is(err, passkeys.ErrNotFound) {
			writeError(w, 404, "passkey_not_found", "clave de acceso no encontrada")
			return
		}
		a.internalError(w, r, "remove passkey", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (a *api) passkeyLoginKeys(r *http.Request) []string {
	return []string{"passkey:" + a.loginLimiterKeys(r, "")[1]}
}
func (a *api) passkeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	p := a.passkeys
	if !p.allowed(w, r, true) {
		return
	}
	if !a.loginAllowed(w, a.passkeyLoginKeys(r)) {
		return
	}
	options, data, err := p.library.BeginDiscoverableLogin(webauthn.WithLoginOrigin(p.origin), webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		a.internalError(w, r, "prepare passkey login", err)
		return
	}
	p.begin(w, r, passkeys.Ceremony{Stage: passkeys.Login, Data: *data}, options)
}
func (a *api) passkeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	p := a.passkeys
	if !p.allowed(w, r, true) {
		return
	}
	secure, accepted := a.browserCookieTransport(w, r)
	if !accepted {
		return
	}
	if p.secure && !secure {
		writeError(w, 503, "https_proxy_configuration", "comprueba la configuración HTTPS del servidor")
		return
	}
	keys := a.passkeyLoginKeys(r)
	if !a.loginAllowed(w, keys) {
		return
	}
	c, ok := p.finish(w, r, passkeys.Login, "")
	if !ok {
		return
	}
	var body struct {
		Credential json.RawMessage `json:"credential"`
		TOTP       string          `json:"totp_code"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, 400, "invalid_json", "solicitud no válida")
		return
	}
	assertion, err := protocol.ParseCredentialRequestResponseBytes(body.Credential)
	if err != nil {
		a.loginFailed(keys)
		writeError(w, 401, "passkey_invalid", "no se pudo verificar la clave de acceso")
		return
	}
	var lookupErr error
	user, key, err := p.library.ValidatePasskeyLogin(func(id, handle []byte) (webauthn.User, error) {
		found, err := p.store.Discover(r.Context(), a.auth, id, handle)
		lookupErr = err
		return found, err
	}, c.Data, assertion)
	if lookupErr != nil && !errors.Is(lookupErr, passkeys.ErrNotFound) && !errors.Is(lookupErr, auth.ErrNotFound) {
		a.internalError(w, r, "look up passkey", lookupErr)
		return
	}
	if err != nil {
		a.loginFailed(keys)
		writeError(w, 401, "passkey_invalid", "no se pudo verificar la clave de acceso")
		return
	}
	u := user.(passkeys.User).Account
	secret, enabled, err := a.auth.TOTPState(r.Context(), u.ID)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		a.internalError(w, r, "read totp state for passkey login", err)
		return
	}
	if err != nil {
		writeError(w, 401, "passkey_invalid", "no se pudo verificar la clave de acceso")
		return
	}
	if enabled && !a.passkeyTOTPAllowed(w, r, u, secret, body.TOTP) {
		return
	}
	if err = p.store.RecordLogin(r.Context(), u.ID, key); err != nil {
		if errors.Is(err, passkeys.ErrNotFound) {
			writeError(w, 401, "passkey_invalid", "no se pudo verificar la clave de acceso")
			return
		}
		a.internalError(w, r, "record passkey login", err)
		return
	}
	token, err := a.auth.CreateSession(r.Context(), u.ID, auth.SessionTTL)
	if err != nil {
		a.internalError(w, r, "create passkey session", err)
		return
	}
	for _, key := range keys {
		a.loginLimit.reset(key)
	}
	a.writeBrowserSessionCookie(w, token, secure)
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}
func (a *api) passkeyTOTPAllowed(w http.ResponseWriter, r *http.Request, u auth.User, secret, code string) bool {
	// Passkeys replace the password for this flow, not an existing second factor.
	keys := a.loginLimiterKeys(r, u.Username)
	if !a.loginAllowed(w, keys) {
		return false
	}
	if strings.TrimSpace(code) == "" {
		writeError(w, 401, "totp_required", "introduce el código de autenticación en dos pasos y vuelve a usar tu clave")
		return false
	}
	if !auth.VerifyTOTP(secret, code, time.Now()) {
		a.loginFailed(keys)
		writeError(w, 401, "invalid_credentials", "código de autenticación incorrecto")
		return false
	}
	return true
}
