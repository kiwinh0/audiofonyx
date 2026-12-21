package podcast

import (
	"context"
	"testing"
)

func TestAutoDownloadQueuesNewEpisodesAndRefreshAddsThem(t *testing.T) {
	env := newPodcastTestEnv(t)
	detail, err := env.manager.AddSubscription(env.ctx, env.server.URL+"/feed.xml")
	if err != nil {
		t.Fatalf("AddSubscription: %v", err)
	}
	// Stop the worker so the test can inspect queued states deterministically.
	env.cancel()
	manager := NewManager(Config{Store: env.store, AllowPrivateHosts: true})
	ctx := context.Background()
	enabled, err := manager.SetAutoDownload(ctx, detail.ID, true)
	if err != nil || !enabled.AutoDownload {
		t.Fatalf("SetAutoDownload = %+v err=%v", enabled, err)
	}
	if len(enabled.Episodes) != 1 || enabled.Episodes[0].State != StateQueued || enabled.Episodes[0].Attempts != 1 {
		t.Fatalf("auto queued episode = %+v", enabled.Episodes)
	}
	if _, err := env.store.RefreshFeed(ctx, detail.ID, Feed{
		Title: "Podcast de prueba",
		Episodes: []FeedEpisode{
			{GUID: "ep-1", Title: "Episodio uno", EnclosureURL: env.server.URL + "/audio/ep1.mp3", DurationMs: 60000},
			{GUID: "ep-2", Title: "Episodio dos", EnclosureURL: env.server.URL + "/audio/ep2.mp3", DurationMs: 30000},
		},
	}); err != nil {
		t.Fatalf("RefreshFeed: %v", err)
	}
	refreshed, err := manager.RefreshPodcast(ctx, detail.ID)
	if err != nil {
		t.Fatalf("RefreshPodcast: %v", err)
	}
	for _, episode := range refreshed.Episodes {
		if episode.State != StateQueued {
			t.Fatalf("episode after auto refresh = %+v", episode)
		}
	}
	disabled, err := manager.SetAutoDownload(ctx, detail.ID, false)
	if err != nil || disabled.AutoDownload {
		t.Fatalf("disable auto = %+v err=%v", disabled, err)
	}
	if len(disabled.Episodes) != 2 || disabled.Episodes[0].State != StateQueued {
		t.Fatalf("disable changed queued episodes = %+v", disabled.Episodes)
	}
}
