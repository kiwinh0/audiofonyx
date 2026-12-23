package transcode

import (
	"context"
	"errors"
	"io"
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

func TestStartOffset(t *testing.T) {
	for _, tc := range []struct {
		values  []string
		unitMS  int64
		want    int64
		invalid bool
	}{
		{nil, 1, 0, false}, {[]string{"0"}, 1, 0, false},
		{[]string{"1234"}, 1, 1234, false}, {[]string{"12"}, 1000, 12000, false},
		{[]string{""}, 1, 0, true}, {[]string{"-1"}, 1, 0, true},
		{[]string{"1e3"}, 1, 0, true}, {[]string{"+1"}, 1, 0, true},
		{[]string{"1", "2"}, 1, 0, true}, {[]string{"31536001"}, 1000, 0, true},
	} {
		got, err := StartOffset(tc.values, tc.unitMS)
		if got != tc.want || errors.Is(err, ErrInvalid) != tc.invalid {
			t.Errorf("StartOffset(%v, %d) = %d, %v", tc.values, tc.unitMS, got, err)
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

	m := &MP3{binary: fake, slots: make(chan struct{}, 2), idle: 2 * time.Second}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 2)
	for range 2 {
		go func() {
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
			finished <- m.ServeFrom(httptest.NewRecorder(), r, file, 128, 1200)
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
	m.idle = 20 * time.Millisecond
	begin := time.Now()
	if err := m.Serve(httptest.NewRecorder(), r, file, 128); !errors.Is(err, ErrConversion) || len(m.slots) != 0 || time.Since(begin) > time.Second {
		t.Fatalf("timeout returned %v after %v; slots %d", err, time.Since(begin), len(m.slots))
	}
}

func streamServer(t *testing.T, script string, idle time.Duration) (*MP3, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	fake := filepath.Join(dir, "encoder")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "audio")
	if err := os.WriteFile(input, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	m := &MP3{binary: fake, slots: make(chan struct{}, 1), idle: idle}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open(input)
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		if err := m.Serve(w, r, file, 128); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return m, server
}

func TestStreamLastsWhileBytesFlow(t *testing.T) {
	_, server := streamServer(t, `for i in 1 2 3 4 5 6 7 8; do echo 0123456; sleep 0.25; done`, time.Second)
	response, err := server.Client().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil || len(body) != 64 {
		t.Fatalf("read %d bytes, %v; want the whole stream", len(body), err)
	}
}

func TestStalledListenerFreesItsSlot(t *testing.T) {
	m, server := streamServer(t, `exec cat /dev/zero`, 300*time.Millisecond)
	response, err := server.Client().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	deadline := time.Now().Add(10 * time.Second)
	for len(m.slots) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("a listener that stopped reading still holds its slot")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
