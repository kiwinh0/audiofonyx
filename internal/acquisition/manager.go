package acquisition

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kiwinho/audiofonyx/internal/library"
)

const defaultRetryBase = 15 * time.Second
const defaultMaxAttempts = 3
const defaultAttemptTimeout = 15 * time.Minute

var errAttemptDeadline = errors.New("acquisition attempt deadline")

// PermanentError marks a failure that a retry would not fix.
type PermanentError struct{ Err error }

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

func permanent(err error) error { return &PermanentError{Err: err} }

func isRetryable(err error) bool {
	var marked *PermanentError
	return !errors.As(err, &marked)
}

// ManagerConfig wires the acquisition spine to its storage, library and tools.
type ManagerConfig struct {
	Store          *Store
	DataDir        string
	Directories    *library.DirectoryStore
	Tracks         *library.Store
	Scanner        *library.Scanner
	Media          MediaTools
	Providers      []SearchProvider
	Resolver       URLResolver
	Downloader     Downloader
	Covers         CoverFinder
	Logger         *slog.Logger
	ToolVersions   func(context.Context) string
	SnapshotTools  func(context.Context) (AttemptTools, func())
	MaxAttempts    int
	RetryBase      time.Duration
	AttemptTimeout time.Duration // Zero uses a 15-minute default; this excludes time queued.
}

// Manager owns the single in-process acquisition worker, its state machine and
// the SSE subscriber fan-out. Scans and acquisitions are intentionally
// serialized: one acquisition at a time in this milestone.
type Manager struct {
	store          *Store
	dataDir        string
	directories    *library.DirectoryStore
	tracks         *library.Store
	scanner        *library.Scanner
	media          MediaTools
	providers      []SearchProvider
	resolver       URLResolver
	downloader     Downloader
	covers         CoverFinder
	logger         *slog.Logger
	toolVersions   func(context.Context) string
	snapshotTools  func(context.Context) (AttemptTools, func())
	maxAttempts    int
	retryBase      time.Duration
	attemptTimeout time.Duration

	wake chan struct{}

	subsMu sync.Mutex
	subs   map[chan Update]struct{}

	activeMu     sync.Mutex
	activeID     string
	activeCancel context.CancelFunc

	repairMu sync.Mutex
	repair   CoverRepair
	runCtx   context.Context
}

func NewManager(cfg ManagerConfig) *Manager {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	maxAttempts := cfg.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = defaultMaxAttempts
	}
	retryBase := cfg.RetryBase
	if retryBase <= 0 {
		retryBase = defaultRetryBase
	}
	attemptTimeout := cfg.AttemptTimeout
	if attemptTimeout <= 0 {
		attemptTimeout = defaultAttemptTimeout
	}
	return &Manager{
		store:          cfg.Store,
		dataDir:        cfg.DataDir,
		directories:    cfg.Directories,
		tracks:         cfg.Tracks,
		scanner:        cfg.Scanner,
		media:          cfg.Media,
		providers:      cfg.Providers,
		resolver:       cfg.Resolver,
		downloader:     cfg.Downloader,
		covers:         cfg.Covers,
		logger:         logger,
		toolVersions:   cfg.ToolVersions,
		snapshotTools:  cfg.SnapshotTools,
		maxAttempts:    maxAttempts,
		retryBase:      retryBase,
		attemptTimeout: attemptTimeout,
		wake:           make(chan struct{}, 1),
		subs:           make(map[chan Update]struct{}),
	}
}

// Enqueue validates and stores a wanted item, then wakes the worker.
func (m *Manager) Enqueue(ctx context.Context, input Input) (Wanted, error) {
	wanted, err := m.store.Create(ctx, input)
	if err != nil {
		return Wanted{}, err
	}
	_ = m.store.AddEvent(ctx, wanted.ID, StateQueued, "Petición creada")
	m.publish(wanted)
	m.signal()
	return wanted, nil
}

func (m *Manager) Get(ctx context.Context, id string) (Wanted, error) {
	return m.store.Get(ctx, id)
}

