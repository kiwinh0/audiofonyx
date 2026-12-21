package httpapi

import (
	"testing"
	"time"
)

func TestLoginLimiterBlocksAfterFailuresAndRecovers(t *testing.T) {
	limiter := newLoginLimiter()
	start := time.Now()
	key := "user:test"
	for attempt := 0; attempt < limiter.maxFails; attempt++ {
		if ok, _ := limiter.allowed(key, start); !ok {
			t.Fatalf("blocked too early at attempt %d", attempt)
		}
		limiter.fail(key, start)
	}
	if ok, wait := limiter.allowed(key, start); ok || wait <= 0 {
		t.Fatalf("allowed after %d failures: ok=%v wait=%v", limiter.maxFails, ok, wait)
	}
	if ok, _ := limiter.allowed(key, start.Add(limiter.block+time.Second)); !ok {
		t.Fatal("limiter did not recover after the block window")
	}
	limiter.reset(key)
	if ok, _ := limiter.allowed(key, start); !ok {
		t.Fatal("reset did not clear the limiter")
	}
}
