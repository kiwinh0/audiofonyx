package podcast

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kiwinho/audiofonyx/internal/library"
)

const (
	defaultEpisodeLimit        = 1 << 30 // 1 GiB
	defaultAutoRefreshInterval = 15 * time.Minute
)

// Config wires the podcast downloader to storage, the catalogue and media tools.
type Config struct {
	Store               *Store
	DataDir             string
	Directories         *library.DirectoryStore
	Tracks              *library.Store
	Scanner             *library.Scanner
	Media               Media
	HTTPClient          *http.Client
	AllowPrivateHosts   bool
	AutoRefreshInterval time.Duration
	Logger              *slog.Logger
}

// Manager owns one in-process podcast download worker. Fetching a feed is
// synchronous in the request that subscribed or refreshed it; downloads are
// queued durably in podcast_episodes and processed one at a time.
type Manager struct {
	store             *Store
	dataDir           string
	directories       *library.DirectoryStore
	tracks            *library.Store
	scanner           *library.Scanner
	media             Media
	client            *http.Client
	allowPrivateHosts bool
	logger            *slog.Logger
	wake              chan struct{}
	refreshInterval   time.Duration
	refreshMu         sync.Mutex
}

func NewManager(cfg Config) *Manager {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Minute}
	}
	client = guardHTTPClient(client, cfg.AllowPrivateHosts)
	refreshInterval := cfg.AutoRefreshInterval
	if refreshInterval <= 0 {
		refreshInterval = defaultAutoRefreshInterval
	}
	return &Manager{
		store: cfg.Store, dataDir: cfg.DataDir, directories: cfg.Directories,
		tracks: cfg.Tracks, scanner: cfg.Scanner, media: cfg.Media, client: client,
		allowPrivateHosts: cfg.AllowPrivateHosts,
		logger:            logger, wake: make(chan struct{}, 1),
		refreshInterval: refreshInterval,
	}
}

// AddSubscription fetches and parses a feed, then stores the subscription and
// all its episodes.
func (m *Manager) AddSubscription(ctx context.Context, rawURL string) (Detail, error) {
	feedURL := strings.TrimSpace(rawURL)
	feed, err := fetchFeed(ctx, m.client, feedURL, m.allowPrivateHosts)
	if err != nil {
		return Detail{}, err
	}
	return m.store.CreateSubscription(ctx, feedURL, feed)
}

func (m *Manager) ListPodcasts(ctx context.Context) ([]Podcast, error) {
	return m.store.ListPodcasts(ctx)
}

func (m *Manager) HomePreview(ctx context.Context, user string) (HomePreview, error) {
	return m.store.HomePreview(ctx, user)
}

func (m *Manager) GetPodcast(ctx context.Context, id string) (Detail, error) {
	return m.store.GetPodcast(ctx, id)
}

// RemoveSubscription removes a feed and its episode rows; imported tracks stay
// in the library. Active downloads block removal.
func (m *Manager) RemoveSubscription(ctx context.Context, id string) error {
	return m.store.DeletePodcast(ctx, id)
}

