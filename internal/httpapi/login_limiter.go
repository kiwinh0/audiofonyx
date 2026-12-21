package httpapi

import (
	"net"
	"net/http"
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

func loginLimiterKeys(r *http.Request, username string) []string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return []string{"user:" + username, "ip:" + host}
}
