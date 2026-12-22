package httpapi

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
	"github.com/kiwinho/audiofonyx/internal/transcode"
)

func TestNativeAndSubsonicTranscoding(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("FFmpeg not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("FFprobe not installed")
	}
	mp3 := transcode.NewMP3(t.Context(), ffmpeg)
	if mp3 == nil {
		t.Skip("FFmpeg build lacks seekable fd input or libmp3lame")
	}
	mp3.EnableSeekable(t.TempDir())
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	opts.MP3 = mp3
	root := t.TempDir()
	music := filepath.Join(root, "music.flac")
	podcast := filepath.Join(root, "episode.m4a")
	for _, path := range []string{music, podcast} {
		cmd := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i",
			"aevalsrc=0.15*sin(2*PI*if(lt(t\\,1)\\,440\\,1400)*t):s=44100:d=2", path)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("encode fixture: %v: %s", err, output)
		}
	}
	scanner := library.NewScanner(db.DB, library.LocalInspector{Prober: library.FFProbe{Path: ffprobe}})
	musicID, err := scanner.IndexFile(t.Context(), music)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, err := scanner.IndexPodcastFile(t.Context(), podcast)
	if err != nil {
		t.Fatal(err)
	}
	keyring, err := secrets.LoadOrCreate(filepath.Join(root, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	opts.SubsonicCredentials = subsonic.NewCredentialStore(settings.New(db.DB), keyring)
	if err := opts.SubsonicCredentials.Set(t.Context(), "fixture-admin", "test-token"); err != nil {
		t.Fatal(err)
	}
	compat := subsonic.NewHandler(opts.Library, opts.SubsonicCredentials, "test", nil, nil)
	compat.SetMP3(mp3)
	opts.Subsonic = compat
	_ = personalFixtureSession(t, opts.Auth, "admin-owner", auth.RoleAdmin)
	cookie := personalFixtureSession(t, opts.Auth, "stream-member", auth.RoleListener)
	handler := New(opts)
	issued := personalFixtureCall(t, handler, cookie, http.MethodPost, "/api/v1/auth/tokens",
		`{"label":"fixture","password":"synthetic-strong-password"}`, 201)
	type credentials struct {
		Token string
		Info  auth.APIToken `json:"token_info"`
	}
	member := decodePersonalFixture[credentials](t, issued)
	token := member.Token
	otherCookie := personalFixtureSession(t, opts.Auth, "second-stream-member", auth.RoleListener)
	other := decodePersonalFixture[credentials](t, personalFixtureCall(t, handler, otherCookie, http.MethodPost, "/api/v1/auth/tokens",
		`{"label":"fixture","password":"synthetic-strong-password"}`, 201))

	server := httptest.NewServer(handler)
	defer server.Close()

	call := func(method, path, authHeader, byteRange string, want int, ifRange ...string) (*http.Response, []byte) {
		t.Helper()
		r, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if authHeader != "" {
			r.Header.Set("Authorization", "Bearer "+authHeader)
		}
		if byteRange != "" {
			r.Header.Set("Range", byteRange)
		}
		if len(ifRange) > 0 {
			r.Header.Set("If-Range", ifRange[0])
		}
		response, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != want {
			t.Fatalf("%s %s: %d != %d, read err=%v", method, r.URL.Path, response.StatusCode, want, err)
		}
		return response, body
	}
	checkMP3 := func(response *http.Response, body []byte, bitrate string) {
		t.Helper()
		if response.Header.Get("Content-Type") != "audio/mpeg" || response.Header.Get("Accept-Ranges") != "none" ||
			response.Header.Get("Content-Range") != "" || response.Header.Get("X-Audiofonyx-Bitrate") != bitrate[:len(bitrate)-3] {
			t.Fatalf("unexpected transcoding headers: %v", response.Header)
		}
		cmd := exec.CommandContext(t.Context(), ffprobe, "-v", "error", "-f", "mp3", "-show_entries",
			"stream=codec_name,bit_rate", "-of", "csv=p=0", "pipe:0")
		cmd.Stdin = bytes.NewReader(body)
		data, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(data)) != "mp3,"+bitrate {
			t.Fatalf("encoded stream = %q, err=%v", data, err)
		}
		decoder := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-v", "error", "-xerror", "-f", "mp3", "-i", "pipe:0", "-f", "null", "-")
		decoder.Stdin = bytes.NewReader(body)
		if msg, err := decoder.CombinedOutput(); err != nil {
			t.Fatalf("cannot decode stream: %v (%s)", err, msg)
		}
	}

	checkOffset := func(response *http.Response, body []byte, want string) {
		t.Helper()
		if response.Header.Get("X-Audiofonyx-Start-Ms") != want || response.ContentLength != -1 {
			t.Fatalf("wrong offset representation: %v / %d", response.Header, response.ContentLength)
		}
		decoder := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-v", "error", "-f", "mp3", "-i", "pipe:0",
			"-f", "s16le", "-ac", "1", "-ar", "44100", "pipe:1")
		decoder.Stdin = bytes.NewReader(body)
		data, err := decoder.Output()
		if err != nil {
			t.Fatalf("could not decode offset stream: %v", err)
		}
		freq := func() int {
			var crosses int
			for i := 4410; i < 8820; i += 2 {
				a, b := int16(binary.LittleEndian.Uint16(data[i:i+2])), int16(binary.LittleEndian.Uint16(data[i+2:i+4]))
				if a < 0 && b >= 0 {
					crosses++
				}
			}
			return crosses * 20
		}
		if len(data) < 60_000 || len(data) > 101_000 || freq() < 1360 || freq() > 1440 {
			t.Fatalf("did not start at the expected marker: PCM bytes=%d", len(data))
		}
	}

	const capPath = "/api/v1/library/stream-capabilities"
	noEncoder := opts
	noEncoder.MP3 = nil
	absent := personalFixtureCall(t, New(noEncoder), cookie, http.MethodGet, capPath, "", 200)
	if caps := decodePersonalFixture[transcode.Capabilities](t, absent); caps.MP3 != nil || !caps.OriginalByteRanges {
		t.Fatalf("unexpected capabilities without FFmpeg: %+v", caps)
	}
	call(http.MethodGet, capPath, "", "", 401)
	_, caps := call(http.MethodGet, capPath, token, "", 200)
	var capabilities transcode.Capabilities
	if err := json.Unmarshal(caps, &capabilities); err != nil || capabilities.MP3 == nil ||
		!capabilities.OriginalByteRanges || capabilities.MP3.ByteRanges || capabilities.MP3.Seekable == nil || !capabilities.MP3.TimeOffset {
		t.Fatalf("capabilities = %s (%v)", caps, err)
	}

	native := "/api/v1/library/tracks/" + musicID + "/stream"
	original, err := os.ReadFile(music)
	if err != nil {
		t.Fatal(err)
	}
	_, originalChunk := call(http.MethodGet, native, token, "bytes=0-31", 206)
	if !bytes.Equal(originalChunk, original[:32]) {
		t.Fatal("native original no longer serves byte ranges")
	}
	call(http.MethodGet, native+"?format=aac", token, "", 400)
	response, encoded := call(http.MethodGet, native+"?format=mp3&max_bitrate=100", token, "bytes=64-", 200)
	checkMP3(response, encoded, "96000")
	offset := native + "?format=mp3&max_bitrate=96&start_ms=1200"
	response, encoded = call(http.MethodGet, offset, token, "bytes=17-42", 200)
	checkMP3(response, encoded, "96000")
	checkOffset(response, encoded, "1200")
	response, empty := call(http.MethodHead, offset, token, "", 200)
	if len(empty) != 0 || response.Header.Get("X-Audiofonyx-Start-Ms") != "1200" {
		t.Fatalf("wrong offset HEAD: %v", response.Header)
	}
	for _, query := range []string{"?start_ms=1200", "?format=mp3&start_ms=-1", "?format=mp3&start_ms=10&start_ms=20", "?format=mp3&start_ms=", "?format=mp3&start_ms=999999999999999999999"} {
		call(http.MethodGet, native+query, token, "", 400)
	}
	call(http.MethodGet, native+"?format=mp3&start_ms=2000", token, "", 422)
	seek := native + "?format=mp3&max_bitrate=96&seekable=1"
	call(http.MethodGet, seek, "", "", 401)
	call(http.MethodGet, seek+"&start_ms=0", token, "", 400)
	full, complete := call(http.MethodGet, seek, token, "", 200)
	tag := full.Header.Get("ETag")
	if tag == "" || full.Header.Get("Accept-Ranges") != "bytes" || len(complete) < 2048 {
		t.Fatalf("seekable response %v with %d bytes", full.Header, len(complete))
	}
	part, chunk := call(http.MethodGet, seek, token, "bytes=123-2047", 206)
	if !bytes.Equal(chunk, complete[123:2048]) || tag != part.Header.Get("ETag") ||
		!strings.HasPrefix(part.Header.Get("Content-Range"), "bytes 123-2047/") {
		t.Fatalf("range did not match representation: %v", part.Header)
	}
	_, otherChunk := call(http.MethodGet, seek, other.Token, "bytes=123-2047", 206, tag)
	if !bytes.Equal(otherChunk, chunk) {
		t.Fatal("authorized shared-library request returned different bytes")
	}
	personalFixtureCall(t, handler, otherCookie, http.MethodDelete, "/api/v1/auth/tokens/"+other.Info.ID, "", 200)
	call(http.MethodGet, seek, other.Token, "bytes=123-2047", 401, tag)
	call(http.MethodGet, seek, token, "bytes=999999999-", 416)
	_, head := call(http.MethodHead, seek, token, "", 200)
	if len(head) != 0 {
		t.Fatal("HEAD returned audio")
	}
	replacement := exec.CommandContext(t.Context(), ffmpeg, "-y", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=f=990:d=2", music)
	if message, err := replacement.CombinedOutput(); err != nil {
		t.Fatalf("replace fixture: %v: %s", err, message)
	}
	changed, converted := call(http.MethodGet, seek, token, "bytes=123-2047", 200, tag)
	if tag == changed.Header.Get("ETag") || bytes.Equal(complete, converted) {
		t.Fatal("source changes did not invalidate converted bytes")
	}
	if err := os.WriteFile(music, original, 0600); err != nil {
		t.Fatal(err)
	}
	podcastStream := "/api/v1/library/tracks/" + podcastID + "/stream?format=mp3"
	response, encoded = call(http.MethodGet, podcastStream, token, "", 200)
	checkMP3(response, encoded, "128000")
	response, body := call(http.MethodHead, podcastStream, token, "", 200)
	if len(body) != 0 || response.Header.Get("Content-Type") != "audio/mpeg" {
		t.Fatalf("MP3 HEAD returned unexpected metadata: %v", response.Header)
	}

	sub := url.Values{"u": {"fixture-admin"}, "p": {"test-token"}, "c": {"Amperfy"}, "v": {"1.16.1"}, "id": {musicID}}
	sub.Set("maxBitRate", "64")
	response, encoded = call(http.MethodGet, "/rest/stream.view?"+sub.Encode(), "", "", 200)
	checkMP3(response, encoded, "64000")
	sub.Set("format", "mp3")
	response, encoded = call(http.MethodGet, "/rest/stream.view?"+sub.Encode(), "", "", 200)
	checkMP3(response, encoded, "64000")
	response, originalChunk = call(http.MethodGet, "/rest/download.view?"+sub.Encode(), "", "bytes=0-31", 206)
	if !bytes.Equal(originalChunk, original[:32]) || !strings.HasPrefix(response.Header.Get("Content-Disposition"), "attachment") {
		t.Fatal("compatibility download was transcoded")
	}
	sub.Set("format", "raw")
	_, originalChunk = call(http.MethodGet, "/rest/stream.view?"+sub.Encode(), "", "bytes=0-31", 206)
	if !bytes.Equal(originalChunk, original[:32]) {
		t.Fatal("format=raw no longer streams the original")
	}
	_, extensions := call(http.MethodGet, "/rest/getOpenSubsonicExtensions.view?f=json", "", "", 200)
	if !bytes.Contains(extensions, []byte(`"name":"transcodeOffset","versions":[1]`)) {
		t.Fatalf("offset not advertised: %s", extensions)
	}
	_, extensions = call(http.MethodGet, "/rest/getOpenSubsonicExtensions.view", "", "", 200)
	if !bytes.Contains(extensions, []byte(`name="transcodeOffset"`)) {
		t.Fatalf("offset not advertised in XML: %s", extensions)
	}
	sub.Set("format", "mp3")
	sub.Set("timeOffset", "1")
	response, encoded = call(http.MethodGet, "/rest/stream.view?"+sub.Encode(), "", "", 200)
	checkMP3(response, encoded, "64000")
	checkOffset(response, encoded, "1000")
	sub.Del("maxBitRate")
	sub.Del("format")
	response, encoded = call(http.MethodGet, "/rest/stream.view?"+sub.Encode(), "", "", 200)
	checkMP3(response, encoded, "128000")
	checkOffset(response, encoded, "1000")
	sub.Set("format", "raw")
	_, rejected := call(http.MethodGet, "/rest/stream.view?"+sub.Encode(), "", "", 200)
	if !bytes.Contains(rejected, []byte("Invalid timeOffset")) {
		t.Fatal("explicit raw offset silently ignored")
	}
	_, originalChunk = call(http.MethodGet, "/rest/download.view?"+sub.Encode(), "", "bytes=0-31", 206)
	if !bytes.Equal(originalChunk, original[:32]) {
		t.Fatal("compatibility download did not ignore streaming offset")
	}
	after, err := os.ReadFile(music)
	if err != nil || !bytes.Equal(after, original) {
		t.Fatal("transcoding changed the source file")
	}
}