// RefreshPodcast refetches a subscription and upserts its episodes.
func (m *Manager) RefreshPodcast(ctx context.Context, id string) (Detail, error) {
	podcast, err := m.store.GetPodcast(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	feed, err := fetchFeed(ctx, m.client, podcast.FeedURL, m.allowPrivateHosts)
	if err != nil {
		_ = m.store.SetPodcastError(ctx, id, err.Error())
		return Detail{}, err
	}
	detail, err := m.store.RefreshFeed(ctx, id, feed)
	if err != nil {
		return Detail{}, err
	}
	if detail.AutoDownload {
		m.signal()
	}
	return detail, nil
}

// SetAutoDownload toggles automatic downloads of episodes published from now
// on. Episodes already listed are left for the user to pick, because a feed can
// carry hundreds of them.
func (m *Manager) SetAutoDownload(ctx context.Context, id string, enabled bool) (Detail, error) {
	if _, err := m.store.SetAutoDownload(ctx, id, enabled); err != nil {
		return Detail{}, err
	}
	return m.store.GetPodcast(ctx, id)
}

func (m *Manager) refreshAutoPodcasts(ctx context.Context) {
	if !m.refreshMu.TryLock() {
		return
	}
	defer m.refreshMu.Unlock()
	podcasts, err := m.store.ListPodcasts(ctx)
	if err != nil {
		if ctx.Err() == nil {
			m.logger.Error("list podcasts for auto refresh", "error", err)
		}
		return
	}
	for _, podcast := range podcasts {
		if !podcast.AutoDownload || ctx.Err() != nil {
			continue
		}
		if _, err := m.RefreshPodcast(ctx, podcast.ID); err != nil && ctx.Err() == nil {
			m.logger.Warn("auto refresh podcast", "id", podcast.ID, "error", err)
		}
	}
}

// DownloadEpisode queues an episode for the background worker.
func (m *Manager) DownloadEpisode(ctx context.Context, id string) (Episode, error) {
	episode, err := m.store.QueueEpisode(ctx, id)
	if err != nil {
		return Episode{}, err
	}
	select {
	case m.wake <- struct{}{}:
	default:
	}
	return episode, nil
}

func (m *Manager) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Run recovers interrupted downloads and processes queued episodes until the
// context is cancelled.
func (m *Manager) Run(ctx context.Context) {
	if recovered, err := m.store.RecoverInterrupted(ctx); err != nil {
		m.logger.Error("recover interrupted podcast episodes", "error", err)
	} else if recovered > 0 {
		m.logger.Info("recovered interrupted podcast episodes", "count", recovered)
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	refreshTicker := time.NewTicker(m.refreshInterval)
	defer refreshTicker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		episode, err := m.store.NextQueuedEpisode(ctx)
		if err == nil {
			m.runEpisode(ctx, episode)
			continue
		}
		if !errors.Is(err, ErrNoQueued) && ctx.Err() == nil {
			m.logger.Error("poll podcast queue", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-m.wake:
		case <-ticker.C:
		case <-refreshTicker.C:
			go m.refreshAutoPodcasts(ctx)
		}
	}
}

func (m *Manager) runEpisode(ctx context.Context, episode Episode) {
	if ctx.Err() != nil {
		return
	}
	podcast, err := m.store.GetPodcast(ctx, episode.PodcastID)
	if err != nil {
		m.failEpisode(ctx, episode.ID, fmt.Errorf("suscripción: %w", err))
		return
	}
	dirs, err := m.directories.Get(ctx)
	if err != nil {
		m.failEpisode(ctx, episode.ID, fmt.Errorf("carpetas de biblioteca: %w", err))
		return
	}
	podcastDirs := library.PathsForKind(dirs, library.DirectoryPodcasts)
	if len(podcastDirs) == 0 {
		m.failEpisode(ctx, episode.ID, errors.New("no hay carpetas de podcasts configuradas"))
		return
	}
	if m.media == nil {
		m.failEpisode(ctx, episode.ID, errors.New("las herramientas de media no están configuradas"))
		return
	}
	if err := m.store.StartEpisode(ctx, episode.ID); err != nil {
		m.logger.Error("start podcast episode", "id", episode.ID, "error", err)
		return
	}

	staging := filepath.Join(m.dataDir, "staging", "podcast-"+episode.ID)
	_ = os.RemoveAll(staging)
	if err := os.MkdirAll(staging, 0o750); err != nil {
		m.failEpisode(ctx, episode.ID, fmt.Errorf("crear staging: %w", err))
		return
	}
	defer func() { _ = os.RemoveAll(staging) }()

	downloaded, err := m.download(ctx, episode, staging)
	if err != nil {
		if ctx.Err() == nil {
			m.failEpisode(ctx, episode.ID, fmt.Errorf("descargar: %w", err))
		}
		return
	}
	probe, err := m.media.Probe(ctx, downloaded)
	if err != nil || probe.DurationMs <= 0 || probe.Codec == "" {
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			err = errors.New("ffprobe no devolvió duración o códec")
		}
		m.failEpisode(ctx, episode.ID, fmt.Errorf("verificar: %w", err))
		return
	}
	if err := m.store.SetEpisodeImporting(ctx, episode.ID); err != nil {
		m.logger.Error("mark podcast importing", "id", episode.ID, "error", err)
	}
	extension := filepath.Ext(downloaded)
	if extension == "" {
		extension = ".mp3"
	}
	tagged := filepath.Join(staging, "tagged"+extension)
	if err := m.media.Tag(ctx, downloaded, tagged, TagMetadata{
		Title: episode.Title, Artist: podcast.Title, Album: podcast.Title,
		AlbumArtist: podcast.Title,
	}); err != nil {
		if ctx.Err() == nil {
			m.failEpisode(ctx, episode.ID, fmt.Errorf("etiquetar: %w", err))
		}
		return
	}
	destinationDir := filepath.Join(podcastDirs[0], sanitizeSegment(podcast.Title, maxFolderName))
	if err := os.MkdirAll(destinationDir, 0o750); err != nil {
		m.failEpisode(ctx, episode.ID, fmt.Errorf("crear carpeta de destino: %w", err))
		return
	}
	destination, err := uniqueDestination(destinationDir, sanitizeSegment(episode.Title, maxFileName), strings.ToLower(extension))
	if err != nil {
		m.failEpisode(ctx, episode.ID, err)
		return
	}
	if err := copyFileAtomic(tagged, destination); err != nil {
		m.failEpisode(ctx, episode.ID, fmt.Errorf("copiar a la biblioteca: %w", err))
		return
	}
	trackID, err := m.scanner.IndexPodcastFile(ctx, destination)
	if err != nil {
		_ = os.Remove(destination)
		m.failEpisode(ctx, episode.ID, fmt.Errorf("indexar: %w", err))
		return
	}
	if err := m.tracks.AddTrackSource(ctx, trackID, "podcast", episode.GUID, episode.EnclosureURL); err != nil {
		m.logger.Warn("record podcast track source", "track_id", trackID, "error", err)
	}
	if err := m.store.MarkEpisodeReady(ctx, episode.ID, trackID, destination); err != nil {
		m.logger.Error("mark podcast episode ready", "id", episode.ID, "error", err)
	}
}

func (m *Manager) failEpisode(ctx context.Context, id string, err error) {
	if ctx.Err() != nil {
		return
	}
	m.logger.Warn("podcast episode failed", "id", id, "error", err)
	if markErr := m.store.FailEpisode(ctx, id, err.Error()); markErr != nil {
		m.logger.Error("record podcast failure", "id", id, "error", markErr)
	}
}

func (m *Manager) download(ctx context.Context, episode Episode, staging string) (string, error) {
	parsed, err := url.Parse(episode.EnclosureURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("el enlace del episodio no es una URL http(s) válida")
	}
	if err := validateRemoteURL(ctx, episode.EnclosureURL, m.allowPrivateHosts); err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, episode.EnclosureURL, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "Audiofonyx")
	request.Header.Set("Accept", "audio/*,*/*;q=0.8")
	response, err := m.client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", response.StatusCode)
	}
	extension := audioExtension(response.Request.URL.Path, response.Header.Get("Content-Type"))
	path := filepath.Join(staging, "source"+extension)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}

	var lastPercent = -1.0
	var lastUpdate time.Time
	onProgress := func(done, total int64) {
		if total <= 0 || ctx.Err() != nil {
			return
		}
		percent := float64(done) / float64(total)
		now := time.Now()
		if percent-lastPercent < 0.02 && now.Sub(lastUpdate) < 500*time.Millisecond {
			return
		}
		lastPercent = percent
		lastUpdate = now
		_ = m.store.SetEpisodeProgress(ctx, episode.ID, percent)
	}
	reader := &progressReader{reader: response.Body, total: response.ContentLength, onProgress: onProgress}
	written, copyErr := io.Copy(file, io.LimitReader(reader, defaultEpisodeLimit+1))
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if written > defaultEpisodeLimit {
		return "", errors.New("el episodio supera el límite de descarga")
	}
	if response.ContentLength > 0 && written != response.ContentLength {
		return "", io.ErrUnexpectedEOF
	}
	onProgress(written, written)
	return path, nil
}

