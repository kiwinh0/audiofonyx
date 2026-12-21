package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/buildinfo"
	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/library"
	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/subsonic"
)

type stubInspector struct {
	metadata map[string]library.AudioMetadata
}

func (s stubInspector) Inspect(_ context.Context, path string) (library.AudioMetadata, error) {
	meta, ok := s.metadata[path]
	if !ok {
		return library.AudioMetadata{}, errors.New("no metadata for test file")
	}
	return meta, nil
}

func newLibraryTestServer(t *testing.T) (http.Handler, string, map[string]library.AudioMetadata) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "library-api.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	root := t.TempDir()
	one := filepath.Join(root, "one.mp3")
	two := filepath.Join(root, "two.flac")
	if err := os.WriteFile(one, []byte("one-audio-bytes"), 0o600); err != nil {
		t.Fatalf("write one: %v", err)
	}
	if err := os.WriteFile(two, []byte("two-audio-bytes"), 0o600); err != nil {
		t.Fatalf("write two: %v", err)
	}
	metadata := map[string]library.AudioMetadata{
		one: {
			Title: "Alpha", Artist: "The Artist", AlbumArtist: "The Artist", Album: "First Album",
			Year: "2020", TrackNumber: 1, DurationMs: 123000, Codec: "mp3",
		},
		two: {
			Title: "Beta", Artist: "The Artist", AlbumArtist: "The Artist", Album: "First Album",
			TrackNumber: 2, DurationMs: 126000, Codec: "flac",
		},
	}

	settingsStore := settings.New(db.DB)
	directories := library.NewDirectoryStore(settingsStore)
	if _, err := directories.Set(ctx, []library.Directory{{Path: root, Kind: library.DirectoryMusic}}); err != nil {
		t.Fatalf("set directories: %v", err)
	}
	scans := library.NewScanManager(
		ctx,
		library.NewScanner(db.DB, stubInspector{metadata: metadata}),
		directories,
	)
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	credentials := subsonic.NewCredentialStore(settingsStore, keyring)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := New(Options{
		Logger:              logger,
		DB:                  db.DB,
		Web:                 http.NotFoundHandler(),
		Info:                buildinfo.Info{Name: buildinfo.Name, Version: "test"},
		Library:             library.NewStore(db.DB),
		Directories:         directories,
		Scans:               scans,
		Subsonic:            subsonic.NewHandler(library.NewStore(db.DB), credentials, "test", scans, nil),
		SubsonicCredentials: credentials,
	})
	return handler, root, metadata
}

func doJSON(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, request)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(rec.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return value
}

