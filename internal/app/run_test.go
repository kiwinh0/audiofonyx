package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/database"
)

func testConfig(t *testing.T) config.Config {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	cfg := config.Default()
	cfg.DataDir, cfg.HTTPAddr = t.TempDir(), listener.Addr().String()
	return cfg
}

// runUntil starts the server, waits for ready and returns once it has stopped.
func runUntil(t *testing.T, cfg config.Config, ready func() bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- Run(ctx, cfg) }()
	for !ready() {
		select {
		case err := <-stopped:
			t.Fatalf("the server stopped too early: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
	}
	cancel()
	if err := <-stopped; err != nil {
		t.Fatalf("stop: %v", err)
	}
}

// A restore whose backup was deleted must not keep the server from starting.
func TestRunStartsWhenTheBackupToRestoreIsMissing(t *testing.T) {
	cfg := testConfig(t)
	marker := filepath.Join(cfg.DataDir, "restore-pending.json")
	if err := os.WriteFile(marker, []byte(`{"backup":"gone.db"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	runUntil(t, cfg, func() bool {
		response, err := http.Get("http://" + cfg.HTTPAddr + "/healthz")
		if err != nil {
			return false
		}
		return response.Body.Close() == nil
	})
}

// The process may be replaced right after Run returns, so a download it started
// has to be over by then, folder and all, and not only told to stop.
func TestRunLeavesNoDownloadBehind(t *testing.T) {
	cfg := testConfig(t)
	bin := t.TempDir()
	pidFile := filepath.Join(bin, "pid")
	script := "#!/bin/sh\ncase \"$*\" in --version) echo 2026.01.01; exit ;; esac\necho $$ > '" + pidFile + ".new'\nmv '" + pidFile + ".new' '" + pidFile + "'\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	// A download only starts with ffmpeg and ffprobe at hand, which the machine
	// may not have.
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	db, err := database.Open(t.Context(), filepath.Join(cfg.DataDir, "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = acquisition.NewStore(db.DB).Create(t.Context(), acquisition.Input{SourceURL: "https://example.com/track"})
	if err := errors.Join(err, db.Close()); err != nil {
		t.Fatal(err)
	}

	var pid int
	runUntil(t, cfg, func() bool {
		raw, err := os.ReadFile(pidFile)
		if err != nil {
			return false
		}
		pid, err = strconv.Atoi(strings.TrimSpace(string(raw)))
		return err == nil
	})
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("the download is still there: %v", err)
	}
	if left, err := filepath.Glob(filepath.Join(cfg.DataDir, ".attempt-tools-*")); err != nil || len(left) != 0 {
		t.Errorf("its folder is still there: %v %v", left, err)
	}
}
