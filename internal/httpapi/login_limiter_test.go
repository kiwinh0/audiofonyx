package httpapi

import (
	"testing"
	"time"
)

func failLogin(t *testing.T, l *loginLimiter, key string, now time.Time) {
	t.Helper()
	if ok, _ := l.begin([]string{key}, now); !ok {
		t.Fatalf("%s was blocked too early", key)
	}
	l.finish([]string{key}, now, loginMistake)
}

// mayLogin asks without leaving a trace.
func mayLogin(l *loginLimiter, key string, now time.Time) (bool, time.Duration) {
	ok, wait := l.begin([]string{key}, now)
	if ok {
		l.finish([]string{key}, now, loginNotCounted)
	}
	return ok, wait
}

func TestLoginLimiterBlocksAfterFailuresAndRecovers(t *testing.T) {
	limiter := newLoginLimiter(5)
	start := time.Now()
	key := "user:test"
	for range limiter.maxFails {
		failLogin(t, limiter, key, start)
	}
	if ok, wait := mayLogin(limiter, key, start); ok || wait != limiter.block {
		t.Fatalf("allowed after %d failures: ok=%v wait=%v", limiter.maxFails, ok, wait)
	}
	if ok, _ := mayLogin(limiter, key, start.Add(limiter.block-time.Second)); ok {
		t.Fatal("the block ended early")
	}
	if ok, _ := mayLogin(limiter, key, start.Add(limiter.block)); !ok {
		t.Fatal("limiter did not recover after the block window")
	}
}

func TestLoginLimiterCountsChecksUnderWay(t *testing.T) {
	limiter := newLoginLimiter(5)
	now := time.Now()
	user, address := []string{"user:test"}, []string{"user:test", "ip:test"}
	failLogin(t, limiter, "user:test", now)
	for range limiter.maxFails - 1 {
		if ok, _ := limiter.begin(address, now); !ok {
			t.Fatal("refused below the limit")
		}
	}
	if ok, wait := limiter.begin(address, now); ok || wait <= 0 {
		t.Fatalf("a check above the limit: ok=%v wait=%v", ok, wait)
	}
	// The refused one took no place under the key that still had room.
	if ok, _ := mayLogin(limiter, "ip:test", now); !ok {
		t.Fatal("a refused check kept its place")
	}
	// Results that are not mistakes make room; one that is correct forgives.
	limiter.finish(address, now, loginNotCounted)
	if ok, _ := mayLogin(limiter, user[0], now); !ok {
		t.Fatal("the place was not given back")
	}
	limiter.finish(address, now, loginCorrect)
	for range limiter.maxFails - 3 {
		limiter.finish(address, now, loginNotCounted)
	}
	if len(limiter.entries) != 0 {
		t.Fatalf("entries left: %v", limiter.entries)
	}
}
