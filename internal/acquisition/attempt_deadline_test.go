package acquisition

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/library"
)

type deadlineDownloader struct {
	started  chan string
	stopHeld chan struct{}
}

func (d deadlineDownloader) Download(ctx context.Context, candidate Candidate, dir string, progress func(int64, int64)) (string, error) {
	d.started <- candidate.Title
	if candidate.Title == "Hold" {
		<-ctx.Done()
		close(d.stopHeld)
		return "", ctx.Err()
	}
	return (&fakeDownloader{}).Download(ctx, candidate, dir, progress)
}

type deadlineProvider struct{}

func (deadlineProvider) Name() string { return "fixture" }
func (deadlineProvider) Search(_ context.Context, q Query) ([]Candidate, error) {
	return []Candidate{{ProviderID: q.Title, URL: "https://fixture.invalid/test", Title: q.Title,
		Artist: "Fixture", Album: "Example", DurationMs: 200000}}, nil
}

func configureDeadlineFixture(f *importFixture) deadlineDownloader {
	download := deadlineDownloader{started: make(chan string, 4), stopHeld: make(chan struct{})}
	f.manager.providers = []SearchProvider{deadlineProvider{}}
	f.manager.downloader = download
	f.manager.media = &fakeMedia{}
	return download
}

func waitOn[T any](t *testing.T, events <-chan T) T {
	t.Helper()
	select {
	case event := <-events:
		return event
	case <-time.After(5 * time.Second):
		t.Fatal("event did not arrive")
		var zero T
		return zero
	}
}

func startDeadlineWorker(t *testing.T, f *importFixture) (context.CancelFunc, <-chan struct{}) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.manager.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		waitOn(t, done)
	})
	return cancel, done
}

func TestAttemptDeadlineReleasesQueueAndPersistsBackoff(t *testing.T) {
	f := newImportFixture(t)
	download := configureDeadlineFixture(f)
	f.manager.attemptTimeout = 250 * time.Millisecond
	f.manager.retryBase = time.Minute
	first, err := f.store.Create(t.Context(), Input{Title: "Hold", Artist: "Fixture", DurationMs: 200000})
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.store.Create(t.Context(), Input{Title: "Next", Artist: "Fixture", DurationMs: 200000})
	if err != nil {
		t.Fatal(err)
	}
	startDeadlineWorker(t, f)
	if got := waitOn(t, download.started); got != "Hold" {
		t.Fatalf("first download = %q", got)
	}
	waitOn(t, download.stopHeld)
	if got := waitOn(t, download.started); got != "Next" {
		t.Fatalf("next download = %q", got)
	}
	ready := waitForTerminal(t, f.store, second.ID)
	if ready.State != StateReady || ready.TrackID == "" {
		t.Fatalf("next download = %+v", ready)
	}
	timedOut, err := f.store.Detail(t.Context(), first.ID)
	if err != nil || timedOut.State != StateQueued || timedOut.Attempts != 1 ||
		timedOut.NextAttemptAt == nil || *timedOut.NextAttemptAt <= time.Now().Unix() ||
		!strings.Contains(timedOut.Error, "tiempo máximo del intento") {
		t.Fatalf("timed-out job = %+v, err=%v", timedOut, err)
	}
	retries := 0
	for _, event := range timedOut.Events {
		if strings.Contains(event.Message, "tiempo máximo del intento") {
			retries++
		}
	}
	if retries != 1 {
		t.Fatalf("number of recorded timeout retries = %d, want 1", retries)
	}
}

func TestCancellationAndShutdownDoNotBecomeAttemptTimeouts(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		name := "cancel"
		if shutdown {
			name = "shutdown"
		}
		t.Run(name, func(t *testing.T) {
			f := newImportFixture(t)
			download := configureDeadlineFixture(f)
			f.manager.attemptTimeout = time.Minute
			job, err := f.store.Create(t.Context(), Input{Title: "Hold", Artist: "Fixture", DurationMs: 200000})
			if err != nil {
				t.Fatal(err)
			}
			cancel, done := startDeadlineWorker(t, f)
			waitOn(t, download.started)
			if shutdown {
				cancel()
				waitOn(t, done)
			} else {
				if err := f.manager.Cancel(t.Context(), job.ID); err != nil {
					t.Fatal(err)
				}
				waitOn(t, download.stopHeld)
			}
			got, err := f.store.Get(t.Context(), job.ID)
			expected := StateCancelled
			if shutdown {
				expected = StateDownloading
			}
			if err != nil || got.State != expected || got.Attempts != 0 || got.NextAttemptAt != nil || got.Error != "" {
				t.Fatalf("job after %s = %+v, err=%v", name, got, err)
			}
			if shutdown {
				n, err := f.store.RecoverInterrupted(t.Context())
				if err != nil || n != 1 {
					t.Fatalf("restart recovery count = %d, err=%v", n, err)
				}
			}
		})
	}
}

type deadlineInspector struct{}

func (deadlineInspector) Inspect(ctx context.Context, _ string) (library.AudioMetadata, error) {
	<-ctx.Done()
	return library.AudioMetadata{}, ctx.Err()
}

func TestImportDeadlineRetainsCheckpointAndRetryReusesTheFile(t *testing.T) {
	f := newImportFixture(t)
	ctx := t.Context()
	job, _, _, cp := f.prepare(t)
	if err := f.store.claimImport(ctx, job.ID, StateTagging, &cp); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	job, err := f.store.Get(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.manager.attemptTimeout = 250 * time.Millisecond
	f.manager.scanner = library.NewScanner(f.db.DB, deadlineInspector{})
	f.manager.runJob(ctx, job)
	retry, err := f.store.Get(ctx, job.ID)
	if err != nil || retry.State != StateQueued || retry.Attempts != 1 || !retry.ImportPending || retry.NextAttemptAt == nil {
		t.Fatalf("retry after import timeout = %+v, err=%v", retry, err)
	}
	if _, err := os.Stat(cp.destination); err != nil {
		t.Fatal(err)
	}
	if err := f.manager.Cancel(ctx, job.ID); !errors.Is(err, ErrImportPending) {
		t.Fatalf("claimed import must not be reported canceled: %v", err)
	}
	f.manager.attemptTimeout = time.Second
	f.manager.scanner = library.NewScanner(f.db.DB, pathInspector{})
	f.manager.runJob(ctx, retry)
	ready, err := f.store.Get(ctx, job.ID)
	if err != nil || ready.State != StateReady || ready.TrackID == "" || ready.ImportPending {
		t.Fatalf("retry result = %+v, err=%v", ready, err)
	}
	var files int
	if err := f.db.QueryRowContext(ctx, "SELECT count(*) FROM tracks WHERE file_path = ?", cp.destination).Scan(&files); err != nil || files != 1 {
		t.Fatalf("imported tracks = %d, err=%v", files, err)
	}
}
