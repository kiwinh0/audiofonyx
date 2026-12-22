package podcast

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

type podcastTestMedia struct {
	probe library.ProbeResult
}

func (m *podcastTestMedia) Probe(_ context.Context, _ string) (library.ProbeResult, error) {
	result := m.probe
	if result.DurationMs == 0 {
		result.DurationMs = 60000
	}
	if result.Codec == "" {
		result.Codec = "mp3"
	}
	return result, nil
}

func (m *podcastTestMedia) Tag(_ context.Context, input, output string, _ TagMetadata) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	return os.WriteFile(output, data, 0o600)
}

type podcastPathInspector struct {
	root string
}

func (p podcastPathInspector) Inspect(_ context.Context, path string) (library.AudioMetadata, error) {
	rel, err := filepath.Rel(p.root, path)
	if err != nil {
		return library.AudioMetadata{}, err
	}
	parts := strings.Split(rel, string(os.PathSeparator))
	title := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	artist, album := "Unknown Artist", "Unknown Album"
	if len(parts) >= 2 {
		artist, album = parts[len(parts)-2], parts[len(parts)-2]
	}
	return library.AudioMetadata{
		Title: title, Artist: artist, AlbumArtist: artist, Album: album,
		DurationMs: 60000, Codec: "mp3",
	}, nil
}

type podcastTestEnv struct {
	ctx     context.Context
	cancel  context.CancelFunc
	manager *Manager
	store   *Store
	tracks  *library.Store
	root    string
	server  *httptest.Server
}

