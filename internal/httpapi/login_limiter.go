package httpapi

import (
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

// loginLimiter is a small in-memory failed-login throttle. It protects both a
// username and the connecting address; a successful login clears both buckets.
type loginLimiter struct {
	mu       sync.Mutex
	entries  map[string]loginAttempt
	maxFails int
	window   time.Duration
	block    time.Duration
}

type loginAttempt struct {
	fails        int
	first        time.Time
	blockedUntil time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{
		entries: make(map[string]loginAttempt), maxFails: 5,
		window: 15 * time.Minute, block: 5 * time.Minute,
	}
}

func (l *loginLimiter) allowed(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	attempt, ok := l.entries[key]
	if !ok {
		return true, 0
	}
	if now.Before(attempt.blockedUntil) {
		return false, attempt.blockedUntil.Sub(now)
	}
	if attempt.blockedUntil.IsZero() && now.Sub(attempt.first) > l.window {
		delete(l.entries, key)
		return true, 0
	}
	return true, 0
}

func (l *loginLimiter) fail(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	// Drop expired entries so the map stays bounded by recent failures.
	for other, entry := range l.entries {
		if entry.blockedUntil.IsZero() && now.Sub(entry.first) > l.window ||
			!entry.blockedUntil.IsZero() && !now.Before(entry.blockedUntil) {
			delete(l.entries, other)
		}
	}
	attempt := l.entries[key]
	if attempt.first.IsZero() || now.Sub(attempt.first) > l.window {
		attempt = loginAttempt{first: now}
	}
	attempt.fails++
	if attempt.fails >= l.maxFails {
		attempt = loginAttempt{blockedUntil: now.Add(l.block)}
	}
	l.entries[key] = attempt
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func (a *api) loginLimiterKeys(r *http.Request, username string) []string {
	username = strings.ToLower(strings.TrimSpace(username))
	return []string{"user:" + username, "ip:" + clientAddress(r, a.proxyHops)}
}

// loginAllowed answers 429 and returns false while any of the keys is blocked.
// Every check of a password or one-time code goes through these helpers.
func (a *api) loginAllowed(w http.ResponseWriter, keys []string) bool {
	now := time.Now()
	for _, key := range keys {
		if allowed, wait := a.loginLimit.allowed(key, now); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
			writeError(w, http.StatusTooManyRequests, "rate_limited",
				"demasiados intentos de acceso; inténtalo de nuevo más tarde")
			return false
		}
	}
	return true
}

func (a *api) loginFailed(keys []string) {
	now := time.Now()
	for _, key := range keys {
		a.loginLimit.fail(key, now)
	}
}

func (a *api) loginSucceeded(keys []string) {
	for _, key := range keys {
		a.loginLimit.reset(key)
	}
}

// clientAddress returns the address that attempts are counted against. Behind a
// proxy every connection comes from the same peer, so X-Forwarded-For is used
// instead, but only as far as our own proxies wrote it: each one appends the
// address it saw, so with one proxy the last entry is the visitor and anything
// before it was sent by the client. A chain shorter than declared is not used.
func clientAddress(r *http.Request, hops int) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	chain := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if hops < 1 || len(chain) < hops {
		return host
	}
	client, err := netip.ParseAddr(strings.TrimSpace(chain[len(chain)-hops]))
	if err != nil {
		return host
	}
	return client.Unmap().String()
}