func runScan(t *testing.T, handler http.Handler) library.ScanStatus {
	t.Helper()
	rec := doJSON(t, handler, http.MethodPost, "/api/v1/library/scan", nil)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST scan status = %d, want 202; body=%s", rec.Code, rec.Body.String())
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		statusRec := doJSON(t, handler, http.MethodGet, "/api/v1/library/scan", nil)
		var status library.ScanStatus
		if err := json.Unmarshal(statusRec.Body.Bytes(), &status); err != nil {
			t.Fatalf("decode scan status: %v", err)
		}
		if status.State != library.ScanStateRunning {
			return status
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("scan did not finish in time")
	return library.ScanStatus{}
}

func TestLibraryEndpoints(t *testing.T) {
	t.Parallel()
	handler, root, _ := newLibraryTestServer(t)

	// Settings round trip.
	rec := doJSON(t, handler, http.MethodGet, "/api/v1/settings/library", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET settings status = %d", rec.Code)
	}
	gotSettings := decodeBody[librarySettings](t, rec)
	if len(gotSettings.Directories) != 1 || gotSettings.Directories[0].Path != root || gotSettings.Directories[0].Kind != library.DirectoryMusic {
		t.Fatalf("directories = %v, want [%s] as music", gotSettings.Directories, root)
	}
	rec = doJSON(t, handler, http.MethodPut, "/api/v1/settings/library", librarySettings{Directories: []library.Directory{{Path: root, Kind: library.DirectoryMusic}}})
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT settings status = %d; body=%s", rec.Code, rec.Body.String())
	}

	// A scan populates the catalogue.
	status := runScan(t, handler)
	if status.State != library.ScanStateDone || status.Added != 2 || status.Failed != 0 {
		t.Fatalf("scan status = %+v", status)
	}

	rec = doJSON(t, handler, http.MethodGet, "/api/v1/library/stats", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET stats status = %d", rec.Code)
	}
	stats := decodeBody[library.Stats](t, rec)
	if stats.Tracks != 2 || stats.Albums != 1 || stats.Artists != 1 {
		t.Fatalf("stats = %+v", stats)
	}

	rec = doJSON(t, handler, http.MethodGet, "/api/v1/library/albums", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET albums status = %d", rec.Code)
	}
	albumList := decodeBody[struct {
		Albums []library.Album `json:"albums"`
	}](t, rec)
	if len(albumList.Albums) != 1 || albumList.Albums[0].Title != "First Album" {
		t.Fatalf("albums = %+v", albumList.Albums)
	}
	album := albumList.Albums[0]

	rec = doJSON(t, handler, http.MethodGet, "/api/v1/library/albums/"+album.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET album status = %d; body=%s", rec.Code, rec.Body.String())
	}
	detail := decodeBody[library.AlbumDetail](t, rec)
	if len(detail.Tracks) != 2 || detail.Tracks[0].Title != "Alpha" || detail.Tracks[1].Title != "Beta" {
		t.Fatalf("album detail tracks = %+v", detail.Tracks)
	}

	rec = doJSON(t, handler, http.MethodGet, "/api/v1/library/search?q=alpha", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET search status = %d", rec.Code)
	}
	results := decodeBody[library.SearchResults](t, rec)
	if len(results.Tracks) != 1 || results.Tracks[0].Title != "Alpha" {
		t.Fatalf("search tracks = %+v", results.Tracks)
	}

	// Streaming honours Range and sets the right content type.
	streamRequest := httptest.NewRequest(http.MethodGet, "/api/v1/library/tracks/"+detail.Tracks[0].ID+"/stream", nil)
	streamRequest.Header.Set("Range", "bytes=0-3")
	streamRec := httptest.NewRecorder()
	handler.ServeHTTP(streamRec, streamRequest)
	if streamRec.Code != http.StatusPartialContent {
		t.Fatalf("stream status = %d, want 206; body=%s", streamRec.Code, streamRec.Body.String())
	}
	if got := streamRec.Header().Get("Content-Range"); !strings.HasPrefix(got, "bytes 0-3/") {
		t.Fatalf("Content-Range = %q", got)
	}
	if got := streamRec.Header().Get("Content-Type"); got != "audio/mpeg" {
		t.Fatalf("stream Content-Type = %q", got)
	}
	if got := streamRec.Body.String(); got != "one-" {
		t.Fatalf("range body = %q, want %q", got, "one-")
	}

	// Tracks in this fixture have no embedded artwork.
	rec = doJSON(t, handler, http.MethodGet, "/api/v1/library/albums/"+album.ID+"/cover", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cover status = %d, want 404", rec.Code)
	}
	rec = doJSON(t, handler, http.MethodGet, "/api/v1/library/albums/al_missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing album status = %d, want 404", rec.Code)
	}
}

func TestLibrarySettingsValidation(t *testing.T) {
	t.Parallel()
	handler, _, _ := newLibraryTestServer(t)

	rec := doJSON(t, handler, http.MethodPut, "/api/v1/settings/library", librarySettings{
		Directories: []library.Directory{{Path: filepath.Join(t.TempDir(), "missing"), Kind: library.DirectoryMusic}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing directory status = %d, want 400", rec.Code)
	}
	if body := decodeBody[errorEnvelope](t, rec); body.Error.Code != "invalid_directories" {
		t.Fatalf("error code = %q", body.Error.Code)
	}

	request := httptest.NewRequest(http.MethodPut, "/api/v1/settings/library", strings.NewReader("{not json"))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, request)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d, want 400", rec.Code)
	}
	if body := decodeBody[errorEnvelope](t, rec); body.Error.Code != "invalid_json" {
		t.Fatalf("error code = %q", body.Error.Code)
	}

	request = httptest.NewRequest(http.MethodDelete, "/api/v1/settings/library", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, request)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE settings status = %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "PUT") {
		t.Fatalf("Allow = %q, want PUT", allow)
	}
}

