//go:build unix

package acquisition

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKilledRunLeavesNoTemporaryFiles(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "yt-dlp")
	mark := filepath.Join(t.TempDir(), "unpacked")
	script := "#!/bin/sh\nmkdir \"$TMPDIR/_MEI\" && echo \"$TMPDIR\" > " + mark + "\nexec sleep 30\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	y := NewYTDLP(bin)
	y.TempRoot = filepath.Join(t.TempDir(), "tmp")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		_, err := y.Resolve(ctx, "https://example.test/watch")
		finished <- err
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if data, err := os.ReadFile(mark); err == nil && len(data) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the run did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("the run did not stop")
	}
	left, err := os.ReadDir(y.TempRoot)
	if err != nil || len(left) != 0 {
		t.Fatalf("left %v, err = %v", left, err)
	}
}