func (m *Manager) List(ctx context.Context, limit int) ([]Wanted, error) {
	return m.store.List(ctx, limit)
}

// ListByStatus returns the newest items of each status, up to limit of each.
func (m *Manager) ListByStatus(ctx context.Context, limit int) ([]Wanted, error) {
	return m.store.ListByStatus(ctx, limit)
}

func (m *Manager) Detail(ctx context.Context, id string) (Detail, error) {
	return m.store.Detail(ctx, id)
}

// Cancel requests cancellation and marks the item cancelled. A running job's
// process group is killed through its context.
func (m *Manager) Cancel(ctx context.Context, id string) error {
	wanted, err := m.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if IsTerminal(wanted.State) {
		return ErrInvalidState
	}
	changed, err := m.store.Cancel(ctx, id)
	if err != nil {
		return err
	}
	if !changed {
		if _, pending, err := m.store.importCheckpoint(ctx, id); err == nil && pending {
			return ErrImportPending
		}
		return ErrInvalidState
	}
	// Stop the running job before anything else touches the database.
	m.activeMu.Lock()
	cancel := m.activeCancel
	active := m.activeID == id
	m.activeMu.Unlock()
	if active && cancel != nil {
		cancel()
	}
	_ = m.store.AddEvent(ctx, id, StateCancelled, "Cancelado por el usuario")
	if updated, err := m.store.Get(ctx, id); err == nil {
		m.publish(updated)
	}
	return nil
}

// Retry resets a failed/cancelled item to queued and wakes the worker.
func (m *Manager) Retry(ctx context.Context, id string) error {
	if _, err := m.store.Get(ctx, id); err != nil {
		return err
	}
	changed, err := m.store.Retry(ctx, id)
	if err != nil {
		return err
	}
	if !changed {
		return ErrInvalidState
	}
	_ = m.store.AddEvent(ctx, id, StateQueued, "Reintento manual")
	if wanted, err := m.store.Get(ctx, id); err == nil {
		m.publish(wanted)
	}
	m.signal()
	return nil
}

// Delete removes a finished wanted item from the download history.
func (m *Manager) Delete(ctx context.Context, id string) error {
	wanted, err := m.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if !IsTerminal(wanted.State) {
		return ErrInvalidState
	}
	changed, abandoned, err := m.store.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !changed {
		return ErrInvalidState
	}
	m.cleanupDeletedImports(ctx, abandoned)
	return nil
}

// ClearHistory removes every finished wanted item, or only those that ended in state.
func (m *Manager) ClearHistory(ctx context.Context, state string) (int64, error) {
	if state != "" && !IsTerminal(state) {
		return 0, ErrInvalidState
	}
	count, abandoned, err := m.store.ClearTerminal(ctx, state)
	if err != nil {
		return 0, err
	}
	m.cleanupDeletedImports(ctx, abandoned)
	return count, nil
}

func (m *Manager) cleanupDeletedImports(ctx context.Context, abandoned []abandonedImport) {
	for _, item := range abandoned {
		if ctx.Err() != nil {
			return
		}
		if err := removeAbandonedImport(ctx, m.dataDir, item); err != nil {
			m.logger.Warn("failed to clean abandoned import staging", "id", item.id, "error", err)
		}
	}
}

// Paused reports whether the queue is paused.
func (m *Manager) Paused(ctx context.Context) (bool, error) {
	return m.store.Paused(ctx)
}

// SetPaused keeps the queue from starting another song, or lets it go on. The
// song under way is finished either way.
func (m *Manager) SetPaused(ctx context.Context, paused bool) error {
	if err := m.store.SetPaused(ctx, paused); err != nil {
		return err
	}
	m.send(Update{Type: UpdateQueue, Paused: paused})
	if !paused {
		m.signal()
	}
	return nil
}

