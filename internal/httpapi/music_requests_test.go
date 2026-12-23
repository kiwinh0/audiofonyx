package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/acquisition"
	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestMusicRequestsAdminReviewAtomicityAndOwnership(t *testing.T) {
	opts, db := testOptions(t)
	ctx := t.Context()
	wire := func(db *database.DB) http.Handler {
		opts.DB = db.DB
		opts.Auth = auth.NewStore(db.DB)
		opts.Acquisitions = acquisition.NewManager(acquisition.ManagerConfig{Store: acquisition.NewStore(db.DB)})
		return New(opts) // The worker is deliberately not started.
	}
	handler := wire(db)
	create := func(name, role string) (auth.User, string) {
		t.Helper()
		account, err := opts.Auth.CreateUser(ctx, name, "fixture-password-123", role)
		if err != nil {
			t.Fatal(err)
		}
		session, err := opts.Auth.CreateSession(ctx, account.ID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return account, session
	}
	invoke := func(method, path, session, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		return out
	}
	require := func(method, path, session, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		out := invoke(method, path, session, body)
		if out.Code != status {
			t.Fatalf("%s %s: %d != %d, %s", method, path, out.Code, status, out.Body)
		}
		return out
	}
	const route = "/api/v1/acquisition/requests"
	const synthetic = `{"title":"Test song","artist":"Fixture","album":"Fixture Record","musicbrainz_release_id":"aaaaaaaa-0000-4000-8000-000000000001","cover_url":"https://coverartarchive.org/release/x/front-250","year":"1999"}`
	const approve = `{"decision":"approve"}`
	require("POST", route, "", synthetic, 401)
	first, firstSession := create("first-fixture", auth.RoleListener)
	_, secondSession := create("second-fixture", auth.RoleListener)
	_, adminSession := create("review-fixture", auth.RoleAdmin)
	require("POST", route, firstSession, `{"title":"Test","requester_id":"other"}`, 400)
	require("POST", route, firstSession, `{}`, 400)
	request := func(body string, session string) acquisition.MusicRequest {
		t.Helper()
		out := require("POST", route, session, body, 201)
		var item acquisition.MusicRequest
		if err := json.Unmarshal(out.Body.Bytes(), &item); err != nil || item.Status != "pending" || item.WantedID != nil {
			t.Fatalf("bad pending item %+v: %v", item, err)
		}
		return item
	}
	pending := request(synthetic, firstSession)
	rejected := request(`{"title":"Other test"}`, secondSession)
	if pending.RequesterID != first.ID || pending.RequesterUsername != first.Username {
		t.Fatal("request ownership did not come from authenticated session")
	}
	count := func(want int) {
		t.Helper()
		var got int
		if err := opts.DB.QueryRowContext(ctx, "SELECT count(*) FROM wanted_tracks").Scan(&got); err != nil || got != want {
			t.Fatalf("queue count: %d vs %d: %v", got, want, err)
		}
	}
	count(0)
	for session, values := range map[string][]bool{
		firstSession: {true, false}, secondSession: {false, true}, adminSession: {true, true},
	} {
		body := require("GET", route, session, "", 200).Body.String()
		if strings.Contains(body, pending.ID) != values[0] || strings.Contains(body, rejected.ID) != values[1] {
			t.Fatalf("wrong visibility: %s", body)
		}
	}
	if body := require("GET", route+"?mine=1", adminSession, "", 200).Body.String(); strings.Contains(body, pending.ID) {
		t.Fatalf("mine=1 returned someone else's request: %s", body)
	}
	if body := require("GET", route+"?mine=1", firstSession, "", 200).Body.String(); !strings.Contains(body, pending.ID) || strings.Contains(body, rejected.ID) {
		t.Fatalf("mine=1 for a listener: %s", body)
	}
	require("PUT", route+"/"+pending.ID, secondSession, approve, 403)
	require("PUT", route+"/unknown", adminSession, approve, 404)
	require("PUT", route+"/"+rejected.ID, adminSession, `{"decision":"reject"}`, 200)
	count(0)
	conflicts := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { conflicts <- invoke("PUT", route+"/"+pending.ID, adminSession, approve) }()
	}
	statuses := map[int]int{}
	for range 2 {
		out := <-conflicts
		statuses[out.Code]++
		if out.Code != 200 && out.Code != 409 {
			t.Fatalf("concurrent review: %d %s", out.Code, out.Body)
		}
	}
	if statuses[200] != 1 || statuses[409] != 1 {
		t.Fatalf("unexpected concurrent results: %v", statuses)
	}
	count(1)
	var jobID, release, event string
	if err := opts.DB.QueryRowContext(ctx, `SELECT w.id,w.musicbrainz_release_id,e.message FROM wanted_tracks w JOIN acquisition_events e ON e.wanted_id=w.id`).Scan(&jobID, &release, &event); err != nil || release != "aaaaaaaa-0000-4000-8000-000000000001" || event != "Solicitud aprobada" {
		t.Fatalf("approved queue state: %s %s %v", release, event, err)
	}
	if out := require("GET", "/api/v1/acquisition/wanted/"+jobID, adminSession, "", 200).Body.String(); !strings.Contains(out, "coverartarchive.org/release/x") || !strings.Contains(out, `"year":"1999"`) {
		t.Fatalf("the approved request lost its cover or its year: %s", out)
	}
	if out := require("GET", route, firstSession, "", 200).Body.String(); !strings.Contains(out, jobID) || !strings.Contains(out, `"status":"approved"`) {
		t.Fatalf("request status not updated: %s", out)
	}
	// The list shows the cover and where the download stands, but never why it failed.
	if _, err := opts.DB.ExecContext(ctx, `UPDATE wanted_tracks SET state='downloading', progress=0.5, error='internal detail' WHERE id=?`, jobID); err != nil {
		t.Fatal(err)
	}
	listed := require("GET", route, firstSession, "", 200).Body.String()
	for _, want := range []string{"coverartarchive.org/release/x", `"year":"1999"`, `"wanted_state":"downloading"`, `"progress":0.5`, `"duration_ms":0`} {
		if !strings.Contains(listed, want) {
			t.Fatalf("the request list lacks %s: %s", want, listed)
		}
	}
	if strings.Contains(listed, "internal detail") {
		t.Fatalf("the request list tells why a download failed: %s", listed)
	}
	path := db.Path
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	handler = wire(reopened)
	require("PUT", route+"/"+pending.ID, adminSession, approve, 409)
	require("PUT", route+"/"+rejected.ID, adminSession, approve, 409)
	count(1)
	for _, item := range []struct{ verb, path string }{
		{"POST", "/api/v1/acquisition/wanted"}, {"DELETE", "/api/v1/acquisition/wanted"}, {"DELETE", "/api/v1/acquisition/wanted/" + jobID},
		{"GET", "/api/v1/acquisition/wanted"}, {"GET", "/api/v1/acquisition/wanted/" + jobID}, {"GET", "/api/v1/acquisition/events"},
		{"PUT", "/api/v1/acquisition/queue"},
		{"POST", "/api/v1/acquisition/wanted/" + jobID + "/cancel"}, {"POST", "/api/v1/acquisition/wanted/" + jobID + "/retry"},
		{"DELETE", "/api/v1/library/tracks/fixture?delete_files=1"}, {"DELETE", "/api/v1/library/albums/fixture"}, {"DELETE", "/api/v1/library/artists/fixture"},
		{"PATCH", "/api/v1/library/tracks/fixture"}, {"POST", "/api/v1/library/tracks/fixture/rescan"}, {"POST", "/api/v1/library/scan"},
		{"DELETE", "/api/v1/library/tracks/fixture/lyrics"}, {"POST", "/api/v1/podcasts/episodes/fixture/download"}, {"DELETE", "/api/v1/podcasts/fixture"},
	} {
		require(item.verb, item.path, firstSession, synthetic, 403)
	}
	require("POST", "/api/v1/acquisition/wanted", adminSession, synthetic, 201)
	count(2)
	require("PUT", "/api/v1/acquisition/queue", adminSession, `{}`, 400)
	require("PUT", "/api/v1/acquisition/queue", adminSession, `{"paused":true}`, 200)
	if out := require("GET", "/api/v1/acquisition/wanted", adminSession, "", 200).Body.String(); !strings.Contains(out, `"paused":true`) {
		t.Fatalf("the list does not tell the queue is paused: %s", out)
	}
}
