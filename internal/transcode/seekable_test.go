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

func TestSeekableCancellationReleasesCacheAndEncoder(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "encoder")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec /bin/sleep 120\n"), 0700); err != nil {
		t.Fatal(err)
	}
	input, err := os.Open(fake)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	m := &MP3{binary: fake, slots: make(chan struct{}, 1)}
	m.EnableSeekable(dir)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	done := make(chan error, 1)
	go func() { done <- m.ServeSeekable(res, req, input, 96, 1000) }()
	deadline := time.Now().Add(time.Second)
	for len(m.slots) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(m.slots) != 1 {
		t.Fatal("encoding did not start")
	}
	if err := m.ServeSeekable(httptest.NewRecorder(), req, input, 96, 1000); !errors.Is(err, ErrBusy) {
		t.Fatalf("concurrent build: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled encoding unexpectedly succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not release stalled worker")
	}
	if len(m.slots) != 0 || m.seek.file != nil || res.Body.Len() != 0 {
		t.Fatal("cancel left a partially usable artifact")
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary artifact leaked: %v, %v", files, err)
	}
	if err := m.ServeSeekable(httptest.NewRecorder(), req, input, 96, maxSeekDuration+1); !errors.Is(err, ErrSeekableLimit) {
		t.Fatalf("duration cap: %v", err)
	}
}
