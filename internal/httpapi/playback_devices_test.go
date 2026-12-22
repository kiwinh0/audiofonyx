package httpapi

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/playback"
)

func TestExplicitPlaybackDeviceCopyGuardsBothSnapshots(t *testing.T) {
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.InstanceID = "fixture-instance"
	one, err := opts.Auth.CreateUser(t.Context(), "copy-owner", "synthetic-strong-password", auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	session, err := opts.Auth.CreateSession(t.Context(), one.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	other := personalFixtureSession(t, opts.Auth, "copy-foreign", auth.RoleListener)
	_, err = db.ExecContext(t.Context(), `
		INSERT INTO artists (id,name,name_key,created_at) VALUES ('ar','Artist','artist','');
		INSERT INTO albums (id,title,title_key,artist_id,created_at) VALUES ('al','Album','album','ar','');
		INSERT INTO tracks (id,file_path,file_size,file_mtime,title,artist_id,album_id,added_at,updated_at)
		VALUES ('first','first.mp3',1,0,'First','ar','al','',''),
		       ('other','other.mp3',1,0,'Other','ar','al','',''),
		       ('old','old.mp3',1,0,'Old','ar','al','',''),
		       ('foreign','foreign.mp3',1,0,'Foreign','ar','al','','');`)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	const queue = "/api/v1/playback/queue"
	const now = "/api/v1/playback/now-playing"
	const devices = "/api/v1/playback/devices"
	const copyURL = devices + "/copy"
	call := func(cookie, method, path, body string, status int) playback.State {
		t.Helper()
		w := personalFixtureCall(t, handler, cookie, method, path, body, status)
		if status != http.StatusOK {
			return playback.State{}
		}
		return decodePersonalFixture[playback.State](t, w)
	}
	request := func(source, destination string, sourceRevision, destinationRevision int) string {
		return fmt.Sprintf(`{"account_id":%q,"source_device_id":%q,"source_revision":%d,"destination_device_id":%q,"destination_revision":%d}`,
			one.ID, source, sourceRevision, destination, destinationRevision)
	}
	call("", "GET", devices, "", 401)
	call(session, "POST", queue, `{"device_id":"phone","track_ids":["first","other","first"],"current_id":"first","current_index":2,"position_ms":1200,"revision":0}`, 200)
	call(session, "POST", now, `{"device_id":"phone","track_id":"first","position_ms":1220,"revision":1}`, 200)
	call(session, "POST", queue, `{"device_id":"destination","track_ids":["old"],"current_id":"old","revision":0}`, 200)
	call(session, "POST", now, `{"device_id":"destination","track_id":"old","revision":1}`, 200)
	call(other, "POST", queue, `{"device_id":"phone","track_ids":["foreign"],"current_id":"foreign","revision":0}`, 200)
	type deviceResponse struct {
		Devices       []playback.DeviceSnapshot `json:"devices"`
		CopySupported bool                      `json:"copy_supported"`
	}
	mineW := personalFixtureCall(t, handler, session, "GET", devices, "", 200)
	mine := decodePersonalFixture[deviceResponse](t, mineW)
	foreign := decodePersonalFixture[deviceResponse](t, personalFixtureCall(t, handler, other, "GET", devices, "", 200))
	if mineW.Header().Get("Cache-Control") != "no-store" || !mine.CopySupported || len(mine.Devices) != 2 ||
		mine.Devices[0].DeviceID != "destination" || mine.Devices[1].TrackCount != 3 ||
		mine.Devices[1].CurrentTitle != "First" || mine.Devices[1].CurrentArtist != "Artist" ||
		len(foreign.Devices) != 1 || foreign.Devices[0].CurrentID != "foreign" {
		t.Fatalf("invalid device listing: owner=%+v foreign=%+v", mine, foreign)
	}
	call(other, "POST", copyURL, request("phone", "destination", 2, 2), 403)
	copyRequest := request("phone", "destination", 2, 2)
	call(session, "POST", copyURL, copyRequest[:len(copyRequest)-1]+`,"instance_id":"other"}`, 403)
	call(session, "POST", queue, `{"device_id":"legacy","track_ids":["first","first"],"current_id":"first","revision":0}`, 200)
	if got := call(session, "GET", queue+"?device_id=legacy", "", 200); got.CurrentIndex != nil {
		t.Fatalf("ambiguous legacy occurrence guessed: %+v", got)
	}
	call(session, "POST", copyURL, request("legacy", "destination", 1, 2), 409)
	call(session, "POST", queue, `{"device_id":"legacy","track_ids":["first","other"],"current_id":"first","current_index":1,"revision":1}`, 400)
	call(session, "POST", copyURL, request("phone", "phone", 2, 2), 400)
	call(session, "POST", copyURL, request("foreign-only", "destination", 1, 2), 409)
	call(session, "POST", copyURL, request("phone", "destination", 1, 2), 409)
	call(session, "POST", copyURL, request("phone", "destination", 2, 1), 409)
	if got := call(session, "GET", queue+"?device_id=destination", "", 200); got.CurrentID != "old" || got.Revision != 2 {
		t.Fatalf("failed copy changed destination: %+v", got)
	}
	got := call(session, "POST", copyURL, request("phone", "destination", 2, 2), 200)
	if got.DeviceID != "destination" || got.Revision != 3 || got.CurrentID != "first" || got.NowPlayingID != "" ||
		got.CurrentIndex == nil || *got.CurrentIndex != 2 || got.PositionMS != 1220 || !slices.Equal(got.TrackIDs, []string{"first", "other", "first"}) {
		t.Fatalf("bad copy destination: %+v", got)
	}
	if reloaded := call(session, "GET", queue+"?device_id=phone", "", 200); reloaded.Revision != 2 || reloaded.NowPlayingID != "first" {
		t.Fatalf("copy altered source: %+v", reloaded)
	}
	call(session, "POST", now, `{"device_id":"phone","track_id":"other","position_ms":1320,"revision":2}`, 200)
	if got := call(session, "POST", copyURL, request("phone", "new-device", 3, 0), 200); got.PositionMS != 0 || got.Revision != 1 {
		t.Fatalf("copied offset of a different track: %+v", got)
	}
	publish := fmt.Sprintf(`{"account_id":%q,"instance_id":"fixture-instance","device_id":"published","track_ids":["first","other","first"],"current_id":"first","current_index":2,"position_ms":1777,"revision":0}`, one.ID)
	call(other, "POST", queue, publish, 403)
	call(session, "POST", queue, strings.Replace(publish, "fixture-instance", "wrong-instance", 1), 403)
	call(session, "POST", queue, strings.Replace(publish, "other", "missing", 1), 409)
	if empty := call(session, "GET", queue+"?device_id=published", "", 200); empty.Revision != 0 {
		t.Fatalf("rejected publication wrote state: %+v", empty)
	}
	saved := call(session, "POST", queue, publish, 200)
	if saved.CurrentIndex == nil || *saved.CurrentIndex != 2 || saved.PositionMS != 1777 ||
		saved.Revision != 1 || saved.NowPlayingID != "" || !slices.Equal(saved.TrackIDs, []string{"first", "other", "first"}) {
		t.Fatalf("wrong published snapshot: %+v", saved)
	}
	call(session, "POST", queue, publish, 409)
	if _, err := db.ExecContext(t.Context(), `UPDATE tracks SET missing_at='now' WHERE id='other'`); err != nil {
		t.Fatal(err)
	}
	call(session, "POST", copyURL, request("phone", "destination", 3, 3), 409)
	if got := call(session, "GET", queue+"?device_id=destination", "", 200); got.Revision != 3 {
		t.Fatalf("unavailable non-current queue item overwrote the destination: %+v", got)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE tracks SET missing_at='now' WHERE id='first'`); err != nil {
		t.Fatal(err)
	}
	if got := decodePersonalFixture[deviceResponse](t, personalFixtureCall(t, handler, session, "GET", devices, "", 200)); len(got.Devices) != 0 {
		t.Fatalf("discovery advertised unavailable current tracks: %+v", got)
	}
	call(session, "POST", copyURL, request("phone", "destination", 3, 3), 409)
}