func newPodcastTestEnv(t *testing.T) *podcastTestEnv {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	dataDir := t.TempDir()
	db, err := database.Open(ctx, filepath.Join(dataDir, "podcast.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	root := t.TempDir()
	settingsStore := settings.New(db.DB)
	directories := library.NewDirectoryStore(settingsStore)
	if _, err := directories.Set(ctx, []library.Directory{{Path: root, Kind: library.DirectoryPodcasts}}); err != nil {
		t.Fatalf("set directories: %v", err)
	}
	tracks := library.NewStore(db.DB)
	scanner := library.NewScanner(db.DB, podcastPathInspector{root: root})
	store := NewStore(db.DB)

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		switch r.URL.Path {
		case "/feed.xml":
			feed := fmt.Sprintf(samplePodcastFeed, base)
			w.Header().Set("Content-Type", "application/rss+xml")
			_, _ = w.Write([]byte(feed))
		case "/audio/ep1.mp3":
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = w.Write([]byte("fake episode audio"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	manager := NewManager(Config{
		Store: store, DataDir: dataDir, Directories: directories, Tracks: tracks,
		Scanner: scanner, Media: &podcastTestMedia{}, HTTPClient: server.Client(),
		AllowPrivateHosts: true,
	})
	go manager.Run(ctx)
	return &podcastTestEnv{
		ctx: ctx, cancel: cancel, manager: manager, store: store, tracks: tracks,
		root: root, server: server,
	}
}

const samplePodcastFeed = `<?xml version="1.0"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd">
<channel>
  <title>Podcast de prueba</title>
  <itunes:author>Radio Test</itunes:author>
  <description>Un podcast para probar</description>
  <item>
    <title>Episodio uno</title>
    <guid>ep-1</guid>
    <pubDate>Mon, 01 Dec 2025 10:30:00 +0100</pubDate>
    <enclosure url="%[1]s/audio/ep1.mp3" type="audio/mpeg" length="18"/>
    <itunes:duration>60</itunes:duration>
  </item>
</channel>
</rss>`

func eventPollEpisode(t *testing.T, store *Store, id string, want string) Episode {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		episode, err := store.GetEpisode(context.Background(), id)
		if err != nil {
			t.Fatalf("get episode: %v", err)
		}
		if episode.State == want {
			return episode
		}
		if episode.State == StateFailed {
			t.Fatalf("episode failed: %s", episode.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("episode did not reach %s", want)
	return Episode{}
}

func TestPodcastSubscriptionDownloadImportRefresh(t *testing.T) {
	env := newPodcastTestEnv(t)
	ctx := env.ctx
	detail, err := env.manager.AddSubscription(ctx, env.server.URL+"/feed.xml")
	if err != nil {
		t.Fatalf("AddSubscription: %v", err)
	}
	if detail.Title != "Podcast de prueba" || detail.Author != "Radio Test" || len(detail.Episodes) != 1 || detail.EpisodeCount != 1 {
		t.Fatalf("subscribed detail = %+v", detail)
	}
	if _, err := env.manager.AddSubscription(ctx, env.server.URL+"/feed.xml"); err != ErrAlreadyExists {
		t.Fatalf("duplicate subscription error = %v", err)
	}
	episode := detail.Episodes[0]
	if episode.State != StateNew || episode.DurationMs != 60000 || episode.GUID != "ep-1" {
		t.Fatalf("new episode = %+v", episode)
	}
	queued, err := env.manager.DownloadEpisode(ctx, episode.ID)
	if err != nil {
		t.Fatalf("DownloadEpisode: %v", err)
	}
	if queued.State != StateQueued || queued.Attempts != 1 {
		t.Fatalf("queued episode = %+v", queued)
	}
	ready := eventPollEpisode(t, env.store, episode.ID, StateReady)
	if ready.TrackID == "" || ready.Progress != 1 || ready.FilePath == "" {
		t.Fatalf("ready episode = %+v", ready)
	}
	expectedDir := filepath.Join(env.root, "Podcast de prueba")
	if filepath.Dir(ready.FilePath) != expectedDir {
		t.Fatalf("episode file = %q, want it under %q", ready.FilePath, expectedDir)
	}
	if _, err := os.Stat(ready.FilePath); err != nil {
		t.Fatalf("imported episode missing: %v", err)
	}
	if stats, err := env.tracks.Stats(ctx); err != nil || stats.Tracks != 0 {
		t.Fatalf("library stats = %+v err=%v", stats, err)
	}
	results, err := env.tracks.Search(ctx, "episodio", 10)
	if err != nil || len(results.Tracks) != 0 || len(results.Artists) != 0 || len(results.Albums) != 0 {
		t.Fatalf("podcast leaked into music search: %+v, %v", results, err)
	}
	track, err := env.tracks.Track(ctx, ready.TrackID)
	if err != nil || track.Artist != "Podcast de prueba" || track.Album != "Podcast de prueba" ||
		track.MediaKind != "podcast" || track.PodcastID != detail.ID || track.EpisodeID != episode.ID ||
		track.PodcastTitle != detail.Title {
		t.Fatalf("episode track metadata = %+v, %v", track, err)
	}
	if path, _, err := env.tracks.TrackFile(ctx, ready.TrackID); err != nil || path != ready.FilePath {
		t.Fatalf("episode stream path = %q, %v", path, err)
	}
	var provider, providerID, sourceURL string
	if err := env.store.db.QueryRow(`
		SELECT provider, provider_id, url FROM track_sources WHERE track_id = ?`, ready.TrackID,
	).Scan(&provider, &providerID, &sourceURL); err != nil {
		t.Fatalf("provenance query: %v", err)
	}
	if provider != "podcast" || providerID != "ep-1" || sourceURL != env.server.URL+"/audio/ep1.mp3" {
		t.Fatalf("provenance = %q %q %q", provider, providerID, sourceURL)
	}

	refreshed, err := env.store.RefreshFeed(ctx, detail.ID, Feed{
		Title: "Podcast de prueba", Author: "Radio Test", Description: "Actualizado",
		Episodes: []FeedEpisode{
			{GUID: "ep-1", Title: "Episodio uno (actualizado)", EnclosureURL: env.server.URL + "/audio/ep1.mp3", DurationMs: 60000},
			{GUID: "ep-2", Title: "Episodio dos", EnclosureURL: env.server.URL + "/audio/ep2.mp3", DurationMs: 30000},
		},
	})
	if err != nil {
		t.Fatalf("RefreshFeed: %v", err)
	}
	if refreshed.EpisodeCount != 2 || refreshed.ReadyCount != 1 || len(refreshed.Episodes) != 2 {
		t.Fatalf("refreshed detail = %+v", refreshed)
	}
	for _, item := range refreshed.Episodes {
		switch item.GUID {
		case "ep-1":
			if item.State != StateReady || item.TrackID != ready.TrackID || item.Title != "Episodio uno (actualizado)" {
				t.Fatalf("ready state was not preserved: %+v", item)
			}
		case "ep-2":
			if item.State != StateNew || item.TrackID != "" {
				t.Fatalf("new refreshed episode = %+v", item)
			}
		}
	}
	if err := env.store.DeletePodcast(ctx, detail.ID); err != nil {
		t.Fatalf("DeletePodcast: %v", err)
	}
	if _, err := env.store.GetPodcast(ctx, detail.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted podcast lookup error = %v", err)
	}
	if stats, err := env.tracks.Stats(ctx); err != nil || stats.Tracks != 0 {
		t.Fatalf("library after unsubscribe = %+v err=%v", stats, err)
	}
}