// Subscribe returns a channel of wanted updates and an unsubscribe function.
func (m *Manager) Subscribe() (<-chan Update, func()) {
	ch := make(chan Update, 32)
	m.subsMu.Lock()
	m.subs[ch] = struct{}{}
	m.subsMu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			m.subsMu.Lock()
			delete(m.subs, ch)
			close(ch)
			m.subsMu.Unlock()
		})
	}
}

func (m *Manager) publish(wanted Wanted) {
	m.send(Update{Type: UpdateWanted, Wanted: wanted})
}

func (m *Manager) send(update Update) {
	m.subsMu.Lock()
	defer m.subsMu.Unlock()
	for subscriber := range m.subs {
		select {
		case subscriber <- update:
		default:
			// Slow subscribers miss intermediate progress; the UI reloads the
			// list on reconnect. Never block the worker on SSE.
		}
	}
}

func (m *Manager) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Run recovers interrupted jobs and processes the queue until ctx is done.
func (m *Manager) Run(ctx context.Context) {
	m.repairMu.Lock()
	m.runCtx = ctx
	m.repairMu.Unlock()
	if recovered, err := m.store.RecoverInterrupted(ctx); err != nil {
		m.logger.Error("recover interrupted acquisitions", "error", err)
	} else if recovered > 0 {
		m.logger.Info("recovered interrupted acquisitions", "count", recovered)
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		job, err := m.store.NextQueued(ctx, time.Now().Unix())
		if err == nil {
			m.runJob(ctx, job)
			continue
		}
		if !errors.Is(err, ErrNoQueued) && ctx.Err() == nil {
			m.logger.Error("poll acquisition queue", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-m.wake:
		case <-ticker.C:
		}
	}
}

func (m *Manager) runJob(parent context.Context, job Wanted) {
	ctx, cancel := context.WithCancel(parent)
	m.activeMu.Lock()
	m.activeID = job.ID
	m.activeCancel = cancel
	m.activeMu.Unlock()
	defer func() {
		cancel()
		m.activeMu.Lock()
		if m.activeID == job.ID {
			m.activeID = ""
			m.activeCancel = nil
		}
		m.activeMu.Unlock()
	}()

	// Check the selected item before starting the timer; the cancellation or
	// shutdown context remains separate from the per-attempt deadline.
	current, err := m.store.Get(ctx, job.ID)
	if err != nil || current.State != StateQueued {
		return
	}
	eligible := current.UpdatedAt
	if current.NextAttemptAt != nil {
		if retry := time.Unix(*current.NextAttemptAt, 0); retry.After(eligible) {
			eligible = retry
		}
	}
	if !eligible.IsZero() {
		m.recordTiming(ctx, current, "queue_wait", "", time.Since(eligible), nil)
	}
	attemptStarted := time.Now()
	work, stop := context.WithTimeoutCause(ctx, m.attemptTimeout, errAttemptDeadline)
	defer stop()
	m.runAttempt(work, current)
	if !errors.Is(context.Cause(work), errAttemptDeadline) || ctx.Err() != nil {
		return
	}

	// Operations use the timed context; persistence must use the still-live
	// job context. Check the durable outcome so a completed attempt is never
	// charged again and a simultaneous cancel cannot be replaced by a timeout.
	latest, err := m.store.Get(ctx, job.ID)
	if err != nil {
		if ctx.Err() == nil {
			m.logger.Error("read timed-out acquisition", "id", job.ID, "error", err)
		}
		return
	}
	if IsTerminal(latest.State) || latest.Attempts != current.Attempts {
		return
	}
	m.recordTiming(ctx, latest, "attempt_timeout", "", time.Since(attemptStarted), errAttemptDeadline)
	m.handleFailure(ctx, &latest, fmt.Errorf("La adquisición superó el tiempo máximo del intento (%s).", m.attemptTimeout), true)
}

func (m *Manager) runAttempt(ctx context.Context, job Wanted) {
	cp, pending, err := m.store.importCheckpoint(ctx, job.ID)
	if err != nil {
		m.handleFailure(ctx, &job, err, true)
		return
	}
	var summary string
	toolStarted := time.Now()
	if m.snapshotTools != nil {
		tools, release := m.snapshotTools(ctx)
		defer release()
		bound, cleanup, err := tools.bind(ctx, m.dataDir, !pending)
		defer cleanup()
		m.recordTiming(ctx, job, "tools", "", time.Since(toolStarted), err)
		if err != nil {
			m.handleFailure(ctx, &job, err, true)
			return
		}
		ctx = bound
		summary = tools.Summary
	} else if m.toolVersions != nil {
		summary = strings.TrimSpace(m.toolVersions(ctx))
		m.recordTiming(ctx, job, "tools", "", time.Since(toolStarted), nil)
	}
	if summary != "" && ctx.Err() == nil {
		if err := m.store.SetToolVersions(ctx, job.ID, summary); err != nil {
			m.logger.Warn("record tool versions", "id", job.ID, "error", err)
		} else {
			job.ToolVersions = summary
			_ = m.store.AddEvent(ctx, job.ID, job.State, "Herramientas: "+summary)
			m.publish(job)
		}
	}
	if pending {
		m.finishImport(ctx, &job, cp, nil)
		return
	}
	dirs, err := m.directories.Get(ctx)
	if err != nil {
		m.handleFailure(ctx, &job, fmt.Errorf("leer carpetas de biblioteca: %w", err), true)
		return
	}
	if len(library.PathsForKind(dirs, library.DirectoryMusic)) == 0 {
		m.handleFailure(ctx, &job, permanent(errors.New("no hay carpetas de música configuradas")), false)
		return
	}

	m.transition(ctx, &job, StateResolving, "Resolviendo metadatos")
	if ctx.Err() != nil {
		return
	}

	var chosen Candidate
	if strings.TrimSpace(job.SourceURL) != "" {
		m.transition(ctx, &job, StateSearching, "Comprobando la URL indicada")
		started := time.Now()
		resolved, err := m.resolver.Resolve(ctx, job.SourceURL)
		m.recordTiming(ctx, job, "resolve_url", "", time.Since(started), err)
		if err != nil {
			if ctx.Err() == nil {
				m.handleFailure(ctx, &job, fmt.Errorf("resolver URL: %w", err), isRetryable(err))
			}
			return
		}
		mergeResolved(&job, resolved)
		if err := m.store.UpdateMetadata(ctx, job.ID, job.Title, job.Artist, job.Album, job.DurationMs); err != nil {
			m.logger.Warn("update wanted metadata", "id", job.ID, "error", err)
		}
		resolved.Title = job.Title
		resolved.Artist = job.Artist
		resolved.Album = job.Album
		resolved.DurationMs = job.DurationMs
		resolved.Score = 100
		resolved.Accepted = true
		resolved.Reasons = []string{"direct_url"}
		chosen = resolved
		if err := m.store.ReplaceCandidates(ctx, job.ID, []Candidate{chosen}); err != nil {
			m.handleFailure(ctx, &job, fmt.Errorf("guardar candidato de URL: %w", err), true)
			return
		}
	} else {
		m.transition(ctx, &job, StateSearching, "Buscando candidatos")
		candidate, err := m.findCandidate(ctx, &job)
		if err != nil {
			if ctx.Err() == nil {
				m.handleFailure(ctx, &job, err, isRetryable(err))
			}
			return
		}
		chosen = candidate
		m.mergeCandidate(ctx, &job, chosen)
	}
	if ctx.Err() != nil {
		return
	}

	job.Source = chosen.Provider
	m.transition(ctx, &job, StateDownloading, "Descargando "+chosen.Title)
	stagingDir := filepath.Join(m.dataDir, "staging", job.ID)
	_ = os.RemoveAll(stagingDir)
	if err := os.MkdirAll(stagingDir, 0o750); err != nil {
		m.handleFailure(ctx, &job, fmt.Errorf("crear staging: %w", err), true)
		return
	}
	keepStaging := false
	defer func() {
		if !keepStaging {
			_ = os.RemoveAll(stagingDir)
		}
	}()

	var lastPercent = -1.0
	var lastProgress time.Time
	var meter speedMeter
	started := time.Now()
	downloaded, err := m.downloader.Download(ctx, chosen, stagingDir, func(downloadedBytes, totalBytes int64) {
		if totalBytes <= 0 || ctx.Err() != nil {
			return
		}
		percent := float64(downloadedBytes) / float64(totalBytes)
		now := time.Now()
		speed := meter.add(now, downloadedBytes)
		if percent-lastPercent < 0.01 && now.Sub(lastProgress) < 500*time.Millisecond {
			return
		}
		lastPercent = percent
		lastProgress = now
		if err := m.store.SetProgress(ctx, job.ID, percent); err != nil {
			return
		}
		job.Progress = percent
		job.DownloadedBytes, job.TotalBytes, job.Speed = downloadedBytes, totalBytes, speed
		job.UpdatedAt = now.UTC()
		m.publish(job)
	})
	m.recordTiming(ctx, job, "download", chosen.Provider, time.Since(started), err)
	if err != nil {
		if ctx.Err() == nil {
			m.handleFailure(ctx, &job, fmt.Errorf("descargar: %w", err), isRetryable(err))
		}
		return
	}
	if ctx.Err() != nil {
		return
	}

	m.transition(ctx, &job, StateVerifying, "Verificando el archivo")
	if m.media == nil {
		m.handleFailure(ctx, &job, permanent(errors.New("las herramientas de media no están configuradas")), false)
		return
	}
	mediaCtx := ctx
	if chosen.probeDirectMP3 {
		mediaCtx = context.WithValue(ctx, directMP3Key{}, true)
	}
	started = time.Now()
	probe, err := m.media.Probe(mediaCtx, downloaded)
	if err == nil && chosen.probeDirectMP3 && (probe.DurationMs <= 0 || probe.Codec != "mp3") {
		err = permanent(errors.New(invalidDirectMP3Message))
	}
	m.recordTiming(ctx, job, "probe", "", time.Since(started), err)
	if err != nil || probe.DurationMs <= 0 || probe.Codec == "" {
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			err = errors.New("ffprobe no devolvió duración o códec")
		}
		m.handleFailure(ctx, &job, fmt.Errorf("verificar: %w", err), isRetryable(err))
		return
	}
	if job.DurationMs > 0 {
		diff := probe.DurationMs - job.DurationMs
		if diff < 0 {
			diff = -diff
		}
		if diff > 30000 {
			m.handleFailure(ctx, &job, permanent(fmt.Errorf("el archivo descargado dura %.0f s y se esperaba %.0f s", float64(probe.DurationMs)/1000, float64(job.DurationMs)/1000)), false)
			return
		}
	}

	job.Codec, job.Bitrate = probe.Codec, probe.Bitrate
	if chosen.probeDirectMP3 && job.DurationMs == 0 {
		job.DurationMs = probe.DurationMs
		if err := m.store.UpdateMetadata(ctx, job.ID, job.Title, job.Artist, job.Album, job.DurationMs); err != nil {
			m.handleFailure(ctx, &job, fmt.Errorf("guardar duración medida: %w", err), true)
			return
		}
	}

	m.transition(ctx, &job, StateTagging, "Escribiendo etiquetas")
	artist := firstNonEmpty(job.Artist, chosen.Artist, library.UnknownArtist)
	album := firstNonEmpty(job.Album, chosen.Album, library.UnknownAlbum)
	title := firstNonEmpty(job.Title, chosen.Title, "Sin título")
	extension := filepath.Ext(downloaded)
	if extension == "" {
		extension = ".m4a"
	}
	taggedPath := filepath.Join(stagingDir, "tagged"+extension)
	started = time.Now()
	albumArtist := firstNonEmpty(job.AlbumArtist, artist)
	tags := TagMetadata{Title: title, Artist: artist, Album: album, AlbumArtist: albumArtist}
	// The picture of a video is not the sleeve of the record.
	current, _, _ := library.EmbeddedCover(downloaded)
	if data := m.betterCover(mediaCtx, albumArtist, album, title, job.CoverURL, current); data != nil {
		if tags.CoverPath, err = writeCover(stagingDir, data); err != nil {
			m.logger.Warn("keep cover", "id", job.ID, "error", err)
			tags.CoverPath = ""
		}
	}
	err = m.media.Tag(mediaCtx, downloaded, taggedPath, tags)
	if err != nil && tags.CoverPath != "" && ctx.Err() == nil {
		// A song with the old picture is better than no song.
		m.logger.Warn("store cover", "id", job.ID, "error", err)
		tags.CoverPath = ""
		err = m.media.Tag(mediaCtx, downloaded, taggedPath, tags)
	}
	m.recordTiming(ctx, job, "tagging", "", time.Since(started), err)
	if err != nil {
		if ctx.Err() == nil {
			m.handleFailure(ctx, &job, fmt.Errorf("etiquetar: %w", err), true)
		}
		return
	}
	if ctx.Err() != nil {
		return
	}

	cp, err = m.planImport(ctx, job, chosen, taggedPath)
	if err != nil {
		m.handleFailure(ctx, &job, err, isRetryable(err))
		return
	}
	// Once the claim is attempted even a lost commit reply must not erase the staged file.
	keepStaging = true
	m.finishImport(ctx, &job, cp, &cp)
}

