package httpapi

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/passkeys"
)

const passkeyPath = "/api/v1/auth/passkeys"

// passkeySite is the site that a passkey belongs to, as one request reached it.
type passkeySite struct {
	library *webauthn.WebAuthn
	store   *passkeys.Store
	origin  string
	secure  bool
}

func (a *api) registerPasskeyRoutes(mux *http.ServeMux) {
	if a.auth == nil || a.db == nil {
		return
	}
	mux.HandleFunc(passkeyPath, getOnly(a.passkeyList))
	mux.HandleFunc(passkeyPath+"/register/begin", only(http.MethodPost)(a.passkeyRegisterBegin))
	mux.HandleFunc(passkeyPath+"/register/finish", only(http.MethodPost)(a.passkeyRegisterFinish))
	mux.HandleFunc(passkeyPath+"/login/begin", only(http.MethodPost)(a.passkeyLoginBegin))
	mux.HandleFunc(passkeyPath+"/login/finish", only(http.MethodPost)(a.passkeyLoginFinish))
	mux.HandleFunc(passkeyPath+"/{id}/remove", only(http.MethodPost)(a.passkeyRemove))
}

// passkeyAddress is the name and the origin of the address that the visitor
// opened. Browsers only offer passkeys over HTTPS or on this same machine, and
// never for a bare IP address, so ok is false anywhere else.
//
// X-Forwarded-Host is believed without any setting, because many proxies
// rewrite Host. Making it up gains nothing: a browser signs only for the site
// it is really on, so a passkey does not verify for any other name.
func passkeyAddress(r *http.Request) (rpID, origin string, ok bool) {
	host, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Host"), ",")
	if host = strings.ToLower(strings.TrimSpace(host)); host == "" {
		host = strings.ToLower(r.Host)
	}
	name, port := host, ""
	if h, p, err := net.SplitHostPort(host); err == nil {
		name, port = h, p
	}
	if name == "" || net.ParseIP(strings.Trim(name, "[]")) != nil {
		return "", "", false
	}
	scheme, defaultPort := "https", "443"
	if !isSecureRequest(r) {
		if name != "localhost" && !strings.HasSuffix(name, ".localhost") {
			return "", "", false
		}
		scheme, defaultPort = "http", "80"
	}
	origin = scheme + "://" + name
	if port != "" && port != defaultPort {
		origin += ":" + port
	}
	return name, origin, true
}

func (p *passkeySite) cookieName(stage passkeys.Stage) string {
	suffix := "login"
	if stage == passkeys.Register {
		suffix = "register"
	}
	if p.secure {
		return "__Host-audiofonyx-passkey-" + suffix
	}
	return "audiofonyx-passkey-local-" + suffix
}
func (p *passkeySite) setCookie(w http.ResponseWriter, stage passkeys.Stage, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: p.cookieName(stage), Value: value, Path: "/", HttpOnly: true, Secure: p.secure, SameSite: http.SameSiteStrictMode, MaxAge: maxAge})
}

func (a *api) passkeyBegin(w http.ResponseWriter, r *http.Request, p *passkeySite, c passkeys.Ceremony, options any) {
	if old, err := r.Cookie(p.cookieName(c.Stage)); err == nil {
		a.ceremonies.Discard(old.Value, c.Stage, c.Binding)
	}
	c.Issuer = clientAddress(r, a.proxyHops)
	id, err := a.ceremonies.Put(c)
	if err != nil {
		writeError(w, 503, "passkey_try_later", "inténtalo de nuevo más tarde")
		return
	}
	p.setCookie(w, c.Stage, id, 180)
	writeJSON(w, 200, options)
}
func (a *api) passkeyFinish(w http.ResponseWriter, r *http.Request, p *passkeySite, stage passkeys.Stage, binding string) (passkeys.Ceremony, bool) {
	cookie, err := r.Cookie(p.cookieName(stage))
	p.setCookie(w, stage, "", -1)
	if err == nil {
		if c, e := a.ceremonies.Take(cookie.Value, stage, binding); e == nil {
			return c, true
		}
	}
	writeError(w, 400, "passkey_expired", "inicia de nuevo la operación con la clave de acceso")
	return passkeys.Ceremony{}, false
}

