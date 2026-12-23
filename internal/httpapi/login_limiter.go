package httpapi

import (
	"context"
	"errors"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

// loginLimiter is a small in-memory failed-login throttle. It protects both a
// username and the connecting address; a successful login clears both buckets.
type loginLimiter struct {
	mu       sync.Mutex
	entries  map[string]loginBucket
	maxFails int
	window   time.Duration
	block    time.Duration
}

type loginBucket struct {
	fails int
	// pending counts the checks under way. Each one may turn out to be a
	// mistake, so it takes a place until its result is known.
	pending      int
	first        time.Time
	blockedUntil time.Time
}

type loginResult int

const (
	loginNotCounted loginResult = iota
	loginMistake
	loginCorrect
)

func newLoginLimiter(maxFails int) *loginLimiter {
	return &loginLimiter{
		entries: make(map[string]loginBucket), maxFails: maxFails,
		window: 15 * time.Minute, block: 5 * time.Minute,
	}
}

// bucket returns the state of key without mistakes that are too old to count.
func (l *loginLimiter) bucket(key string, now time.Time) loginBucket {
	bucket := l.entries[key]
	expired := now.Sub(bucket.first) > l.window
	if !bucket.blockedUntil.IsZero() {
		expired = !now.Before(bucket.blockedUntil)
	}
	if expired {
		return loginBucket{pending: bucket.pending}
	}
	return bucket
}

// begin takes a place under every key, or none and how long to wait. Each
// begin that succeeds needs one finish.
func (l *loginLimiter) begin(keys []string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range keys {
		bucket := l.bucket(key, now)
		if !bucket.blockedUntil.IsZero() {
			return false, bucket.blockedUntil.Sub(now)
		}
		if bucket.fails+bucket.pending >= l.maxFails {
			return false, time.Second
		}
	}
	for _, key := range keys {
		bucket := l.bucket(key, now)
		bucket.pending++
		l.entries[key] = bucket
	}
	return true, 0
}

func (l *loginLimiter) finish(keys []string, now time.Time, result loginResult) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range keys {
		bucket := l.bucket(key, now)
		bucket.pending--
		switch result {
		case loginMistake:
			if bucket.fails == 0 {
				bucket.first = now
			}
			bucket.fails++
			if bucket.fails >= l.maxFails {
				bucket.blockedUntil = now.Add(l.block)
			}
		case loginCorrect:
			bucket = loginBucket{pending: bucket.pending}
		}
		l.entries[key] = bucket
	}
	// Drop what no longer counts so the map stays bounded by recent failures.
	for key := range l.entries {
		if l.bucket(key, now) == (loginBucket{}) {
			delete(l.entries, key)
		}
	}
}

func (a *api) loginLimiterKeys(r *http.Request, username string) []string {
	username = strings.ToLower(strings.TrimSpace(username))
	return []string{"user:" + username, "ip:" + clientAddress(r, a.proxyHops)}
}

// subsonicSignIn limits the passwords guessed through OpenSubsonic. Its clients
// send the password with every request, so it counts apart from the web sign-in
// and by address and name together: one player with an old password must not
// shut out the rest of the house.
func (a *api) subsonicSignIn(r *http.Request, username string) (func(error), bool) {
	keys := []string{strings.Join(a.loginLimiterKeys(r, username), " ")}
	if allowed, _ := a.subsonicLimit.begin(keys, time.Now()); !allowed {
		return nil, false
	}
	return func(err error) {
		result := loginNotCounted
		if err == nil {
			result = loginCorrect
		} else if subsonic.IsWrongPassword(err) {
			result = loginMistake
		}
		a.subsonicLimit.finish(keys, time.Now(), result)
	}, true
}

// subsonicAccountSignIn accepts the account's own password from OpenSubsonic
// clients that send it. Two-factor accounts still need a compatibility
// credential, since these clients cannot ask for a code.
func (a *api) subsonicAccountSignIn(ctx context.Context, username, password string) (string, string, bool, error) {
	user, err := a.auth.AuthenticateClient(ctx, username, password)
	if errors.Is(err, auth.ErrInvalidCredentials) || errors.Is(err, auth.ErrTOTPRequired) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return user.ID, user.Username, true, nil
}

// loginAttempt is one check of a password, a one-time code or a passkey.
type loginAttempt struct {
	limiter *loginLimiter
	keys    []string
	done    bool
}

// beginLogin answers 429 and returns nil while any of the keys is blocked.
// Every check of a password or one-time code starts here and defers end.
func (a *api) beginLogin(w http.ResponseWriter, keys []string) *loginAttempt {
	if allowed, wait := a.loginLimit.begin(keys, time.Now()); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
		writeError(w, http.StatusTooManyRequests, "rate_limited",
			"demasiados intentos de acceso; inténtalo de nuevo más tarde")
		return nil
	}
	return &loginAttempt{limiter: a.loginLimit, keys: keys}
}

func (t *loginAttempt) finish(result loginResult) {
	if !t.done {
		t.done = true
		t.limiter.finish(t.keys, time.Now(), result)
	}
}

func (t *loginAttempt) failed()    { t.finish(loginMistake) }
func (t *loginAttempt) succeeded() { t.finish(loginCorrect) }

// end gives the place back when nothing was decided, such as a missing
// one-time code or a database error.
func (t *loginAttempt) end() { t.finish(loginNotCounted) }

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