func (m *Manager) finishImport(ctx context.Context, job *Wanted, cp importCheckpoint, fresh *importCheckpoint) {
	if err := m.store.claimImport(ctx, job.ID, job.State, fresh); err != nil {
		if !errors.Is(err, ErrInvalidState) {
			m.handleFailure(ctx, job, fmt.Errorf("guardar punto de recuperación: %w", err), true)
		} else if fresh != nil {
			_ = os.RemoveAll(filepath.Join(m.dataDir, "staging", job.ID))
		}
		return
	}
	job.State = StateImporting
	job.ImportPending = true
	job.Progress = 0
	job.Error = ""
	job.NextAttemptAt = nil
	job.UpdatedAt = time.Now().UTC()
	_ = m.store.AddEvent(ctx, job.ID, StateImporting, "Guardando en la biblioteca")
	m.publish(*job)

	started := time.Now()
	trackID, err := m.resumeImport(ctx, *job, cp)
	m.recordTiming(ctx, *job, "import", "", time.Since(started), err)
	if err != nil {
		if !isRetryable(err) && ctx.Err() == nil {
			// This copy can never be imported: a manual retry downloads again.
			if dropErr := m.store.dropImport(ctx, job.ID); dropErr != nil {
				m.logger.Error("discard failed import", "id", job.ID, "error", dropErr)
			} else {
				job.ImportPending = false
				m.cleanupDeletedImports(ctx, []abandonedImport{{id: job.ID, taggedName: cp.stagedName, digest: cp.digest}})
			}
		}
		m.handleFailure(ctx, job, err, isRetryable(err))
		return
	}
	if err := m.store.MarkReady(ctx, job.ID, trackID); err != nil {
		m.handleFailure(ctx, job, fmt.Errorf("marcar lista: %w", err), true)
		return
	}
	_ = os.RemoveAll(filepath.Join(m.dataDir, "staging", job.ID))
	_ = m.store.AddEvent(ctx, job.ID, StateReady, fmt.Sprintf("Importada a la biblioteca (%s)", trackID))
	if stored, err := m.store.Get(ctx, job.ID); err == nil {
		*job = stored // It now knows the file in the library.
		m.publish(*job)
		return
	}
	job.State = StateReady
	job.ImportPending = false
	job.Progress = 1
	job.Error = ""
	job.TrackID = trackID
	job.NextAttemptAt = nil
	job.UpdatedAt = time.Now().UTC()
	m.publish(*job)
}

