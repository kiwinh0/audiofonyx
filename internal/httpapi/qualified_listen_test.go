package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestQualifiedListenThresholdAndReplay(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	opts.InstanceID = "23ae7a02-6931-4de6-a027-cbe30c29f227"
	create := func(name string) (auth.User, string) {
		t.Helper()
		user, err := opts.Auth.CreateUser(ctx, name, "synthetic-strong-password", auth.RoleListener)
		if err != nil {
			t.Fatal(err)
		}
		token, _, err := opts.Auth.CreateMediaToken(ctx, user.ID, "fixture", 1)
		if err != nil {
			t.Fatal(err)
		}
		return user, token
	}
	first, token := create("first-listener")
	second, otherToken := create("second-listener")
	_, err := db.ExecContext(ctx, `
		INSERT INTO artists (id,name,name_key,created_at) VALUES ('ar','Artist','artist','');
		INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('al','Album','album','ar','');
		INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,duration_ms,added_at,updated_at)
		VALUES ('short','track.mp3',1,0,'Track','ar','al',5001,'',''),
		       ('long','track2.mp3',1,0,'Track','ar','al',200000,'',''),
		       ('unknown','track3.mp3',1,0,'Track','ar','al',0,'','');`)
	if err != nil {
		t.Fatal(err)
	}

	handler := New(opts)
	call := func(method, path, tok string, body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	want := func(rec *httptest.ResponseRecorder, status int, code string) {
		t.Helper()
		if rec.Code != status || code != "" && !bytes.Contains(rec.Body.Bytes(), []byte(strconv.Quote(code))) {
			t.Fatalf("want %d %q, got %d %s", status, code, rec.Code, rec.Body.String())
		}
	}
	stamp := time.Now().Add(-48 * time.Hour)
	id := "bd8cee2a-9fa5-41e9-8aa8-6935e4d7b3a5"
	event := func(owner, trackID, eventID string, playedMS int64, stamp time.Time) []byte {
		data, err := json.Marshal(map[string]any{
			"account_id": owner, "track_id": trackID, "event_id": eventID, "played_ms": playedMS, "occurred_at": stamp,
		})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	path := "/api/v1/library/history"
	post := func(tok string, body []byte) *httptest.ResponseRecorder {
		return call(http.MethodPost, path, tok, body)
	}
	ok := event(first.ID, "short", id, 2501, stamp)
	want(post(token, event(first.ID, "short", id, 2500, stamp)), 422, "listen_threshold_not_met")
	want(post(token, event(first.ID, "unknown", id, 29999, stamp)), 422, "listen_threshold_not_met")
	want(post(token, event(first.ID, "long", id, 29999, stamp)), 422, "listen_threshold_not_met")
	want(post(token, event(first.ID, "short", "not-a-uuid", 2501, stamp)), 400, "invalid_listen_event")
	want(post(token, event(first.ID, "short", id, 2501, time.Now().Add(-91*24*time.Hour))), 400, "invalid_listen_event")
	want(post(token, event(first.ID, "short", id, 2501, time.Now().Add(6*time.Minute))), 400, "invalid_listen_event")
	want(post(otherToken, ok), 403, "listen_account_mismatch")
	withInstance := func(body []byte, instance string) []byte {
		return append(bytes.Clone(body[:len(body)-1]), []byte(`,"instance_id":`+strconv.Quote(instance)+`}`)...)
	}
	want(post(token, withInstance(ok, "8c36dc60-0b70-43db-a12d-650aa3bd7228")), 403, "listen_instance_mismatch")
	want(post(token, event(first.ID, "missing", id, 30000, stamp)), 404, "not_found")

	results := make(chan int, 8)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { results <- post(token, ok).Code })
	}
	wg.Wait()
	close(results)
	newCount := 0
	for status := range results {
		switch status {
		case 201:
			newCount++
		case 200:
		default:
			t.Fatalf("unexpected concurrent replay status %d", status)
		}
	}
	if newCount != 1 {
		t.Fatalf("concurrent delivery appended %d events", newCount)
	}
	want(post(token, event(first.ID, "short", id, 2502, stamp)), 409, "listen_event_conflict")
	want(post(otherToken, event(second.ID, "short", id, 2501, stamp)), 201, "recorded")
	want(call(http.MethodPost, "/api/v1/library/tracks/short/played", token, nil), 201, "recorded")
	want(post(token, event(first.ID, "short", "bd8cee2a-9fa5-41e9-8aa8-6935e4d7b3a6", 2501, stamp)), 201, "recorded")

	type historyResponse struct {
		History   []library.HistoryEntry `json:"history"`
		Qualified bool                   `json:"qualified_events"`
	}
	capability := call(http.MethodGet, path, token, nil)
	want(capability, 200, "qualified_events")
	got := decodeBody[historyResponse](t, capability)
	if !got.Qualified || len(got.History) != 3 || !got.History[2].PlayedAt.Equal(stamp) {
		t.Fatalf("history: %+v", got)
	}
	want(call(http.MethodDelete, path, token, nil), 200, "cleared")
	want(post(token, withInstance(ok, opts.InstanceID)), 200, "recorded")
	want(post(token, event(first.ID, "short", id, 2502, stamp)), 409, "listen_event_conflict")
	var digestLen int
	if err := db.QueryRowContext(ctx, `SELECT length(payload_digest) FROM qualified_listen_events WHERE user_id=? AND event_id=?`,
		first.ID, id).Scan(&digestLen); err != nil || digestLen != 32 {
		t.Fatalf("replay receipt missing after clear: length=%d err=%v", digestLen, err)
	}
	cleared := decodeBody[historyResponse](t, call(http.MethodGet, path, token, nil))
	other := decodeBody[historyResponse](t, call(http.MethodGet, path, otherToken, nil))
	if len(cleared.History) != 0 || len(other.History) != 1 {
		t.Fatalf("replayed clear or crossed accounts: cleared=%+v other=%+v", cleared, other)
	}
}
