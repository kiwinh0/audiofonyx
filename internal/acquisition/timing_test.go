package acquisition

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type timedProvider struct {
	*fakeProvider
	pause time.Duration
}

func (p timedProvider) Search(ctx context.Context, q Query) ([]Candidate, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(p.pause):
		return p.fakeProvider.Search(ctx, q)
	}
}

type timedDownload struct{ pause time.Duration }

func (p timedDownload) Download(ctx context.Context, c Candidate, dest string, progress func(int64, int64)) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(p.pause):
		return (&fakeDownloader{}).Download(ctx, c, dest, progress)
	}
}

func TestAcquisitionTimingsDistinguishProviderFallbackAndDownload(t *testing.T) {
	slow := timedProvider{&fakeProvider{name: "ytmusic", err: errors.New("synthetic slow search")}, 120 * time.Millisecond}
	good := timedProvider{&fakeProvider{name: "youtube", candidates: []Candidate{{
		URL: "https://example.test/fixture?private=values", Title: "Alpha", Artist: "Artist One", DurationMs: 200000,
	}}}, 45 * time.Millisecond}
	h := newTestHarness(t, slow, timedDownload{80 * time.Millisecond}, &fakeMedia{}, good)
	job, err := h.manager.Enqueue(h.ctx, Input{Title: "Alpha", Artist: "Artist One", DurationMs: 200000})
	if err != nil {
		t.Fatal(err)
	}
	if finished := waitForTerminal(t, h.store, job.ID); finished.State != StateReady {
		t.Fatalf("fixture failed: %+v", finished)
	}
	detail, err := h.manager.Detail(h.ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	timings := map[string]Timing{}
	for _, event := range detail.Events {
		if event.Timing != nil {
			timing := *event.Timing
			timings[timing.Phase+":"+timing.Provider] = timing
			if timing.Attempt != 1 || strings.Contains(event.Message, "private=") {
				t.Fatalf("bad or sensitive timing: %+v", event)
			}
		}
	}
	for phase, want := range map[string]int64{"provider_search:ytmusic": 120, "provider_search:youtube": 45, "download:youtube": 80, "probe:": 0, "tagging:": 0, "import:": 0, "tools:": 0, "queue_wait:": 0} {
		got, exists := timings[phase]
		if !exists || got.DurationMS < want {
			t.Errorf("%s: %+v; minimum %d ms", phase, got, want)
		}
		t.Logf("%s = %d ms", phase, got.DurationMS)
	}
	if timings["provider_search:ytmusic"].Outcome != "failed" || timings["provider_search:youtube"].Outcome != "completed" {
		t.Fatalf("provider outcomes: %+v", timings)
	}
}
