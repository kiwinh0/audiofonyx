package podcast

import "testing"

func TestHomeSeparatesNewAndStartedEpisodesForEachListener(t *testing.T) {
	env := newPodcastTestEnv(t)
	detail, err := env.manager.AddSubscription(env.ctx, env.server.URL+"/feed.xml")
	if err != nil {
		t.Fatal(err)
	}
	id := detail.Episodes[0].ID
	home := func(user string) HomePreview {
		t.Helper()
		preview, err := env.store.HomePreview(env.ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		return preview
	}
	if got := home("a"); len(got.NewEpisodes) != 0 || got.Started != nil {
		t.Fatalf("an episode that is not downloaded is on Home: %+v", got)
	}
	if _, err := env.manager.DownloadEpisode(env.ctx, id); err != nil {
		t.Fatal(err)
	}
	eventPollEpisode(t, env.store, id, StateReady)
	if _, err := env.store.db.ExecContext(env.ctx, `INSERT INTO users (id, username, password_hash, role, created_at)
		VALUES ('a', 'a', 'x', 'listener', ''), ('b', 'b', 'x', 'listener', '')`); err != nil {
		t.Fatal(err)
	}
	if got := home("a"); len(got.NewEpisodes) != 1 || got.NewEpisodes[0].PodcastTitle != detail.Title || got.Started != nil {
		t.Fatalf("downloaded episode: %+v", got)
	}
	heard := func(position, completed int) {
		t.Helper()
		if _, err := env.store.db.ExecContext(env.ctx, `INSERT OR REPLACE INTO user_podcast_progress
			(user_id, episode_id, position_ms, completed, revision, updated_at) VALUES ('a', ?, ?, ?, 1, '')`, id, position, completed); err != nil {
			t.Fatal(err)
		}
	}
	heard(20000, 0)
	if got := home("a"); len(got.NewEpisodes) != 0 || got.Started == nil || got.Started.PositionMs != 20000 {
		t.Fatalf("started episode: %+v", got)
	}
	if got := home("b"); len(got.NewEpisodes) != 1 || got.Started != nil {
		t.Fatalf("another listener: %+v", got)
	}
	heard(0, 1)
	if got := home("a"); len(got.NewEpisodes) != 0 || got.Started != nil {
		t.Fatalf("finished episode: %+v", got)
	}
}
