package httpapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestDismissNotificationsPreservesOtherAccountsAndEvents(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	one := personalFixtureSession(t, opts.Auth, "dismiss-admin-one", auth.RoleAdmin)
	two := personalFixtureSession(t, opts.Auth, "dismiss-admin-two", auth.RoleAdmin)
	listener := personalFixtureSession(t, opts.Auth, "dismiss-listener", auth.RoleListener)
	h := New(opts)
	const route = "/api/v1/auth/notifications"
	call := func(session, method, suffix, body string, status int) {
		t.Helper()
		personalFixtureCall(t, h, session, method, route+suffix, body, status)
	}
	feed := func(session, query string) notificationsPage {
		t.Helper()
		return decodePersonalFixture[notificationsPage](t, personalFixtureCall(t, h, session, "GET", route+query, "", 200))
	}
	var listenerID string
	if err := db.QueryRowContext(t.Context(), "SELECT id FROM users WHERE username='dismiss-listener'").Scan(&listenerID); err != nil {
		t.Fatal(err)
	}
	add := func(recipient any, kind, ref string) int64 {
		t.Helper()
		result, err := db.ExecContext(t.Context(), `
			INSERT INTO internal_notifications(recipient_id,kind,title,reference_id,created_at)
			VALUES (?,?, 'Fixture', ?, '2026-01-01T00:00:00Z')`, recipient, kind, ref)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	read := add(nil, "request_pending", "shared-read")
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO music_requests(id, requester_id, title, artist, album, source_url,
		 duration_ms, musicbrainz_recording_id, musicbrainz_release_id, musicbrainz_release_group_id,
		 musicbrainz_artist_id, status, created_at)
		VALUES ('still-pending', ?, 'Pending', '', '', '', 0, '', '', '', '', 'pending', '2026-01-01T00:00:00Z')`,
		listenerID); err != nil {
		t.Fatal(err)
	}
	var unread int64
	if err := db.QueryRowContext(t.Context(), "SELECT id FROM internal_notifications WHERE reference_id='still-pending'").Scan(&unread); err != nil {
		t.Fatal(err)
	}
	private := add(listenerID, "request_approved", "private")
	late := add(nil, "request_pending", "future")
	body := func(key string, id int64) string { return fmt.Sprintf(`{"%s":%d}`, key, id) }
	call(one, "POST", "/read", body("id", read), 200)
	call(one, "POST", "/read", body("id", late), 200)
	page := feed(one, "?limit=1")
	if !page.CanClearRead || page.Unread != 1 || page.NextCursor != late || page.PendingRequests == nil {
		t.Fatalf("unexpected first page: %+v", page)
	}
	call(one, "POST", "/dismiss", body("through_read_id", unread), 200)
	call(one, "POST", "/dismiss", body("id", private), 200)
	page = feed(one, "")
	if len(page.Notifications) != 2 || page.Notifications[0].ID != late || page.Notifications[1].ID != unread ||
		page.Unread != 1 || !page.CanClearRead || page.PendingRequests == nil {
		t.Fatalf("bad removal or cursor bounds: %+v", page)
	}
	for i := 0; i < 2; i++ {
		call(one, "POST", "/dismiss", body("id", unread), 200)
	}
	call(one, "POST", "/dismiss", `{"id":0}`, 400)
	call(one, "POST", "/dismiss", `{"id":1,"through_read_id":2}`, 400)
	call(one, "POST", "/dismiss", `{"id":1,"extra":"`+strings.Repeat("x", 256)+`"}`, 400)
	call("", "POST", "/dismiss", body("id", private), 401)
	h = New(opts)
	if page := feed(one, ""); len(page.Notifications) != 1 || page.Notifications[0].ID != late || page.Unread != 0 || page.PendingRequests == nil || *page.PendingRequests != 1 {
		t.Fatalf("dismissal not persistent across handler recreation: %+v", page)
	}
	if page := feed(two, ""); len(page.Notifications) != 3 || page.Unread != 3 {
		t.Fatalf("shared events changed for a second administrator: %+v", page)
	}
	if page := feed(listener, ""); len(page.Notifications) != 1 || page.Notifications[0].ID != private || page.Unread != 1 {
		t.Fatalf("foreign event changed: %+v", page)
	}
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM internal_notifications").Scan(&n); err != nil || n != 4 {
		t.Fatalf("event history changed: %d %v", n, err)
	}
}
