package acquisition

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func musicFixture(t *testing.T, mode string) *YTMusicProvider {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fixture requires a POSIX shell")
	}
	dir := t.TempDir()
	t.Setenv("AUDIOFONYX_TEST_MUSIC_CALLS", filepath.Join(dir, "calls"))
	t.Setenv("AUDIOFONYX_TEST_MUSIC_MODE", mode)
	bin := filepath.Join(dir, "yt-dlp")
	const fixture = `#!/bin/sh
set -eu
case "$*" in
  *--flat-playlist*)
    echo flat >> "$AUDIOFONYX_TEST_MUSIC_CALLS"
    case "$AUDIOFONYX_TEST_MUSIC_MODE" in
      cancel|timeout) exec sleep 30 ;;
      partial)
        echo '{"_type":"url","id":"AAAAAAAAAAA","title":"Signal","duration":180}'
        exit 1 ;;
      miss)
        sleep 0.02
        echo '{"_type":"url","id":"AAAAAAAAAAA","title":"Unrelated","duration":180}'
        echo '{"_type":"url","id":"BBBBBBBBBBB","title":"Signal (Live)","duration":180}'
        exit 0 ;;
    esac
    echo '{"_type":"url","id":"AAAAAAAAAAA","title":"Signal","channel":"Singers","duration":180,"url":"https://untrusted.invalid/watch?v=wrong"}'
    echo '{"_type":"url","id":"AAAAAAAAAAA","title":"Signal","duration":180}'
    echo '{"_type":"url","id":"BBBBBBBBBBB","title":"Signal"}'
    echo '{"_type":"url","id":"CCCCCCCCCCC","title":"Signal","channel":"Other","duration":300}'
    ;;
  *'watch?v=AAAAAAAAAAA'*)
    echo full-A >> "$AUDIOFONYX_TEST_MUSIC_CALLS"
    case "$AUDIOFONYX_TEST_MUSIC_MODE" in
      mismatch) echo '{"id":"ZZZZZZZZZZZ","title":"Signal","artist":"Singers","duration":180}' ;;
      reject) echo '{"id":"AAAAAAAAAAA","title":"Signal","artist":"Another artist","duration":180}' ;;
      blocked) exit 1 ;;
      *) echo '{"id":"AAAAAAAAAAA","title":"Signal","artist":"Singers","duration":180}' ;;
    esac
    ;;
  *'watch?v=BBBBBBBBBBB'*)
    echo full-B >> "$AUDIOFONYX_TEST_MUSIC_CALLS"
    case "$AUDIOFONYX_TEST_MUSIC_MODE" in
      reject) echo '{"id":"BBBBBBBBBBB","title":"Signal","artist":"Singers","duration":245}' ;;
      *) echo '{"id":"BBBBBBBBBBB","title":"Signal","artist":"Singers","duration":180}' ;;
    esac
    ;;
  *'/search?q='*)
    echo old-full-page >> "$AUDIOFONYX_TEST_MUSIC_CALLS"
    sleep 0.36
    echo '{"id":"AAAAAAAAAAA","title":"Unrelated","artist":"Singers","duration":180,"webpage_url":"https://music.youtube.com/watch?v=AAAAAAAAAAA"}'
    ;;
  *) exit 88 ;;
esac
`
	if err := os.WriteFile(bin, []byte(fixture), 0700); err != nil {
		t.Fatal(err)
	}
	return NewYTMusicProvider(NewYTDLP(bin))
}

func expectMusicCalls(t *testing.T, want string) {
	t.Helper()
	data, err := os.ReadFile(os.Getenv("AUDIOFONYX_TEST_MUSIC_CALLS"))
	if err != nil || strings.TrimSpace(string(data)) != want {
		t.Fatalf("calls = %q, err = %v, want %q", data, err, want)
	}
}

func TestYTMusicAutoUsesFullMetadataFromCanonicalVideo(t *testing.T) {
	for _, test := range []struct {
		mode, calls, id string
		wantErr         error
	}{
		{"exact", "flat\nfull-A", "AAAAAAAAAAA", nil},
		{"mismatch", "flat\nfull-A\nfull-B", "BBBBBBBBBBB", nil},
		{"reject", "flat\nfull-A\nfull-B", "", errYTMusicSearchIncomplete},
		{"blocked", "flat\nfull-A", "", errYTMusicSearchIncomplete},
		{"partial", "flat", "", errYTMusicSearchIncomplete},
	} {
		t.Run(test.mode, func(t *testing.T) {
			p := musicFixture(t, test.mode)
			query := Query{Title: "Signal", Artist: "Singers", DurationMs: 180000}
			result, err := p.SearchAutomatic(context.Background(), query)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("result = %#v, error = %v, want %v", result, err, test.wantErr)
			}
			if test.id == "" {
				if len(result) != 0 {
					t.Fatalf("unverified result = %#v", result)
				}
			} else if len(result) != 1 || result[0].ProviderID != test.id ||
				result[0].URL != "https://music.youtube.com/watch?v="+test.id || result[0].DurationMs != 180000 {
				t.Fatalf("result = %#v", result)
			}
			expectMusicCalls(t, test.calls)
		})
	}
}

