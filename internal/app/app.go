// Package app is the composition root: it wires configuration, logging,
// storage, the HTTP API and the embedded web UI into a runnable server.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/buildinfo"
	"github.com/kiwinho/audiofonyx/internal/catalog"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/httpapi"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/lyrics"
	"github.com/kiwinho/audiofonyx/internal/maintenance"
	"github.com/kiwinho/audiofonyx/internal/playback"
	"github.com/kiwinho/audiofonyx/internal/podcast"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
	"github.com/kiwinho/audiofonyx/internal/toolchain"
	"github.com/kiwinho/audiofonyx/internal/transcode"
	"github.com/kiwinho/audiofonyx/internal/updater"
	"github.com/kiwinho/audiofonyx/internal/webui"
)

// RestartError asks the caller to run the binary at Executable in place of this
// process, once everything here is closed.
type RestartError struct{ Executable string }

func (e *RestartError) Error() string { return "restart " + e.Executable }

// Run starts Audiofonyx and blocks until ctx is cancelled or the server fails.
func Run(ctx context.Context, cfg config.Config) error {
	startedAt := time.Now()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// Read before an update renames the file.
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the running binary: %w", err)
	}
	restart := make(chan struct{}, 1)
	if err := cfg.Validate(); err != nil {
		return err
	}
	logger := newLogger(cfg)
	logger.Info("starting",
		"name", buildinfo.Name,
		"version", buildinfo.Version,
		"commit", buildinfo.Commit,
		"data_dir", cfg.DataDir,
	)

	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return fmt.Errorf("create data directory %q: %w", cfg.DataDir, err)
	}
	if restored, err := maintenance.ApplyPendingRestore(ctx, cfg.DataDir); errors.Is(err, maintenance.ErrNotFound) {
		logger.Error("the backup scheduled for restore is missing; starting with the current database", "error", err)
	} else if err != nil {
		return fmt.Errorf("apply pending restore: %w", err)
	} else if restored != "" {
		logger.Info("restored database backup", "backup", restored)
	}
	db, err := database.Open(ctx, filepath.Join(cfg.DataDir, "audiofonyx.db"))
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = db.Close() }()
	var background sync.WaitGroup
	defer func() {
		cancel()
		waitFor(&background, backgroundGrace, logger)
	}()

	if !webui.Available() {
		logger.Warn("web UI is not embedded in this build; run `make web-build` and rebuild")
	}

	var prober library.Prober
	ffprobePath, ffprobeErr := exec.LookPath("ffprobe")
	if ffprobeErr == nil {
		prober = library.FFProbe{Path: ffprobePath}
		logger.Debug("using ffprobe", "path", ffprobePath)
	} else {
		logger.Warn("ffprobe not found in PATH; track durations and codec details will be empty")
	}
	ffmpegPath, ffmpegErr := exec.LookPath("ffmpeg")
	if ffmpegErr == nil {
		logger.Debug("using ffmpeg", "path", ffmpegPath)
	} else {
		logger.Warn("ffmpeg not found in PATH; acquisition tagging will fail")
	}
	// These paths are only fallbacks. The manager's doctor reports the
	// actual managed or system binaries after loading active versions.
	ytdlpPath, _ := exec.LookPath("yt-dlp")
	quickjsPath, _ := exec.LookPath("qjs")
	settingsStore := settings.New(db.DB)
	instanceID, err := settingsStore.InstanceID(ctx)
	if err != nil {
		return fmt.Errorf("initialize server instance ID: %w", err)
	}
	authStore := auth.NewStore(db.DB)
	var setupCode string
	var onFirstAdminCreated func()
	if cfg.RequireSetupCode {
		required, err := authStore.SetupRequired(ctx)
		if err != nil {
			return fmt.Errorf("check first administrator: %w", err)
		}
		if required {
			setupCode, err = loadSetupCode(cfg.DataDir)
			if err != nil {
				return fmt.Errorf("configure protected browser setup: %w", err)
			}
			onFirstAdminCreated = func() {
				if err := os.Remove(filepath.Join(cfg.DataDir, setupCodeFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
					logger.Warn("could not remove consumed setup code", "error", err)
				}
			}
		}
	}
	if removed, err := authStore.CleanupExpiredSessions(ctx); err == nil && removed > 0 {
		logger.Debug("cleaned up expired sessions", "count", removed)
	}
	toolManager, err := toolchain.New(ctx, toolchain.Config{
		Settings: settingsStore,
		DataDir:  cfg.DataDir,
		Logger:   logger,
	})
	if err != nil {
		return fmt.Errorf("open toolchain: %w", err)
	}
	doctor := toolManager.Doctor(ctx)
	for _, diagnostic := range doctor.Tools {
		logger.Info("tool doctor",
			"tool", diagnostic.Tool,
			"ok", diagnostic.OK,
			"version", diagnostic.Version,
			"source", diagnostic.Source,
			"path", diagnostic.Path,
			"error", diagnostic.Error,
		)
	}
	if !doctor.OK {
		logger.Warn("toolchain doctor found problems; open Herramientas to install or repair tools")
	}
	directories := library.NewDirectoryStore(settingsStore)
	if _, err := directories.EnsureDefaults(ctx, cfg.DataDir); err != nil {
		return fmt.Errorf("prepare default folders: %w", err)
	}
	libraryStore := library.NewStore(db.DB)
	libraryStore.EnableCoverCache(filepath.Join(cfg.DataDir, "covers"))
	scanner := library.NewScanner(db.DB, library.LocalInspector{Prober: prober})
	if fpcalcPath, fpcalcErr := exec.LookPath("fpcalc"); fpcalcErr == nil {
		scanner.SetFingerprinter(library.NewFingerprinter(fpcalcPath))
		logger.Debug("using fpcalc", "path", fpcalcPath)
	} else {
		logger.Debug("fpcalc not found in PATH; perceptual fingerprints are disabled")
	}
	scanManager := library.NewScanManager(ctx, scanner, directories)
	background.Go(func() {
		<-ctx.Done()
		for scanManager.Status().State == library.ScanStateRunning {
			time.Sleep(10 * time.Millisecond)
		}
	})
	playbackStore := playback.New()
	keyring, err := secrets.LoadOrCreate(filepath.Join(cfg.DataDir, "secret.key"))
	if err != nil {
		return fmt.Errorf("open secret key: %w", err)
	}
	credentials := subsonic.NewCredentialStore(settingsStore, keyring).WithAccountDB(db.DB)
	mp3 := transcode.NewMP3(ctx, ffmpegPath)
	mp3.EnableSeekable(cfg.DataDir)
	subsonicHandler := subsonic.NewHandler(libraryStore, credentials, buildinfo.Version, scanManager, playbackStore)
	subsonicHandler.SetMP3(mp3)

	ytdlp := acquisition.NewYTDLP(ytdlpPath)
	// Files of a run cut short by the last stop of the server go first.
	ytdlp.TempRoot = filepath.Join(cfg.DataDir, "tmp")
	if err := os.RemoveAll(ytdlp.TempRoot); err != nil {
		logger.Warn("remove old temporary files", "error", err)
	}
	ytdlp.ResolveBin = func() string {
		if path := toolManager.ActiveExecutable("yt-dlp"); path != "" {
			return path
		}
		return ytdlpPath
	}
	ytdlp.ResolveJSRuntime = func() string {
		if path := toolManager.ActiveExecutable("quickjs"); path != "" {
			return path
		}
		return quickjsPath
	}
	catalogCache := catalog.NewResponseCache(db.DB)
	deezer := catalog.NewClientWithCache("", nil, catalogCache)
	acqManager := acquisition.NewManager(acquisition.ManagerConfig{
		Store:       acquisition.NewStore(db.DB),
		DataDir:     cfg.DataDir,
		Directories: directories,
		Tracks:      libraryStore,
		Scanner:     scanner,
		Media: acquisition.FFmpeg{
			FFmpegPath:  ffmpegPath,
			FFProbePath: ffprobePath,
		},
		Providers: []acquisition.SearchProvider{
			acquisition.NewYTMusicProvider(ytdlp),
			acquisition.NewYouTubeProvider(ytdlp),
			acquisition.NewSoundCloudProvider(ytdlp),
		},
		Resolver:   ytdlp,
		Downloader: ytdlp,
		Covers: func(ctx context.Context, artist, album, title, hint string) ([]byte, error) {
			ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			data, _, err := deezer.RecordCover(ctx, artist, album, title, hint)
			return data, err
		},
		Logger:         logger,
		AttemptTimeout: cfg.AcquisitionAttemptTimeout,
		SnapshotTools: func(ctx context.Context) (acquisition.AttemptTools, func()) {
			snapshot := toolManager.AcquireSnapshot()
			return acquisition.AttemptTools{
				YTDLP: snapshot.Path("yt-dlp"), QuickJS: snapshot.Path("quickjs"),
				FFmpeg: snapshot.Path("ffmpeg"), FFProbe: snapshot.Path("ffprobe"),
				Summary: toolchainSummary(snapshot.Doctor(ctx)),
			}, snapshot.Release
		},
	})
	background.Go(func() { acqManager.Run(ctx) })

	podcastStore := podcast.NewStore(db.DB)
	lyricsClient := lyrics.NewClient()
	subsonicHandler.SetReadOnlyMedia(podcastStore, lyricsClient)
	podcastManager := podcast.NewManager(podcast.Config{
		Store:       podcastStore,
		DataDir:     cfg.DataDir,
		Directories: directories,
		Tracks:      libraryStore,
		Scanner:     scanner,
		Media: podcast.FFmpeg{
			FFmpegPath:  ffmpegPath,
			FFProbePath: ffprobePath,
		},
		AllowPrivateHosts: cfg.AllowPrivateFeedHosts,
		Logger:            logger,
	})
	background.Go(func() { podcastManager.Run(ctx) })
	maintenanceManager := maintenance.New(cfg.DataDir, db.DB)
	background.Go(func() { maintenanceManager.RunScheduler(ctx, logger) })
	background.Go(func() { runToolchainAutoUpdate(ctx, toolManager, logger) })

	key, err := cfg.UpdateKey()
	if err != nil {
		return err
	}
	info := buildinfo.Current()
	updaterService := updater.New(key, info.Version, cfg.DataDir, cfg.UpdateMode == "native", cfg.UpdateManagedApply).
		WithSchemaMigration(cfg.UpdateSchemaMigration).WithStableApply(cfg.UpdateStable)
	if err := updaterService.UseSettings(ctx, settingsStore); err != nil {
		return fmt.Errorf("load update preference: %w", err)
	}
	if cfg.UpdateSelf {
		updaterService.WithSelfInstall(executable, db.DB, func() { restart <- struct{}{} })
	} else if cfg.UpdateManagedApply {
		var schema int
		digest, digestErr := database.MigrationDigest()
		if digestErr == nil && db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&schema) == nil {
			updaterService.WithMigrationIdentity(schema, digest)
		}
	}
	background.Go(func() { updaterService.Watch(ctx, logger) })
	handler := httpapi.New(httpapi.Options{
		Updater:             updaterService,
		Logger:              logger,
		DB:                  db.DB,
		Web:                 webui.Handler(),
		Info:                info,
		InstanceID:          instanceID,
		DataDir:             cfg.DataDir,
		StartedAt:           startedAt,
		Library:             libraryStore,
		MP3:                 mp3,
		Lyrics:              lyricsClient,
		Playback:            playbackStore,
		Directories:         directories,
		Scans:               scanManager,
		Subsonic:            subsonicHandler,
		SubsonicCredentials: credentials,
		Acquisitions:        acqManager,
		Catalog:             deezer,
		MusicBrainz:         catalog.NewMusicBrainzWithCache(catalogCache),
		Toolchain:           toolManager,
		Podcasts:            podcastManager,
		PodcastSearch:       podcast.NewSearcher(nil),
		Maintenance:         maintenanceManager,
		Auth:                authStore,
		SetupCode:           setupCode,
		OnFirstAdminCreated: onFirstAdminCreated,
		ProxyHops:           cfg.ProxyHops,
		Stopping:            ctx.Done(),
	})

	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.HTTPAddr, err)
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()
	logger.Info("http server listening", "addr", listener.Addr().String(), "url", "http://"+listener.Addr().String())

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
		return stopServer(server, shutdownGrace, logger)
	case <-restart:
		logger.Info("restarting with the new version")
		cancel()
		if err := stopServer(server, shutdownGrace, logger); err != nil {
			logger.Warn("restart did not stop cleanly", "error", err)
		}
		return &RestartError{Executable: executable}
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("http server: %w", err)
	}
}

