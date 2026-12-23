package httpapi

import (
	"net/http"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/playback"
)

func TestPersonalPlaybackAndPodcastProgressUseOwnedState(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Playback = playback.New()
	legacy := opts.Playback
	legacy.SetQueue([]string{"legacy"}, "legacy")
	legacy.SetNowPlaying("legacy")
	admin := personalFixtureSession(t, opts.Auth, "playback-a", auth.RoleAdmin)
	member := personalFixtureSession(t, opts.Auth, "playback-b", auth.RoleListener)
	handler := New(opts)
	call := func(cookie, method, path, body string, want int) (bool, *http.Response) {
		t.Helper()
		w := personalFixtureCall(t, handler, cookie, method, path, body, want)
		return w.Header().Get("Cache-Control") == "no-store", w.Result()
	}
	state := func(cookie, method, path, body string, want int) playback.State {
		t.Helper()
		w := personalFixtureCall(t, handler, cookie, method, path, body, want)
		return decodePersonalFixture[playback.State](t, w)
	}
	const queue = "/api/v1/playback/queue"
	const now = "/api/v1/playback/now-playing"
	call("", "GET", queue, "", 401)
	a := state(admin, "POST", queue, `{"device_id":"phone","track_ids":["fixture-a"],"current_id":"fixture-a","position_ms":1200,"revision":0}`, 200)
	if a.CurrentID != "fixture-a" || a.PositionMS != 1200 || a.Revision != 1 {
		t.Fatalf("unexpected queue: %+v", a)
	}
	a = state(admin, "POST", now, `{"device_id":"phone","track_id":"fixture-a","revision":1}`, 200)
	if a.NowPlayingID != "fixture-a" || a.PositionMS != 1200 || a.Revision != 2 {
		t.Fatalf("unexpected playback: %+v", a)
	}
	b := state(member, "GET", queue+"?device_id=phone", "", 200)
	if len(b.TrackIDs) != 0 || b.NowPlayingID != "" || b.Revision != 0 {
		t.Fatal("cross-account playback read")
	}
	state(member, "POST", queue, `{"device_id":"phone","track_ids":["fixture-b"],"current_id":"fixture-b"}`, 200)
	state(admin, "POST", queue, `{"device_id":"tablet","track_ids":["tablet"],"current_id":"tablet"}`, 200)
	call(admin, "POST", queue, `{"device_id":"phone","track_ids":[],"revision":1}`, 409)
	if got := state(admin, "GET", queue+"?device_id=phone", "", 200); got.CurrentID != "fixture-a" || got.Revision != 2 {
		t.Fatalf("lost isolated playback: %+v", got)
	}
	if got := state(admin, "GET", queue+"?device_id=tablet", "", 200); got.CurrentID != "tablet" {
		t.Fatalf("lost device state: %+v", got)
	}
	if current, pending, _ := legacy.Snapshot(); current != "legacy" || len(pending) != 1 || pending[0] != "legacy" {
		t.Fatal("native playback touched legacy state")
	}
	_, err := db.ExecContext(t.Context(), `
		INSERT INTO podcasts (id,feed_url,title,created_at,updated_at) VALUES ('show','https://fixture.invalid/feed','Show','2025-01-01','2025-01-01');
		INSERT INTO podcast_episodes (id,podcast_id,guid,title,enclosure_url,created_at,updated_at)
		VALUES ('episode','show','fixture','Episode','https://fixture.invalid/audio','2025-01-01','2025-01-01');
	`)
	if err != nil {
		t.Fatal(err)
	}
	const progress = "/api/v1/podcasts/episodes/episode/progress"
	heard := func(cookie string, want int) []playback.EpisodeProgress {
		t.Helper()
		w := personalFixtureCall(t, handler, cookie, "GET", "/api/v1/podcasts/progress", "", want)
		if want != 200 {
			return nil
		}
		return decodePersonalFixture[struct {
			Progress []playback.EpisodeProgress `json:"progress"`
		}](t, w).Progress
	}
	call(member, "PUT", progress, `{"position_ms":12345,"completed":false,"revision":0}`, 200)
	call(member, "PUT", progress, `{"position_ms":2,"completed":true,"revision":0}`, 409)
	p := decodePersonalFixture[playback.EpisodeProgress](t, personalFixtureCall(t, handler, admin, "GET", progress, "", 200))
	if p.PositionMS != 0 || p.Revision != 0 {
		t.Fatal("podcast position leaked to another user")
	}
	if got := heard(member, 200); len(got) != 1 || got[0].EpisodeID != "episode" || got[0].PositionMS != 12345 {
		t.Fatalf("unexpected heard list: %+v", got)
	}
	if got := heard(admin, 200); len(got) != 0 {
		t.Fatalf("heard list leaked to another user: %+v", got)
	}
	heard("", 401)
	path := db.Path
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := database.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	opts.DB = reopened.DB
	opts.Auth = auth.NewStore(reopened.DB)
	handler = New(opts)
	if got := state(admin, "GET", queue+"?device_id=phone", "", 200); got.CurrentID != "fixture-a" || got.PositionMS != 1200 {
		t.Fatalf("playback did not survive restart: %+v", got)
	}
	p = decodePersonalFixture[playback.EpisodeProgress](t, personalFixtureCall(t, handler, member, "GET", progress, "", 200))
	if p.PositionMS != 12345 || p.Completed || p.Revision != 1 {
		t.Fatalf("progress did not survive restart: %+v", p)
	}
}