func TestYTMusicAutoTimesOutWithoutCancelingParent(t *testing.T) {
	p := musicFixture(t, "timeout")
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	if result, err := p.searchAutomatic(parent, Query{Title: "Signal"}, 350*time.Millisecond); len(result) != 0 ||
		!errors.Is(err, errYTMusicSearchTimeout) || parent.Err() != nil {
		t.Fatalf("result = %#v, error = %v, parent = %v", result, err, parent.Err())
	}
	expectMusicCalls(t, "flat")
}

func TestYTMusicAutoDistinguishesCallerCancellation(t *testing.T) {
	p := musicFixture(t, "cancel")
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := p.SearchAutomatic(parent, Query{Title: "Signal"})
		done <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(os.Getenv("AUDIOFONYX_TEST_MUSIC_CALLS")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("flat subprocess did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("flat subprocess did not stop after cancellation")
	}
	expectMusicCalls(t, "flat")
}

func TestYTMusicAutoMissSkipsExpansionAndManualSearchIsUnchanged(t *testing.T) {
	p := musicFixture(t, "miss")
	query := Query{Title: "Signal", Artist: "Singers", DurationMs: 180000}
	started := time.Now()
	if result, err := p.SearchAutomatic(context.Background(), query); len(result) != 0 || err != nil {
		t.Fatalf("automatic result = %#v, error = %v", result, err)
	}
	automatic := time.Since(started)
	started = time.Now()
	if result, err := p.Search(context.Background(), query); len(result) != 1 || err != nil {
		t.Fatalf("manual result = %#v, error = %v", result, err)
	}
	t.Logf("synthetic staged no-match %s; full-page baseline %s", automatic, time.Since(started))
	expectMusicCalls(t, "flat\nold-full-page")
}

type shortMusicBudget struct{ *YTMusicProvider }

func (p shortMusicBudget) SearchAutomatic(ctx context.Context, query Query) ([]Candidate, error) {
	return p.searchAutomatic(ctx, query, 150*time.Millisecond)
}

func TestYTMusicAutoWorkerFallsBackAfterTimeout(t *testing.T) {
	music := shortMusicBudget{musicFixture(t, "timeout")}
	youtube := &fakeProvider{name: "youtube", candidates: []Candidate{{
		URL: "https://example.test/fixture", Title: "Signal", Artist: "Singers", DurationMs: 200000,
	}}}
	soundCloud := &fakeProvider{name: "soundcloud", err: errors.New("unnecessary final provider")}
	h := newTestHarness(t, music, &fakeDownloader{}, &fakeMedia{}, youtube, soundCloud)
	job, err := h.manager.Enqueue(h.ctx, Input{Title: "Signal", Artist: "Singers", DurationMs: 200000})
	if err != nil {
		t.Fatal(err)
	}
	if finished := waitForTerminal(t, h.store, job.ID); finished.State != StateReady || finished.Attempts != 0 {
		t.Fatalf("job did not succeed on first attempt: %+v", finished)
	}
	detail, err := h.manager.Detail(h.ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	outcomes := map[string]string{}
	for _, event := range detail.Events {
		if timing := event.Timing; timing != nil && timing.Phase == "provider_search" {
			outcomes[timing.Provider] = timing.Outcome
		}
	}
	if len(outcomes) != 2 || outcomes["ytmusic"] != "timed_out" || outcomes["youtube"] != "completed" {
		t.Fatalf("search outcomes = %+v", outcomes)
	}
	expectMusicCalls(t, "flat")
}

func TestYTMusicAutoWorkerRetriesIncompleteButNotDefinitiveNoMatch(t *testing.T) {
	for _, test := range []struct {
		mode, calls, outcome string
		attempts             int
	}{
		{"timeout", "flat\nflat", "timed_out", 2},
		{"blocked", "flat\nfull-A\nflat\nfull-A", "incomplete", 2},
		{"miss", "flat", "completed", 1},
	} {
		t.Run(test.mode, func(t *testing.T) {
			music := shortMusicBudget{musicFixture(t, test.mode)}
			youtube := &fakeProvider{name: "youtube", candidates: []Candidate{{
				URL: "https://example.test/live", Title: "Signal (Live)", Artist: "Singers", DurationMs: 200000,
			}}}
			h := newTestHarness(t, music, &fakeDownloader{}, &fakeMedia{}, youtube)
			job, err := h.manager.Enqueue(h.ctx, Input{Title: "Signal", Artist: "Singers", DurationMs: 200000})
			if err != nil {
				t.Fatal(err)
			}
			if finished := waitForTerminal(t, h.store, job.ID); finished.State != StateFailed || finished.Attempts != test.attempts {
				t.Fatalf("job did not fail after %d attempts: %+v", test.attempts, finished)
			}
			detail, err := h.manager.Detail(h.ctx, job.ID)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, event := range detail.Events {
				if timing := event.Timing; timing != nil && timing.Phase == "provider_search" && timing.Provider == "ytmusic" {
					count++
					if timing.Outcome != test.outcome {
						t.Fatalf("provider timing = %+v", timing)
					}
				}
			}
			if count != test.attempts {
				t.Fatalf("provider search timing count = %d, want %d", count, test.attempts)
			}
			expectMusicCalls(t, test.calls)
		})
	}
}