const shutdownGrace = 10 * time.Second

// stopServer lets open requests finish within grace and then closes the rest.
// Someone still listening to a track at that point is not a server failure.
func stopServer(server *http.Server, grace time.Duration, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	err := server.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		logger.Info("closing connections still open after the shutdown grace period", "grace", grace)
		err = server.Close()
	}
	if err != nil {
		return fmt.Errorf("stop http server: %w", err)
	}
	return nil
}

// backgroundGrace only has to cover stopping: the work itself is cancelled.
const backgroundGrace = 5 * time.Second

// waitFor gives cancelled work a moment to stop its programs and leave the
// database, which is closed next, but does not let it hold the shutdown.
func waitFor(work *sync.WaitGroup, grace time.Duration, logger *slog.Logger) {
	done := make(chan struct{})
	go func() {
		work.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(grace):
		logger.Warn("background work did not stop in time", "grace", grace)
	}
}

func runToolchainAutoUpdate(ctx context.Context, manager *toolchain.Manager, logger *slog.Logger) {
	run := func() {
		if err := manager.MaybeAutoUpdate(ctx); err != nil {
			logger.Warn("toolchain auto-update check failed", "error", err)
		}
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(10 * time.Second):
		run()
	}
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

func newLogger(cfg config.Config) *slog.Logger {
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.SlogLevel()})
	return slog.New(handler)
}

// toolchainSummary turns a doctor report into a compact audit line recorded on
// every acquisition attempt (for example "yt-dlp 2026.12.12 · quickjs 0.18.0 ·
// ffmpeg 9.0.1 · ffprobe 9.0.1").
func toolchainSummary(report toolchain.DoctorReport) string {
	parts := make([]string, 0, len(report.Tools))
	for _, diagnostic := range report.Tools {
		if !diagnostic.OK {
			continue
		}
		parts = append(parts, diagnostic.Tool+" "+compactToolVersion(diagnostic.Tool, diagnostic.Version))
	}
	return strings.Join(parts, " · ")
}

func compactToolVersion(tool, version string) string {
	if tool == "ffmpeg" || tool == "ffprobe" {
		fields := strings.Fields(version)
		if len(fields) >= 3 && fields[1] == "version" {
			return fields[2]
		}
	}
	if tool == "quickjs" {
		lower := strings.ToLower(version)
		if index := strings.Index(lower, "version"); index >= 0 {
			version = strings.TrimSpace(version[index+len("version"):])
		}
	}
	return version
}
