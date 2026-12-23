package acquisition

import (
	"testing"
	"time"
)

func TestSpeedMeterFollowsTheLastMoments(t *testing.T) {
	t.Parallel()
	start := time.Unix(0, 0)
	at := func(ms int) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }
	var meter speedMeter
	for _, step := range []struct {
		ms    int
		bytes int64
		want  int64
	}{
		{0, 0, 0},
		{100, 500, 0}, // Too soon to tell.
		{1000, 1000, 1000},
		{2000, 2000, 1000},
		{6000, 10000, 2000}, // The slow start is left behind.
		{6100, 10, 0},       // Another file.
		{7100, 4010, 4000},
	} {
		if got := meter.add(at(step.ms), step.bytes); got != step.want {
			t.Fatalf("at %d ms: speed = %d, want %d", step.ms, got, step.want)
		}
	}
}

func queueHarness(t *testing.T) *testHarness {
	return newTestHarness(t, &fakeProvider{name: "ytmusic", candidates: []Candidate{{
		Provider: "ytmusic", URL: "https://example.test/watch?v=a", Title: "Alpha", Artist: "Artist One", DurationMs: 200000,
	}}}, &fakeDownloader{}, &fakeMedia{})
}

func TestWantedDescribesTheRequestAndThenTheFile(t *testing.T) {
	t.Parallel()
	h := queueHarness(t)
	updates, stop := h.manager.Subscribe()
	defer stop()
	wanted, err := h.manager.Enqueue(h.ctx, Input{
		Title: "Alpha", Artist: "Artist One", DurationMs: 200000,
		CoverURL: "https://cdn-images.dzcdn.net/images/cover/x/250x250.jpg", Year: "2024",
	})
	if err != nil {
		t.Fatal(err)
	}
	if wanted.CoverURL == "" || wanted.Year != "2024" || wanted.SizeBytes != 0 {
		t.Fatalf("queued = %+v", wanted)
	}
	if finished := waitForTerminal(t, h.store, wanted.ID); finished.Codec != "aac" || finished.SizeBytes != int64(len("downloaded audio")) {
		t.Fatalf("finished = %+v", finished)
	}
	var transferred, ready bool
	for timeout := time.After(5 * time.Second); !ready; {
		select {
		case update := <-updates:
			item := update.Wanted
			transferred = transferred || (item.State == StateDownloading && item.DownloadedBytes == 100 && item.TotalBytes == 100)
			ready = item.State == StateReady
			if ready && (item.SizeBytes == 0 || item.Codec != "aac") {
				t.Fatalf("the last update does not describe the file: %+v", item)
			}
		case <-timeout:
			t.Fatal("no final update")
		}
	}
	if !transferred {
		t.Fatal("no update carried the bytes received")
	}
}

func TestOnlyCatalogueCoversAndRealYearsAreKept(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]bool{
		"https://coverartarchive.org/release/x/front-250": true,
		"https://e-cdns-images.dzcdn.net/images/x.jpg":    true,
		"http://e-cdns-images.dzcdn.net/images/x.jpg":     false,
		"https://dzcdn.net.example.test/x.jpg":            false,
		"https://evildzcdn.net/x.jpg":                     false,
		"https://user@coverartarchive.org/x":              false,
		"https://coverartarchive.org:8443/x":              false,
		"javascript:alert(1)":                             false,
		"":                                                false,
	} {
		input, err := normalizeInput(Input{Title: "Alpha", CoverURL: raw})
		if err != nil {
			t.Fatalf("%q: a cover must never refuse a request: %v", raw, err)
		}
		if got := input.CoverURL != ""; got != want {
			t.Errorf("%q kept = %v, want %v", raw, got, want)
		}
	}
	for year, want := range map[string]string{"1999": "1999", "99": "", "abcd": "", "2024-01-01": ""} {
		if input, _ := normalizeInput(Input{Title: "Alpha", Year: year}); input.Year != want {
			t.Errorf("year %q = %q, want %q", year, input.Year, want)
		}
	}
}

func TestPausedQueueWaitsAndGoesOn(t *testing.T) {
	t.Parallel()
	h := queueHarness(t)
	updates, stop := h.manager.Subscribe()
	defer stop()
	if err := h.manager.SetPaused(h.ctx, true); err != nil {
		t.Fatal(err)
	}
	if update := <-updates; update.Type != UpdateQueue || !update.Paused {
		t.Fatalf("update = %+v", update)
	}
	wanted, err := h.manager.Enqueue(h.ctx, Input{Title: "Alpha", Artist: "Artist One", DurationMs: 200000})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if current, err := h.store.Get(h.ctx, wanted.ID); err != nil || current.State != StateQueued {
		t.Fatalf("a paused queue started a song: %+v %v", current, err)
	}
	// Another store on the same database stands for the next start.
	if paused, err := NewStore(h.db).Paused(h.ctx); err != nil || !paused {
		t.Fatalf("paused = %v %v", paused, err)
	}
	if err := h.manager.SetPaused(h.ctx, false); err != nil {
		t.Fatal(err)
	}
	if finished := waitForTerminal(t, h.store, wanted.ID); finished.State != StateReady {
		t.Fatalf("finished = %+v", finished)
	}
}
