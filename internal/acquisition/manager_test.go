package acquisition

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

type fakeProvider struct {
	name       string
	candidates []Candidate
	err        error
}

func (f *fakeProvider) Name() string { return f.name }

func (f *fakeProvider) Search(_ context.Context, _ Query) ([]Candidate, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.candidates, nil
}

type fakeDownloader struct {
	err     error
	block   bool
	started chan struct{}
}

func (f *fakeDownloader) Download(ctx context.Context, _ Candidate, destDir string, progress func(int64, int64)) (string, error) {
	if f.started != nil {
		select {
		case f.started <- struct{}{}:
		default:
		}
	}
	if f.block {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if f.err != nil {
		return "", f.err
	}
	path := filepath.Join(destDir, "audio.m4a")
	if err := os.WriteFile(path, []byte("downloaded audio"), 0o600); err != nil {
		return "", err
	}
	if progress != nil {
		progress(50, 100)
		progress(100, 100)
	}
	return path, nil
}

type fakeMedia struct {
	probeResult library.ProbeResult
	tagErr      error
}

func (f *fakeMedia) Probe(_ context.Context, _ string) (library.ProbeResult, error) {
	result := f.probeResult
	if result.DurationMs == 0 {
		result.DurationMs = 200000
	}
	if result.Codec == "" {
		result.Codec = "aac"
	}
	return result, nil
}

func (f *fakeMedia) Tag(_ context.Context, input, output string, _ TagMetadata) error {
	if f.tagErr != nil {
		return f.tagErr
	}
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	return os.WriteFile(output, data, 0o600)
}

// pathInspector is enough for the real library scanner: it derives metadata
// from the import destination path (artist/album/title.ext).
type pathInspector struct{}

func (pathInspector) Inspect(_ context.Context, path string) (library.AudioMetadata, error) {
	title := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	album := filepath.Base(filepath.Dir(path))
	artist := filepath.Base(filepath.Dir(filepath.Dir(path)))
	return library.AudioMetadata{
		Title: title, Artist: artist, AlbumArtist: artist, Album: album,
		DurationMs: 200000, Codec: "aac",
	}, nil
}

type testHarness struct {
	ctx     context.Context
	cancel  context.CancelFunc
	db      *sql.DB
	manager *Manager
	store   *Store
	tracks  *library.Store
	root    string
}

func newTestHarness(t *testing.T, provider SearchProvider, downloader Downloader, media MediaTools, fallback ...SearchProvider) *testHarness {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "acq.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	root := t.TempDir()
	settingsStore := settings.New(db.DB)
	directories := library.NewDirectoryStore(settingsStore)
	if _, err := directories.Set(ctx, []library.Directory{{Path: root, Kind: library.DirectoryMusic}}); err != nil {
		t.Fatalf("set directories: %v", err)
	}
	tracks := library.NewStore(db.DB)
	scanner := library.NewScanner(db.DB, pathInspector{})
	store := NewStore(db.DB)
	manager := NewManager(ManagerConfig{
		Store:       store,
		DataDir:     t.TempDir(),
		Directories: directories,
		Tracks:      tracks,
		Scanner:     scanner,
		Media:       media,
		Providers:   append([]SearchProvider{provider}, fallback...),
		Downloader:  downloader,
		Resolver:    nil,
		ToolVersions: func(context.Context) string {
			return "yt-dlp test-1 · ffmpeg 1.0"
		},
		MaxAttempts: 2,
		RetryBase:   time.Millisecond,
	})
	go manager.Run(ctx)
	return &testHarness{
		ctx: ctx, cancel: cancel, db: db.DB, manager: manager, store: store,
		tracks: tracks, root: root,
	}
}

func waitForTerminal(t *testing.T, store *Store, id string) Wanted {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		wanted, err := store.Get(context.Background(), id)
		if err != nil {
			t.Fatalf("get wanted: %v", err)
		}
		if IsTerminal(wanted.State) {
			return wanted
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("acquisition did not finish in time")
	return Wanted{}
}

func TestManagerHappyPathImportsTrackAndProvenance(t *testing.T) {
	t.Parallel()
	provider := &fakeProvider{name: "ytmusic", candidates: []Candidate{{
		Provider: "ytmusic", ProviderID: "vid123", URL: "https://example.test/watch?v=vid123",
		Title: "Alpha", Artist: "Artist One", Album: "Album One", DurationMs: 200000,
	}}}
	downloader := &fakeDownloader{}
	media := &fakeMedia{}
	h := newTestHarness(t, provider, downloader, media)

	wanted, err := h.manager.Enqueue(h.ctx, Input{Title: "Alpha", Artist: "Artist One", DurationMs: 200000})
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	finished := waitForTerminal(t, h.store, wanted.ID)
	if finished.State != StateReady || finished.TrackID == "" {
		t.Fatalf("finished wanted = %+v", finished)
	}
	if finished.ToolVersions != "yt-dlp test-1 · ffmpeg 1.0" {
		t.Fatalf("tool versions = %q", finished.ToolVersions)
	}

	stats, err := h.tracks.Stats(h.ctx)
	if err != nil || stats.Tracks != 1 || stats.Albums != 1 || stats.Artists != 1 {
		t.Fatalf("stats = %+v, err = %v", stats, err)
	}
	results, err := h.tracks.Search(h.ctx, "alpha", 10)
	if err != nil || len(results.Tracks) != 1 || results.Tracks[0].Title != "Alpha" {
		t.Fatalf("search = %+v, err = %v", results.Tracks, err)
	}
	track := results.Tracks[0]
	if track.Artist != "Artist One" || track.Album != "Album One" {
		t.Fatalf("track metadata = %+v", track)
	}
	if track.FilePath == "" {
		t.Fatal("track has no file path in internal model")
	}
	if _, err := os.Stat(track.FilePath); err != nil {
		t.Fatalf("imported file missing: %v", err)
	}
	if filepath.Dir(track.FilePath) != filepath.Join(h.root, "Artist One", "Album One") {
		t.Fatalf("unexpected import path %s", track.FilePath)
	}

	detail, err := h.manager.Detail(h.ctx, wanted.ID)
	if err != nil {
		t.Fatalf("Detail: %v", err)
	}
	if len(detail.Candidates) != 1 || !detail.Candidates[0].Accepted || len(detail.Candidates[0].Reasons) < 3 {
		t.Fatalf("candidate detail = %+v", detail.Candidates)
	}
	if len(detail.Events) < 7 {
		t.Fatalf("events = %d, want a trail through every stage", len(detail.Events))
	}
	toolEvent := false
	for _, event := range detail.Events {
		if strings.HasPrefix(event.Message, "Herramientas: yt-dlp test-1") {
			toolEvent = true
		}
	}
	if !toolEvent {
		t.Fatalf("events lack tool versions: %+v", detail.Events)
	}
	var providerName, providerID, sourceURL string
	if err := h.db.QueryRow(`
		SELECT provider, provider_id, url FROM track_sources WHERE track_id = ?`, track.ID,
	).Scan(&providerName, &providerID, &sourceURL); err != nil {
		t.Fatalf("provenance row: %v", err)
	}
	if providerName != "ytmusic" || providerID != "vid123" || sourceURL == "" {
		t.Fatalf("provenance = %q %q %q", providerName, providerID, sourceURL)
	}
}

func TestManagerRetriesTransientDownloadFailure(t *testing.T) {
	t.Parallel()
	provider := &fakeProvider{name: "ytmusic", candidates: []Candidate{{
		Provider: "ytmusic", ProviderID: "vid123", URL: "https://example.test/watch?v=vid123",
		Title: "Alpha", Artist: "Artist One", Album: "Album One", DurationMs: 200000,
	}}}
	downloader := &fakeDownloader{err: errors.New("network broke")}
	h := newTestHarness(t, provider, downloader, &fakeMedia{})

	wanted, err := h.manager.Enqueue(h.ctx, Input{Title: "Alpha", Artist: "Artist One", DurationMs: 200000})
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	finished := waitForTerminal(t, h.store, wanted.ID)
	if finished.State != StateFailed || finished.Attempts != 2 {
		t.Fatalf("failed wanted = %+v", finished)
	}
	if !strings.Contains(finished.Error, "network broke") {
		t.Fatalf("error = %q", finished.Error)
	}
	detail, err := h.manager.Detail(h.ctx, wanted.ID)
	if err != nil {
		t.Fatalf("Detail: %v", err)
	}
	queuedEvents := 0
	for _, event := range detail.Events {
		if event.State == StateQueued {
			queuedEvents++
		}
	}
	if queuedEvents < 2 { // creation + scheduled retry
		t.Fatalf("queued events = %d, events = %+v", queuedEvents, detail.Events)
	}
	if stats, _ := h.tracks.Stats(h.ctx); stats.Tracks != 0 {
		t.Fatalf("failed acquisition imported a track: %+v", stats)
	}
}

func TestManagerCancelDuringDownload(t *testing.T) {
	t.Parallel()
	provider := &fakeProvider{name: "ytmusic", candidates: []Candidate{{
		Provider: "ytmusic", ProviderID: "vid123", URL: "https://example.test/watch?v=vid123",
		Title: "Alpha", Artist: "Artist One", Album: "Album One", DurationMs: 200000,
	}}}
	started := make(chan struct{}, 1)
	downloader := &fakeDownloader{block: true, started: started}
	h := newTestHarness(t, provider, downloader, &fakeMedia{})

	wanted, err := h.manager.Enqueue(h.ctx, Input{Title: "Alpha", Artist: "Artist One", DurationMs: 200000})
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("download did not start")
	}
	if err := h.manager.Cancel(h.ctx, wanted.ID); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		current, err := h.store.Get(h.ctx, wanted.ID)
		if err == nil && current.State == StateCancelled {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("cancelled job did not settle in cancelled state")
}
