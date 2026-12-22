//go:build unix

package acquisition

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDownloadStopsAfterOversizedProgressLine(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "yt-dlp")
	// Saturate stdout with a line larger than the parser limit. The producer
	// also waits after the burst so closing stdout alone cannot make it exit.
	script := "#!/bin/sh\nhead -c 4194304 /dev/zero || :\nsleep 30 &\nwait\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := NewYTDLP(bin).Download(ctx, Candidate{URL: "https://example.test/fixture"}, dir, nil)
	if err == nil || !strings.Contains(err.Error(), "read yt-dlp progress") {
		t.Fatalf("want immediate progress parse failure, not attempt timeout: %v", err)
	}
	if ctx.Err() != nil {
		t.Fatalf("downloader waited for the outer deadline: %v", ctx.Err())
	}
}
