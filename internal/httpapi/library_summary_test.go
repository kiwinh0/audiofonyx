package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestLibrarySummaryProjectsIndexedMusicOnly(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	cfg := settings.New(db.DB)
	opts.Directories = library.NewDirectoryStore(cfg)
	opts.Library = library.NewStore(db.DB)
	root := t.TempDir()
	music := filepath.Join(root, "a", "music")
	nested := filepath.Join(music, "live")
	podcasts := filepath.Join(music, "episodes")
	other := filepath.Join(root, "b", "music")
	reserved := filepath.Join(root, "c", "music (2)")
	dirs := []library.Directory{{Path: other, Kind: library.DirectoryMusic}, {Path: podcasts, Kind: library.DirectoryPodcasts}, {Path: nested, Kind: library.DirectoryMusic}, {Path: music, Kind: library.DirectoryMusic}, {Path: reserved, Kind: library.DirectoryMusic}}
	for _, d := range dirs {
		if err := os.MkdirAll(d.Path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := opts.Directories.Set(ctx, dirs); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		if _, e := db.ExecContext(ctx, query, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("INSERT INTO artists (id,name,name_key,created_at) VALUES ('a','A','a',''),('b','B','b',''),('p','P','p','')")
	exec("INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('a','A','a','a',''),('b','B','b','a',''),('p','P','p','p','')")
	add := func(id, path, album, artist string, size int, missing any) {
		exec("INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at,missing_at) VALUES (?,?,?,0,?,?,?,'','',?)", id, path, size, id, artist, album, missing)
	}
	// No track file is created; indexed metadata alone answers this request.
	add("one", filepath.Join(music, "one.mp3"), "a", "a", 10, nil)
	add("two", filepath.Join(nested, "two.mp3"), "a", "a", 20, nil)
	add("three", filepath.Join(other, "three.mp3"), "b", "b", 30, nil)
	add("sibling", filepath.Join(root, "a", "music-old", "four.mp3"), "b", "b", 40, nil)
	add("missing", filepath.Join(music, "missing.mp3"), "p", "p", 500, "marked unavailable")
	add("nested-podcast", filepath.Join(podcasts, "rss.mp3"), "p", "p", 600, nil)
	add("known-podcast", filepath.Join(root, "removed", "rss.mp3"), "p", "p", 700, nil)
	exec("INSERT INTO track_sources (track_id,provider,provider_id,url,acquired_at) VALUES ('known-podcast','podcast','fixture','','')")
	add("linked-podcast", filepath.Join(music, "linked.mp3"), "p", "p", 800, nil)
	exec("INSERT INTO podcasts (id,feed_url,title,created_at,updated_at) VALUES ('rss','http://fixture.invalid/feed','Fixture','','')")
	episode := func(id, state string, track any) {
		exec("INSERT INTO podcast_episodes (id,podcast_id,guid,title,enclosure_url,state,track_id,created_at,updated_at) VALUES (?,'rss',?,?,'',?,?,'','')", id, id, id, state, track)
	}
	episode("e1", "ready", "linked-podcast")
	episode("e2", "ready", "linked-podcast")
	episode("missing", "ready", "missing")
	episode("pending", "new", nil)
	episode("phantom", "ready", nil)
	handler := New(opts)
	check := func(s string, code int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/settings/library-summary", nil)
		if s != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: s})
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, r)
		if out.Code != code {
			t.Fatalf("status=%d want %d: %s", out.Code, code, out.Body)
		}
		return out
	}
	check("", 401)
	create := func(name, role string) string {
		u, e := opts.Auth.CreateUser(ctx, name, "fixture-strong-password", role)
		if e != nil {
			t.Fatal(e)
		}
		s, e := opts.Auth.CreateSession(ctx, u.ID, time.Hour)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	admin := create("summary-admin", auth.RoleAdmin)
	listener := create("summary-listener", auth.RoleListener)
	check("", 401)
	check(listener, 403)
	out := check(admin, 200)
	var got library.IndexedMusicSummary
	if e := json.Unmarshal(out.Body.Bytes(), &got); e != nil {
		t.Fatal(e)
	}
	want := library.IndexedMusicSummary{Podcasts: library.IndexedPodcastSummary{Shows: 1, Episodes: 5, Downloaded: 2, SizeBytes: 800}, Tracks: 4, Albums: 2, Artists: 2, SizeBytes: 100, UnassignedTracks: 1, UnassignedBytes: 40, Folders: []library.IndexedMusicFolder{
		{Name: "music", Tracks: 1, SizeBytes: 10}, {Name: "live", Tracks: 1, SizeBytes: 20},
		{Name: "music (3)", Tracks: 1, SizeBytes: 30}, {Name: "music (2)"},
	}}
	if !reflect.DeepEqual(got, want) || strings.Contains(out.Body.String(), root) || out.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("summary=%s want %+v", out.Body, want)
	}
	if _, err := opts.Directories.Set(ctx, []library.Directory{}); err != nil {
		t.Fatal(err)
	}
	exec("DELETE FROM tracks")
	empty := check(admin, 200)
	if !strings.Contains(empty.Body.String(), `"folders":[]`) {
		t.Fatalf("expected literal empty array: %s", empty.Body)
	}
}