func (m *Manager) findCandidate(ctx context.Context, job *Wanted) (Candidate, error) {
	query := Query{Title: job.Title, Artist: job.Artist, Album: job.Album, DurationMs: job.DurationMs}
	all := make([]Candidate, 0)
	hadResults := false
	var providerErrors []error
	var incomplete error

	for _, provider := range m.providers {
		if ctx.Err() != nil {
			return Candidate{}, ctx.Err()
		}
		started := time.Now()
		search := provider.Search
		if automatic, ok := provider.(automaticSearchProvider); ok {
			search = automatic.SearchAutomatic
		}
		candidates, err := search(ctx, query)
		m.recordTiming(ctx, *job, "provider_search", provider.Name(), time.Since(started), err)
		if err != nil {
			if ctx.Err() != nil {
				return Candidate{}, ctx.Err()
			}
			providerErrors = append(providerErrors, fmt.Errorf("%s: %w", provider.Name(), err))
			if errors.Is(err, errYTMusicSearchTimeout) || errors.Is(err, errYTMusicSearchIncomplete) {
				incomplete = err
			}
			_ = m.store.AddEvent(ctx, job.ID, StateSearching,
				fmt.Sprintf("El proveedor %s falló: %s", provider.Name(), truncateMessage(err.Error(), 300)))
			continue
		}
		if len(candidates) == 0 {
			continue
		}
		hadResults = true
		scored := make([]Candidate, 0, len(candidates))
		var best *Candidate
		for _, candidate := range candidates {
			candidate.Provider = provider.Name()
			value := scoreCandidate(*job, candidate)
			scored = append(scored, value)
			if value.Accepted && (best == nil || value.Score > best.Score) {
				copy := value
				best = &copy
			}
		}
		all = append(all, scored...)
		if err := m.store.ReplaceCandidates(ctx, job.ID, all); err != nil {
			return Candidate{}, fmt.Errorf("guardar candidatos: %w", err)
		}
		if best != nil {
			return *best, nil
		}
	}
	if incomplete != nil {
		return Candidate{}, incomplete
	}
	if len(providerErrors) > 0 && !hadResults {
		return Candidate{}, fmt.Errorf("ningún proveedor pudo buscar: %v", errors.Join(providerErrors...))
	}
	return Candidate{}, permanent(errors.New("no se encontró una coincidencia aceptable"))
}

