package podcast

import (
	"context"
	"testing"
)

func TestAutoDownloadQueuesOnlyEpisodesFoundLater(t *testing.T) {
	env := newPodcastTestEnv(t)
	detail, err := env.manager.AddSubscription(env.ctx, env.server.URL+"/feed.xml")
	if err != nil {
		t.Fatalf("AddSubscription: %v", err)
	}
	// Stop the worker so the test can inspect queued states deterministically.
	env.cancel()
	manager := NewManager(Config{Store: env.store, AllowPrivateHosts: true})
	ctx := context.Background()
	refresh := func(guids ...string) map[string]Episode {
		t.Helper()
		feed := Feed{Title: "Podcast de prueba"}
		for _, guid := range guids {
			feed.Episodes = append(feed.Episodes, FeedEpisode{
				GUID: guid, Title: guid, EnclosureURL: env.server.URL + "/audio/" + guid + ".mp3", DurationMs: 60000,
			})
		}
		refreshed, err := env.store.RefreshFeed(ctx, detail.ID, feed)
		if err != nil {
			t.Fatalf("RefreshFeed: %v", err)
		}
		episodes := make(map[string]Episode)
		for _, episode := range refreshed.Episodes {
			episodes[episode.GUID] = episode
		}
		return episodes
	}

	enabled, err := manager.SetAutoDownload(ctx, detail.ID, true)
	if err != nil || !enabled.AutoDownload {
		t.Fatalf("SetAutoDownload = %+v err=%v", enabled, err)
	}
	if len(enabled.Episodes) != 1 || enabled.Episodes[0].State != StateNew {
		t.Fatalf("enabling queued the back catalogue: %+v", enabled.Episodes)
	}
	// A refresh through the manager keeps the old episode alone too.
	if refreshed, err := manager.RefreshPodcast(ctx, detail.ID); err != nil || refreshed.Episodes[0].State != StateNew {
		t.Fatalf("RefreshPodcast = %+v err=%v", refreshed, err)
	}
	episodes := refresh("ep-1", "ep-2")
	if episodes["ep-1"].State != StateNew || episodes["ep-2"].State != StateQueued || episodes["ep-2"].Attempts != 1 {
		t.Fatalf("episodes after refresh = %+v", episodes)
	}

	disabled, err := manager.SetAutoDownload(ctx, detail.ID, false)
	if err != nil || disabled.AutoDownload {
		t.Fatalf("disable auto = %+v err=%v", disabled, err)
	}
	episodes = refresh("ep-1", "ep-2", "ep-3")
	if episodes["ep-2"].State != StateQueued || episodes["ep-3"].State != StateNew {
		t.Fatalf("episodes after disabling = %+v", episodes)
	}
}