type progressReader struct {
	reader     io.Reader
	total      int64
	done       int64
	onProgress func(done, total int64)
}

func (p *progressReader) Read(buffer []byte) (int, error) {
	count, err := p.reader.Read(buffer)
	p.done += int64(count)
	if p.onProgress != nil {
		p.onProgress(p.done, p.total)
	}
	return count, err
}

func audioExtension(path, contentType string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".m4a", ".aac", ".ogg", ".oga", ".opus", ".wav", ".flac":
		return strings.ToLower(filepath.Ext(path))
	}
	mediaType, _, _ := mime.ParseMediaType(contentType)
	switch strings.ToLower(mediaType) {
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/mp4", "audio/x-m4a", "audio/m4a":
		return ".m4a"
	case "audio/aac":
		return ".aac"
	case "audio/ogg", "application/ogg":
		return ".ogg"
	case "audio/opus":
		return ".opus"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/flac", "audio/x-flac":
		return ".flac"
	default:
		return ".mp3"
	}
}

func copyFileAtomic(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	part := destination + ".part"
	_ = os.Remove(part)
	out, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(part)
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		_ = os.Remove(part)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(part)
		return err
	}
	if err := os.Rename(part, destination); err != nil {
		_ = os.Remove(part)
		return err
	}
	return nil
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
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			builder.WriteRune('_')
		} else {
			builder.WriteRune(r)
		}
	}
	cleaned := strings.Join(strings.Fields(builder.String()), " ")
	cleaned = strings.Trim(cleaned, ". ")
	if cleaned == "" {
		return "sin-titulo"
	}
	if utf8.RuneCountInString(cleaned) > 110 {
		cleaned = strings.TrimSpace(string([]rune(cleaned)[:110]))
	}
	for len(cleaned) > maxBytes {
		_, size := utf8.DecodeLastRuneInString(cleaned)
		cleaned = strings.TrimSpace(cleaned[:len(cleaned)-size])
	}
	return cleaned
}