func (m *Manager) mergeCandidate(ctx context.Context, job *Wanted, chosen Candidate) {
	changed := false
	if strings.TrimSpace(job.Artist) == "" && chosen.Artist != "" {
		job.Artist = chosen.Artist
		changed = true
	}
	if strings.TrimSpace(job.Album) == "" && chosen.Album != "" {
		job.Album = chosen.Album
		changed = true
	}
	if job.DurationMs == 0 && chosen.DurationMs > 0 {
		job.DurationMs = chosen.DurationMs
		changed = true
	}
	if changed {
		_ = m.store.UpdateMetadata(ctx, job.ID, job.Title, job.Artist, job.Album, job.DurationMs)
	}
}

func mergeResolved(job *Wanted, resolved Candidate) {
	if (strings.TrimSpace(job.Title) == "" || job.Title == job.SourceURL) && resolved.Title != "" {
		job.Title = resolved.Title
	}
	if strings.TrimSpace(job.Artist) == "" && resolved.Artist != "" {
		job.Artist = resolved.Artist
	}
	if strings.TrimSpace(job.Album) == "" && resolved.Album != "" {
		job.Album = resolved.Album
	}
	if job.DurationMs == 0 && resolved.DurationMs > 0 {
		job.DurationMs = resolved.DurationMs
	}
}