func TestLibrarySearchEmptyQuery(t *testing.T) {
	t.Parallel()
	handler, _, _ := newLibraryTestServer(t)

	rec := doJSON(t, handler, http.MethodGet, "/api/v1/library/search?q=", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	results := decodeBody[library.SearchResults](t, rec)
	if len(results.Artists) != 0 || len(results.Albums) != 0 || len(results.Tracks) != 0 {
		t.Fatalf("empty query results = %+v", results)
	}
}

func TestSubsonicSettingsEndpoints(t *testing.T) {
	t.Parallel()
	handler, _, _ := newLibraryTestServer(t)

	rec := doJSON(t, handler, http.MethodGet, "/api/v1/settings/subsonic", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET subsonic settings = %d", rec.Code)
	}
	var status subsonic.CredentialStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if status.Username != "" || status.PasswordSet {
		t.Fatalf("initial subsonic status = %+v", status)
	}

	rec = doJSON(t, handler, http.MethodPut, "/api/v1/settings/subsonic", subsonicSettingsRequest{
		Username: "admin",
		Password: "s3cret",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT subsonic settings = %d; body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if status.Username != "admin" || !status.PasswordSet {
		t.Fatalf("saved subsonic status = %+v", status)
	}

	rec = doJSON(t, handler, http.MethodPut, "/api/v1/settings/subsonic", subsonicSettingsRequest{})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty subsonic settings = %d, want 400", rec.Code)
	}
	if body := decodeBody[errorEnvelope](t, rec); body.Error.Code != "invalid_credentials" {
		t.Fatalf("error code = %q", body.Error.Code)
	}
}

func TestLibrarySettingsRejectsInvalidFoldersWithoutChangingSettings(t *testing.T) {
	t.Parallel()
	handler, root, _ := newLibraryTestServer(t)
	temp := t.TempDir()
	file := filepath.Join(temp, "fixture.mp3")
	if err := os.WriteFile(file, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		path string
		want string
	}{
		{filepath.Join(temp, "missing"), "No encontramos esa carpeta en el servidor. Comprueba la ruta e inténtalo de nuevo."},
		{file, "La ruta corresponde a un archivo. Selecciona una carpeta del servidor."},
	} {
		rec := doJSON(t, handler, http.MethodPut, "/api/v1/settings/library", librarySettings{
			Directories: []library.Directory{{Path: test.path, Kind: library.DirectoryMusic}},
		})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("PUT status %d; body=%s", rec.Code, rec.Body.String())
		}
		payload := decodeBody[errorEnvelope](t, rec)
		if payload.Error.Code != "invalid_directories" || payload.Error.Message != test.want {
			t.Fatalf("unexpected validation response: %+v", payload)
		}
		rec = doJSON(t, handler, http.MethodGet, "/api/v1/settings/library", nil)
		got := decodeBody[librarySettings](t, rec)
		if rec.Code != http.StatusOK || len(got.Directories) != 1 || got.Directories[0].Path != root {
			t.Fatalf("settings changed after invalid request: status=%d; directories=%v", rec.Code, got.Directories)
		}
	}
	reason, message := directoryValidationMessage(&os.PathError{Op: "stat", Path: "/private/path", Err: os.ErrPermission})
	if reason != "permission_denied" || !strings.Contains(message, "permisos") || strings.Contains(message, "/private/path") {
		t.Fatalf("permission message = %s: %s", reason, message)
	}
}