// passkeySite answers the request itself, and returns nil, when this address
// cannot have passkeys or a change does not come from its own pages.
func (a *api) passkeySite(w http.ResponseWriter, r *http.Request, mutation bool) *passkeySite {
	w.Header().Set("Cache-Control", "no-store")
	rpID, origin, ok := passkeyAddress(r)
	if ok && (!mutation || (len(r.Header.Values("Origin")) == 1 && r.Header.Get("Origin") == origin)) {
		if library, err := passkeys.New(rpID, origin); err == nil {
			return &passkeySite{library: library, store: passkeys.NewStore(a.db, rpID), origin: origin, secure: isSecureRequest(r)}
		}
	}
	writeError(w, 403, "passkey_origin", "abre Audiofonyx por HTTPS y con un nombre de dominio para usar claves de acceso")
	return nil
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
	p := a.passkeySite(w, r, false)
	if p == nil {
		return
	}
	u, _, ok := a.passkeyIdentity(w, r)
	if !ok {
		return
	}
	list, err := p.store.List(r.Context(), u.ID)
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
	return body, a.reauthenticateBrowser(w, r, u, body.Password, body.TOTP)
}
func (a *api) passkeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	p := a.passkeySite(w, r, true)
	if p == nil {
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
	a.passkeyBegin(w, r, p, passkeys.Ceremony{Stage: passkeys.Register, Binding: bind, Data: *data, Label: label}, options)
}
func (a *api) passkeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	p := a.passkeySite(w, r, true)
	if p == nil {
		return
	}
	u, bind, ok := a.passkeyIdentity(w, r)
	if !ok {
		return
	}
	c, ok := a.passkeyFinish(w, r, p, passkeys.Register, bind)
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
	p := a.passkeySite(w, r, true)
	if p == nil {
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
	p := a.passkeySite(w, r, true)
	if p == nil {
		return
	}
	attempt := a.beginLogin(w, a.passkeyLoginKeys(r))
	if attempt == nil {
		return
	}
	defer attempt.end()
	options, data, err := p.library.BeginDiscoverableLogin(webauthn.WithLoginOrigin(p.origin), webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		a.internalError(w, r, "prepare passkey login", err)
		return
	}
	a.passkeyBegin(w, r, p, passkeys.Ceremony{Stage: passkeys.Login, Data: *data}, options)
}
func (a *api) passkeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	p := a.passkeySite(w, r, true)
	if p == nil {
		return
	}
	attempt := a.beginLogin(w, a.passkeyLoginKeys(r))
	if attempt == nil {
		return
	}
	defer attempt.end()
	c, ok := a.passkeyFinish(w, r, p, passkeys.Login, "")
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
		attempt.failed()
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
		attempt.failed()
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
	attempt.succeeded()
	a.writeBrowserSessionCookie(w, token, p.secure)
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}
func (a *api) passkeyTOTPAllowed(w http.ResponseWriter, r *http.Request, u auth.User, secret, code string) bool {
	// Passkeys replace the password for this flow, not an existing second factor.
	attempt := a.beginLogin(w, a.loginLimiterKeys(r, u.Username))
	if attempt == nil {
		return false
	}
	defer attempt.end()
	if strings.TrimSpace(code) == "" {
		writeError(w, 401, "totp_required", "introduce el código de autenticación en dos pasos y vuelve a usar tu clave")
		return false
	}
	if !auth.VerifyTOTP(secret, code, time.Now()) {
		attempt.failed()
		writeError(w, 401, "invalid_credentials", "código de autenticación incorrecto")
		return false
	}
	return true
}