func (m *Manager) transition(ctx context.Context, job *Wanted, state, message string) {
	if ctx.Err() != nil {
		return
	}
	if err := m.store.SetState(ctx, job.ID, state); errors.Is(err, ErrInvalidState) {
		return // Cancelled meanwhile; the job context ends right after.
	} else if err != nil {
		m.logger.Warn("set wanted state", "id", job.ID, "state", state, "error", err)
	}
	if message != "" {
		_ = m.store.AddEvent(ctx, job.ID, state, message)
	}
	job.State = state
	job.Progress = 0
	job.Speed = 0
	job.Error = ""
	job.NextAttemptAt = nil
	job.UpdatedAt = time.Now().UTC()
	m.publish(*job)
}

func (m *Manager) handleFailure(ctx context.Context, job *Wanted, err error, retryable bool) {
	if ctx.Err() != nil {
		return
	}
	attempts := job.Attempts + 1
	job.DownloadedBytes, job.TotalBytes, job.Speed = 0, 0, 0
	message := truncateMessage(err.Error(), 800)
	if retryable && attempts < m.maxAttempts {
		delay := m.retryBase * time.Duration(1<<(attempts-1))
		if delay > 5*time.Minute {
			delay = 5 * time.Minute
		}
		next := time.Now().Add(delay).Unix()
		if err := m.store.RecordFailure(ctx, job.ID, message, StateQueued, attempts, &next); err != nil {
			if !errors.Is(err, ErrInvalidState) && ctx.Err() == nil {
				m.logger.Error("schedule acquisition retry", "error", err)
			}
			return
		}
		_ = m.store.AddEvent(ctx, job.ID, StateQueued,
			fmt.Sprintf("Error: %s — reintento en %s (%d/%d)", message, delay.Round(time.Second), attempts+1, m.maxAttempts))
		job.State = StateQueued
		job.Progress = 0
		job.Error = message
		job.Attempts = attempts
		job.NextAttemptAt = &next
		job.UpdatedAt = time.Now().UTC()
		m.publish(*job)
		return
	}
	if err := m.store.RecordFailure(ctx, job.ID, message, StateFailed, attempts, nil); err != nil {
		if !errors.Is(err, ErrInvalidState) && ctx.Err() == nil {
			m.logger.Error("mark acquisition failed", "error", err)
		}
		return
	}
	_ = m.store.AddEvent(ctx, job.ID, StateFailed, message)
	job.State = StateFailed
	job.Progress = 0
	job.Error = message
	job.Attempts = attempts
	job.NextAttemptAt = nil
	job.UpdatedAt = time.Now().UTC()
	m.publish(*job)
}

