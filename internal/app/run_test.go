package app

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/config"
)

// A restore whose backup was deleted must not keep the server from starting.
func TestRunStartsWhenTheBackupToRestoreIsMissing(t *testing.T) {
	cfg := config.Default()
	cfg.DataDir = t.TempDir()
	marker := filepath.Join(cfg.DataDir, "restore-pending.json")
	if err := os.WriteFile(marker, []byte(`{"backup":"gone.db"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.HTTPAddr = listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- Run(ctx, cfg) }()
	for {
		response, err := http.Get("http://" + cfg.HTTPAddr + "/healthz")
		if err == nil {
			_ = response.Body.Close()
			break
		}
		select {
		case err := <-stopped:
			t.Fatalf("the server did not start: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel()
	if err := <-stopped; err != nil {
		t.Fatalf("stop: %v", err)
	}
}
