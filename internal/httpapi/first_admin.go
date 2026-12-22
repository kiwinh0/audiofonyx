package httpapi

import (
	"crypto/subtle"
	"errors"
	"mime"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

type firstAdminSetup struct {
	mutex    sync.Mutex
	attempts map[string]setupAttempts
}
type setupAttempts struct {
	count int
	reset time.Time
}

func newFirstAdminSetup() *firstAdminSetup {
	return &firstAdminSetup{attempts: make(map[string]setupAttempts)}
}

func (s *firstAdminSetup) permit(peer string, now time.Time) (bool, time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for key, v := range s.attempts {
		if !now.Before(v.reset) {
			delete(s.attempts, key)
		}
	}
	attempt, ok := s.attempts[peer]
	const window = time.Minute
	if !ok {
		if len(s.attempts) >= 512 {
			return false, window
		}
		attempt = setupAttempts{reset: now.Add(window)}
	}
	if attempt.count >= 15 {
		return false, attempt.reset.Sub(now)
	}
	attempt.count++
	s.attempts[peer] = attempt
	return true, 0
}

type firstAdminRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	SetupCode string `json:"setup_code,omitempty"`
}

func (a *api) authSetup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, 415, "invalid_content_type", "envía la solicitud como JSON")
		return
	}
	required, err := a.auth.SetupRequired(r.Context())
	if err != nil {
		a.internalError(w, r, "check first-admin state", err)
		return
	}
	if !required {
		writeError(w, 409, "already_initialized", "la autenticación ya está configurada")
		return
	}
	if allowed, wait := a.firstAdmin.permit(a.loginLimiterKeys(r, "")[1], time.Now()); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
		writeError(w, 429, "rate_limited", "demasiados intentos; inténtalo en unos instantes")
		return
	}
	var request firstAdminRequest
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err = decodeJSON(w, r, &request); err != nil {
		writeError(w, 400, "invalid_json", "solicitud no válida")
		return
	}
	if a.setupCode != "" && subtle.ConstantTimeCompare([]byte(request.SetupCode), []byte(a.setupCode)) != 1 {
		writeError(w, 403, "setup_code_invalid", "usa el enlace o código de configuración del instalador")
		return
	}
	secure, accepted := a.browserCookieTransport(w, r)
	if !accepted {
		return
	}
	user, token, err := a.auth.CreateFirstAdmin(r.Context(), request.Username, request.Password)
	if errors.Is(err, auth.ErrSetupComplete) {
		writeError(w, 409, "already_initialized", "la autenticación ya está configurada")
		return
	}
	if err != nil {
		if writeAuthError(w, err) {
			return
		}
		a.internalError(w, r, "create first admin and session", err)
		return
	}
	if a.onFirstAdminCreated != nil {
		a.onFirstAdminCreated()
	}
	a.writeBrowserSessionCookie(w, token, secure)
	writeJSON(w, 201, map[string]any{"user": user})
}
