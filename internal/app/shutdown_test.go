package app

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestStopServerClosesRequestsThatOutliveTheGracePeriod(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, finished := make(chan struct{}), make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(finished)
	})}
	go func() { _ = server.Serve(listener) }()
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err == nil {
			_ = response.Body.Close()
		}
	}()
	<-started
	if err := stopServer(server, 50*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatalf("stopServer: %v", err)
	}
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("the open request was not closed")
	}
}

func TestShutdownDoesNotWaitForeverForBackgroundWork(t *testing.T) {
	var work sync.WaitGroup
	release := make(chan struct{})
	work.Go(func() { <-release })
	defer close(release)
	start := time.Now()
	waitFor(&work, 50*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if waited := time.Since(start); waited < 50*time.Millisecond || waited > 5*time.Second {
		t.Fatalf("waited %v", waited)
	}
}
