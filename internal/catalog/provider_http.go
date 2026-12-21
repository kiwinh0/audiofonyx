package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxProviderResponse = 8 << 20

var errTransientProvider = errors.New("temporary catalogue provider failure")

type providerRequest struct {
	done    chan struct{}
	cancel  context.CancelFunc
	waiters int
	body    []byte
	err     error
}

// providerHTTP coordinates every request made by one catalogue provider.
type providerHTTP struct {
	name      string
	baseURL   string
	userAgent string
	client    *http.Client
	cache     *ResponseCache
	interval  time.Duration
	now       func() time.Time
	wait      func(context.Context, time.Duration) error

	gate      chan struct{}
	nextStart time.Time // Protected by gate.
	cooldown  time.Time // Protected by gate.
	mu        sync.Mutex
	flights   map[string]*providerRequest
}

func newProviderHTTP(name, baseURL, userAgent string, client *http.Client, cache *ResponseCache, interval time.Duration) *providerHTTP {
	return &providerHTTP{
		name: name, baseURL: strings.TrimRight(baseURL, "/"), userAgent: userAgent,
		client: client, cache: cache, interval: interval, now: time.Now, wait: waitForProvider,
		gate: make(chan struct{}, 1), flights: make(map[string]*providerRequest),
	}
}

func waitForProvider(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

func (p *providerHTTP) get(ctx context.Context, path string, ttl time.Duration, validate func([]byte) error) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := p.baseURL + path
	p.mu.Lock()
	flight := p.flights[key]
	if flight == nil {
		if len(p.flights) >= 128 {
			p.mu.Unlock()
			return nil, fmt.Errorf("%w: %s has too many pending requests", ErrUpstream, p.name)
		}
		// The lifetime of the shared request belongs to all its waiters, not to the first one.
		workCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		flight = &providerRequest{done: make(chan struct{}), cancel: cancel}
		p.flights[key] = flight
		go p.run(workCtx, key, ttl, validate, flight)
	}
	flight.waiters++
	p.mu.Unlock()

	select {
	case <-ctx.Done():
		p.mu.Lock()
		flight.waiters--
		if flight.waiters == 0 && p.flights[key] == flight {
			delete(p.flights, key)
			flight.cancel()
		}
		p.mu.Unlock()
		return nil, ctx.Err()
	case <-flight.done:
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return flight.body, flight.err
	}
}

func (p *providerHTTP) run(ctx context.Context, key string, ttl time.Duration, validate func([]byte) error, flight *providerRequest) {
	defer flight.cancel()
	body := p.cache.get(ctx, p.name, key, p.now())
	var err error
	if body == nil {
		body, err = p.fetch(ctx, key, validate)
		if err == nil {
			p.cache.put(ctx, p.name, key, body, p.now(), ttl)
		}
	}
	p.mu.Lock()
	flight.body, flight.err = body, err
	if p.flights[key] == flight {
		delete(p.flights, key)
	}
	close(flight.done)
	p.mu.Unlock()
}

func (p *providerHTTP) fetch(ctx context.Context, target string, validate func([]byte) error) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case p.gate <- struct{}{}:
	}
	defer func() { <-p.gate }()

	now := p.now()
	if now.Before(p.cooldown) {
		return nil, fmt.Errorf("%w: %w: %s paused until %s", ErrUpstream, errTransientProvider, p.name, p.cooldown.UTC().Format(time.RFC3339))
	}
	if err := p.wait(ctx, p.nextStart.Sub(now)); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", p.userAgent)
	p.nextStart = p.now().Add(p.interval)
	res, err := p.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			var networkErr net.Error
			if errors.As(requestErr.Err, &networkErr) || errors.Is(requestErr.Err, io.EOF) ||
				errors.Is(requestErr.Err, io.ErrUnexpectedEOF) || errors.Is(requestErr.Err, io.ErrClosedPipe) {
				return nil, fmt.Errorf("%w: %w: %s: %v", ErrUpstream, errTransientProvider, p.name, err)
			}
		}
		return nil, fmt.Errorf("%w: %s: %v", ErrUpstream, p.name, err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusServiceUnavailable {
		now = p.now()
		p.cooldown = retryDeadline(res.Header.Get("Retry-After"), now)
		return nil, fmt.Errorf("%w: %w: %s HTTP %d", ErrUpstream, errTransientProvider, p.name, res.StatusCode)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: %s HTTP %d", ErrUpstream, p.name, res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxProviderResponse+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %s: %v", ErrUpstream, p.name, err)
	}
	if len(body) > maxProviderResponse || !json.Valid(body) {
		return nil, fmt.Errorf("%w: %s returned an invalid response", ErrUpstream, p.name)
	}
	if validate != nil {
		if err := validate(body); err != nil {
			return nil, err
		}
	}
	return body, nil
}

func retryDeadline(header string, now time.Time) time.Time {
	header = strings.TrimSpace(header)
	if seconds, err := strconv.ParseUint(header, 10, 64); err == nil {
		const maxUnix = int64(253402300799) // 9999-12-31T23:59:59Z.
		if seconds > uint64(maxUnix-now.Unix()) {
			return time.Unix(maxUnix, 0)
		}
		return time.Unix(now.Unix()+int64(seconds), int64(now.Nanosecond()))
	}
	if date, err := http.ParseTime(header); err == nil {
		return date
	}
	return now.Add(30 * time.Second)
}