func uniqueDestination(dir, base, extension string) (string, error) {
	for index := 1; index <= 999; index++ {
		name := base + extension
		if index > 1 {
			name = fmt.Sprintf("%s (%d)%s", base, index, extension)
		}
		path := filepath.Join(dir, name)
		_, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			return path, nil
		}
		if err != nil {
			return "", fmt.Errorf("comprobar destino: %w", err)
		}
	}
	return "", errors.New("no hay un nombre de archivo libre en la carpeta de destino")
}

// File systems allow 255 bytes in a name. A file also needs room for a number,
// an extension and the suffix of an unfinished copy.
const (
	maxFolderName = 255
	maxFileName   = 235
)

func sanitizeSegment(value string, maxBytes int) string {
	value = strings.TrimSpace(value)
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r < 32 || strings.ContainsRune(`<>:"/\|?*`, r):
			builder.WriteRune('_')
		default:
			builder.WriteRune(r)
		}
	}
	cleaned := strings.Join(strings.Fields(builder.String()), " ")
	cleaned = strings.Trim(cleaned, ". ")
	if cleaned == "" {
		return "sin-titulo"
	}
	if utf8.RuneCountInString(cleaned) > 110 {
		runes := []rune(cleaned)
		cleaned = string(runes[:110])
		cleaned = strings.TrimSpace(cleaned)
	}
	for len(cleaned) > maxBytes {
		_, size := utf8.DecodeLastRuneInString(cleaned)
		cleaned = strings.TrimSpace(cleaned[:len(cleaned)-size])
	}
	return cleaned
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func truncateMessage(message string, maximum int) string {
	runes := []rune(message)
	if len(runes) <= maximum {
		return message
	}
	return string(runes[:maximum]) + "…"
}
