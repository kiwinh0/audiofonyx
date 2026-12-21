package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestInternalNotificationsHTTP(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	wire := func(db *database.DB) (http.Handler, *acquisition.Store) {
		opts.DB = db.DB
		opts.Auth = auth.NewStore(db.DB)
		store := acquisition.NewStore(db.DB)
		opts.Acquisitions = acquisition.NewManager(acquisition.ManagerConfig{Store: store})
		return New(opts), store // No acquisition workers or network calls.
	}
	handler, store := wire(db)
	create := func(name, role string) string {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, name, "synthetic-password", role)
		if err != nil {
			t.Fatal(err)
		}
		session, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	invoke := func(method, path, session, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: %d != %d: %s", method, path, rec.Code, status, rec.Body)
		}
		return rec
	}
	const route = "/api/v1/auth/notifications"
	const requests = "/api/v1/acquisition/requests"
	invoke("GET", route, "", "", 401)
	owner := create("owner", auth.RoleListener)
	other := create("other", auth.RoleListener)
	admin := create("reviewer", auth.RoleAdmin)
	secondAdmin := create("reviewer-two", auth.RoleAdmin)
	invoke("GET", route, "", "", 401)
	invoke("GET", route+"?before=-1", owner, "", 400)
	invoke("POST", route+"/read", owner, `{"id":1,"through_id":2}`, 400)
	read := func(session, query string) notificationsPage {
		t.Helper()
		rec := invoke("GET", route+query, session, "", 200)
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("private feed cache control missing")
		}
		var page notificationsPage
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if page.Notifications == nil {
			t.Fatal("empty list should be []")
		}
		return page
	}
	check := func(session string, unread int, kinds ...string) notificationsPage {
		t.Helper()
		got := read(session, "")
		actual := []string{}
		for _, item := range got.Notifications {
			actual = append(actual, item.Kind)
		}
		if got.Unread != unread || strings.Join(actual, ",") != strings.Join(kinds, ",") {
			t.Fatalf("feed unread %d vs %d, events: %v vs %v", got.Unread, unread, actual, kinds)
		}
		return got
	}
	createRequest := func(title, session string) acquisition.MusicRequest {
		t.Helper()
		var item acquisition.MusicRequest
		rec := invoke("POST", requests, session, fmt.Sprintf(`{"title":%q}`, title), 201)
		if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
			t.Fatal(err)
		}
		return item
	}
	review := func(id, decision string) acquisition.MusicRequest {
		t.Helper()
		var item acquisition.MusicRequest
		rec := invoke("PUT", requests+"/"+id, admin, fmt.Sprintf(`{"decision":%q}`, decision), 200)
		if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
			t.Fatal(err)
		}
		return item
	}
	first := createRequest("Demo Track", owner)
	second := createRequest("Second Track", other)
	check(owner, 0)
	check(other, 0)
	page := check(admin, 2, "request_pending", "request_pending")
	if page.PendingRequests == nil || *page.PendingRequests != 2 {
		t.Fatal("incorrect pending count")
	}
	snapshot := page.Notifications[0].ID
	invoke("POST", route+"/read", owner, fmt.Sprintf(`{"id":%d}`, snapshot), 200)
	check(admin, 2, "request_pending", "request_pending")
	invoke("POST", route+"/read", admin, fmt.Sprintf(`{"through_id":%d}`, snapshot), 200)
	invoke("POST", route+"/read", admin, fmt.Sprintf(`{"through_id":%d}`, snapshot), 200)
	check(admin, 0, "request_pending", "request_pending")
	check(secondAdmin, 2, "request_pending", "request_pending")
	approved := review(first.ID, "approve")
	if approved.WantedID == nil {
		t.Fatal("approved request not enqueued")
	}
	review(second.ID, "reject")
	invoke("PUT", requests+"/"+first.ID, admin, `{"decision":"approve"}`, 409)
	if p := check(admin, 0, "request_pending", "request_pending"); p.PendingRequests == nil || *p.PendingRequests != 0 {
		t.Fatal("pending did not clear")
	}
	p := check(owner, 1, "request_approved")
	if p.PendingRequests != nil || p.Notifications[0].Href != "/downloads" {
		t.Fatal("wrong owner audience/action")
	}
	check(other, 1, "request_rejected")

	job := *approved.WantedID
	retryAt := time.Now().Add(time.Hour).Unix()
	if err := store.RecordFailure(ctx, job, "off-network fixture", acquisition.StateQueued, 1, &retryAt); err != nil {
		t.Fatal(err)
	}
	check(owner, 1, "request_approved")
	if err := store.RecordFailure(ctx, job, "internal fixture detail", acquisition.StateFailed, 2, nil); err != nil {
		t.Fatal(err)
	}
	p = check(owner, 2, "request_failed", "request_approved")
	if strings.Contains(invoke("GET", route, owner, "", 200).Body.String(), "internal fixture detail") {
		t.Fatal("private internal error leaked")
	}
	check(admin, 1, "download_failed", "request_pending", "request_pending")
	if changed, err := store.Retry(ctx, job); err != nil || !changed {
		t.Fatalf("retry: %v %v", changed, err)
	}
	check(owner, 2, "request_failed", "request_approved")
	file := filepath.Join(t.TempDir(), "sample.mp3")
	if err := os.WriteFile(file, []byte("synthetic indexed fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO artists (id,name,name_key,created_at) VALUES ('artist','Band','band','now')`,
		`INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('album','Disc','disc','artist','now')`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at) VALUES ('track',?,25,0,'Demo Track','artist','album','now','now')`, file); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE wanted_tracks SET state='importing' WHERE id=?`, job); err != nil {
		t.Fatal(err)
	}
	if err := store.MarkReady(ctx, job, "track"); err != nil {
		t.Fatal(err)
	}
	p = check(owner, 3, "request_available", "request_failed", "request_approved")
	if p.Notifications[0].Href != "/library/albums/album" {
		t.Fatalf("available link: %q", p.Notifications[0].Href)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if p = check(owner, 3, "request_available", "request_failed", "request_approved"); p.Notifications[0].Href != "" {
		t.Fatal("stale track link")
	}
	invoke("POST", route+"/read", owner, fmt.Sprintf(`{"id":%d}`, p.Notifications[0].ID), 200)
	invoke("DELETE", "/api/v1/acquisition/wanted", admin, "", 200)
	path := db.Path
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	handler, _ = wire(reopened)
	if p = check(owner, 2, "request_available", "request_failed", "request_approved"); !p.Notifications[0].Read {
		t.Fatal("read receipt lost after restart/history clear")
	}
	p = read(owner, "?limit=1")
	if len(p.Notifications) != 1 || p.NextCursor != p.Notifications[0].ID {
		t.Fatal("first page missing a stable cursor")
	}
	next := read(owner, fmt.Sprintf("?limit=1&before=%d", p.NextCursor))
	if len(next.Notifications) != 1 || next.Notifications[0].Kind != "request_failed" || next.Notifications[0].ID >= p.NextCursor {
		t.Fatal("incorrect cursor page")
	}
	for i := 0; i < 101; i++ {
		createRequest(fmt.Sprintf("Pending %03d", i), owner)
	}
	p = read(admin, "?limit=1")
	if p.PendingRequests == nil || *p.PendingRequests != 101 || len(p.Notifications) != 1 {
		t.Fatalf("wrong pending count beyond list limit: %+v", p)
	}
	invoke("POST", route+"/read", admin, fmt.Sprintf(`{"through_id":%d}`, p.Notifications[0].ID), 200)
	if p = read(admin, "?limit=1"); p.PendingRequests == nil || *p.PendingRequests != 101 || p.Unread != 0 {
		t.Fatal("mark read changed pending or failed")
	}
	check(other, 1, "request_rejected")
}
