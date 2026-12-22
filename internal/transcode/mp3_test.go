package transcode

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRequest(t *testing.T) {
	for _, test := range []struct {
		format, limit string
		want          int
		invalid       bool
	}{
		{"", "", 0, false}, {"", "0", 0, false}, {"raw", "48", 0, false},
		{"mp3", "", 128, false}, {"mp3", "0", 128, false}, {"", "150", 128, false},
		{"mp3", "192", 192, false}, {"mp3", "999", 320, false},
		{"", "31", 0, true}, {"", "-1", 0, true}, {"", "64k", 0, true},
		{"aac", "96", 0, true},
	} {
		got, err := Request(test.format, test.limit)
		if got != test.want || errors.Is(err, ErrInvalid) != test.invalid {
			t.Errorf("Request(%q, %q) = %d, %v", test.format, test.limit, got, err)
		}
	}
}

func TestBoundedWorkersReleaseOnCancelAndTimeout(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "slow-encoder")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec /bin/sleep 120\n"), 0700); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "audio")
	if err := os.WriteFile(input, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	m := &MP3{binary: fake, slots: make(chan struct{}, 2), timeout: 2 * time.Second}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 2)
	for range 2 {
		go func() {
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
			finished <- m.Serve(httptest.NewRecorder(), r, file, 128)
		}()
	}
	deadline := time.Now().Add(time.Second)
	for len(m.slots) < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(m.slots) != 2 {
		t.Fatal("two workers did not acquire slots")
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := m.Serve(httptest.NewRecorder(), r, file, 128); !errors.Is(err, ErrBusy) {
		t.Fatalf("overflow = %v", err)
	}
	cancel()
	for range 2 {
		select {
		case err := <-finished:
			if !errors.Is(err, ErrConversion) {
				t.Fatalf("cancelled worker = %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("cancelled worker did not stop")
		}
	}
	m.timeout = 20 * time.Millisecond
	begin := time.Now()
	if err := m.Serve(httptest.NewRecorder(), r, file, 128); !errors.Is(err, ErrConversion) || len(m.slots) != 0 || time.Since(begin) > time.Second {
		t.Fatalf("timeout returned %v after %v; slots %d", err, time.Since(begin), len(m.slots))
	}
}
