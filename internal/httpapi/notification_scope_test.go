package httpapi

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

func TestMediaTokenNotificationsStayAccountScoped(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	admin := personalFixtureSession(t, opts.Auth, "notification-admin", auth.RoleAdmin)
	first := personalFixtureSession(t, opts.Auth, "notification-first", auth.RoleListener)
	second := personalFixtureSession(t, opts.Auth, "notification-second", auth.RoleListener)
	h := New(opts)
	issue := func(session string) string {
		t.Helper()
		w := personalFixtureCall(t, h, session, "POST", "/api/v1/auth/tokens",
			`{"label":"Notification fixture","password":"synthetic-strong-password"}`, 201)
		return decodePersonalFixture[struct{ Token string }](t, w).Token
	}
	call := func(token, method, route, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, route, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: %d != %d, body %s", method, route, res.Code, status, res.Body)
		}
		return res
	}
	tokens := []string{issue(first), issue(second), issue(admin)}
	var fixtureIDs [2]int64
	for i, username := range []string{"notification-first", "notification-second"} {
		var id string
		if err := db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE username=?`, username).Scan(&id); err != nil {
			t.Fatal(err)
		}
		result, err := db.ExecContext(t.Context(), `
			INSERT INTO internal_notifications(recipient_id,kind,title,reference_id,created_at)
			VALUES (?, 'request_rejected', 'Fixture', ?, '2026-01-01T00:00:00Z')`, id, username)
		if err != nil {
			t.Fatal(err)
		}
		fixtureIDs[i], err = result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
	}
	result, err := db.ExecContext(t.Context(), `
		INSERT INTO internal_notifications(kind,title,reference_id,created_at)
		VALUES ('request_pending', 'Admin fixture', 'fixture-admin', '2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	adminNotice, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	const route = "/api/v1/auth/notifications"
	feed := func(token string) notificationsPage {
		return decodePersonalFixture[notificationsPage](t, call(token, "GET", route, "", 200))
	}
	for i, token := range tokens[:2] {
		page := feed(token)
		if page.Unread != 1 || len(page.Notifications) != 1 || page.Notifications[0].ID != fixtureIDs[i] || page.PendingRequests != nil {
			t.Fatalf("unexpected personal feed: %+v", page)
		}
	}
	// Marking someone else's notification read is an idempotent no-op.
	call(tokens[0], "POST", route+"/read", fmt.Sprintf(`{"id":%d}`, fixtureIDs[1]), 200)
	if page := feed(tokens[1]); page.Unread != 1 || page.Notifications[0].Read {
		t.Fatal("foreign receipt changed state")
	}
	call(tokens[0], "POST", route+"/read", fmt.Sprintf(`{"id":%d}`, fixtureIDs[0]), 200)
	if page := feed(tokens[0]); page.Unread != 0 || !page.Notifications[0].Read {
		t.Fatal("owner receipt was not stored")
	}
	call(tokens[0], "HEAD", route, "", 200)
	call(tokens[0], "POST", route, "{}", 403)
	call(tokens[0], "GET", route+"/read", "", 403)
	if page := feed(tokens[2]); page.Unread != 0 || len(page.Notifications) != 0 || page.PendingRequests != nil {
		t.Fatalf("admin media token saw administrative feed: %+v", page)
	}
	call(tokens[2], "POST", route+"/read", fmt.Sprintf(`{"id":%d}`, adminNotice), 200)
	browserFeed := decodePersonalFixture[notificationsPage](t, personalFixtureCall(t, h, admin, "GET", route, "", 200))
	if len(browserFeed.Notifications) != 1 || browserFeed.Notifications[0].Read || browserFeed.PendingRequests == nil {
		t.Fatalf("admin browser feed changed: %+v", browserFeed)
	}
	call(tokens[2], "POST", route+"/dismiss", fmt.Sprintf(`{"id":%d}`, adminNotice), 200)
	if page := decodePersonalFixture[notificationsPage](t, personalFixtureCall(t, h, admin, "GET", route, "", 200)); len(page.Notifications) != 1 {
		t.Fatal("administrator's media token hid an administrator-audience event")
	}
	call(tokens[0], "POST", route+"/dismiss", fmt.Sprintf(`{"id":%d}`, fixtureIDs[1]), 200)
	call(tokens[0], "POST", route+"/dismiss", fmt.Sprintf(`{"id":%d}`, fixtureIDs[0]), 200)
	if len(feed(tokens[0]).Notifications) != 0 || len(feed(tokens[1]).Notifications) != 1 {
		t.Fatal("media token dismissal violated account ownership")
	}
	call(tokens[2], "GET", "/api/v1/users", "", 403)
	call(tokens[2], "PUT", "/api/v1/acquisition/requests/fixture", `{"decision":"approve"}`, 403)
}
