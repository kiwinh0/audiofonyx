package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestHistoryPagesOrderTiesAndNeverCrossAccounts(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	create := func(name string) (auth.User, string) {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, name, "synthetic-strong-password", auth.RoleAdmin)
		if err != nil {
			t.Fatal(err)
		}
		session, err := opts.Auth.CreateSession(ctx, user.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return user, session
	}
	one, cookie := create("page-one")
	two, otherCookie := create("page-two")
	_, err := db.ExecContext(ctx, `
		INSERT INTO artists (id,name,name_key,created_at) VALUES ('ar','Artist','artist','');
		INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('al','Album','album','ar','');
		INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at)
		VALUES ('tr','track.mp3',1,0,'Track','ar','al','','');`)
	if err != nil {
		t.Fatal(err)
	}
	write := func(user auth.User, stamp time.Time) {
		t.Helper()
		if err := opts.Library.RecordListen(ctx, library.NativeFavoriteOwner(user.ID), "tr", stamp); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 507; i++ {
		write(one, start)
	}
	write(two, start.Add(2*time.Hour))
	write(one, start.Add(100*time.Millisecond))
	// The longer fractional value precedes the shorter one in descending
	// chronological order even though ordinary UTC strings compare otherwise.
	write(one, start.Add(100*time.Millisecond+50*time.Microsecond))

	handler := New(opts)
	type payload struct {
		History   []library.HistoryEntry `json:"history"`
		Paginated bool                   `json:"paginated"`
	}
	get := func(session, query string) payload {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/library/history"+query, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", query, rec.Code, rec.Body.String())
		}
		return decodeBody[payload](t, rec)
	}
	legacy := get(cookie, "")
	if legacy.Paginated || len(legacy.History) != 50 {
		t.Fatalf("legacy response altered: %t / %d", legacy.Paginated, len(legacy.History))
	}
	first := get(cookie, "?limit=1000&offset=0")
	if !first.Paginated || len(first.History) != 500 || first.History[0].ID != 510 || first.History[1].ID != 509 ||
		first.History[2].ID != 507 {
		t.Fatalf("unexpected first page: %t / %d", first.Paginated, len(first.History))
	}
	for i, entry := range first.History[2:] {
		if entry.ID != int64(507-i) {
			t.Fatalf("ties out of order at %d: %d", i, entry.ID)
		}
	}
	tail := get(cookie, "?offset=500&limit=100")
	if !tail.Paginated || len(tail.History) != 9 || tail.History[0].ID != 9 || tail.History[8].ID != 1 {
		t.Fatalf("bad tail: %+v", tail)
	}
	if empty := get(cookie, "?offset=509"); !empty.Paginated || len(empty.History) != 0 {
		t.Fatalf("bad empty page: %+v", empty)
	}
	if other := get(otherCookie, "?limit=100"); len(other.History) != 1 || other.History[0].ID != 508 {
		t.Fatalf("cross-account history: %+v", other)
	}
}
