package httpapi

import (
	"bytes"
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
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	opts.Library = library.NewStore(db.DB)
	opts.MP3 = mp3
	root := t.TempDir()
	music := filepath.Join(root, "music.flac")
	podcast := filepath.Join(root, "episode.m4a")
	for _, path := range []string{music, podcast} {
		cmd := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=f=440:d=2", path)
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
	token := decodePersonalFixture[struct{ Token string }](t, issued).Token
	server := httptest.NewServer(handler)
	defer server.Close()

	call := func(method, path, authHeader, byteRange string, want int) (*http.Response, []byte) {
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
		!capabilities.OriginalByteRanges || capabilities.MP3.ByteRanges {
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
	after, err := os.ReadFile(music)
	if err != nil || !bytes.Equal(after, original) {
		t.Fatal("transcoding changed the source file")
	}
}
