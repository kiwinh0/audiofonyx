package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func libraryTracks(t *testing.T, handler http.Handler) map[string]library.Track {
	t.Helper()
	rec := doJSON(t, handler, http.MethodGet, "/api/v1/library/tracks", nil)
	body := decodeBody[struct {
		Tracks []library.Track `json:"tracks"`
	}](t, rec)
	byTitle := make(map[string]library.Track)
	for _, track := range body.Tracks {
		byTitle[track.Title] = track
	}
	return byTitle
}

// makeUndeletable replaces a file with a non-empty directory, which os.Remove
// refuses even when the tests run as root.
func makeUndeletable(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "child"), 0o750); err != nil {
		t.Fatal(err)
	}
}

func TestDeletingFilesKeepsTracksWhoseFileRemains(t *testing.T) {
	for _, kind := range []string{"tracks", "albums", "artists"} {
		t.Run(kind, func(t *testing.T) {
			handler, root, _ := newLibraryTestServer(t)
			runScan(t, handler)
			before := libraryTracks(t, handler)
			alpha, beta := before["Alpha"], before["Beta"]
			makeUndeletable(t, filepath.Join(root, "one.mp3"))

			id := map[string]string{"tracks": alpha.ID, "albums": alpha.AlbumID, "artists": alpha.ArtistID}[kind]
			rec := doJSON(t, handler, http.MethodDelete, "/api/v1/library/"+kind+"/"+id+"?delete_files=1", nil)
			if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "file_delete_failed") {
				t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
			}
			after := libraryTracks(t, handler)
			if after["Alpha"].ID != alpha.ID {
				t.Fatalf("the track whose file remains was removed: %+v", after)
			}
			// Deleting one track must not touch the other; for an album or an
			// artist the deletable file goes together with its track.
			_, betaListed := after["Beta"]
			_, statErr := os.Stat(filepath.Join(root, "two.flac"))
			if wantBeta := kind == "tracks"; betaListed != wantBeta || (statErr == nil) != wantBeta {
				t.Fatalf("beta listed = %v file error = %v, id was %s", betaListed, statErr, beta.ID)
			}
		})
	}
}

func TestDeletingFilesRemovesTracksAndToleratesMissingFiles(t *testing.T) {
	handler, root, _ := newLibraryTestServer(t)
	runScan(t, handler)
	album := libraryTracks(t, handler)["Alpha"].AlbumID
	if err := os.Remove(filepath.Join(root, "one.mp3")); err != nil {
		t.Fatal(err)
	}
	rec := doJSON(t, handler, http.MethodDelete, "/api/v1/library/albums/"+album+"?delete_files=1", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"files_deleted":1`) ||
		!strings.Contains(rec.Body.String(), `"removed":2`) {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if left := libraryTracks(t, handler); len(left) != 0 {
		t.Fatalf("tracks left: %+v", left)
	}
	if _, err := os.Stat(filepath.Join(root, "two.flac")); !os.IsNotExist(err) {
		t.Fatalf("file still on disk: %v", err)
	}
	for _, kind := range []string{"track", "album", "artist"} {
		rec := doJSON(t, handler, http.MethodDelete, "/api/v1/library/"+kind+"s/unknown?delete_files=1", nil)
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), kind+" not found") {
			t.Fatalf("%s: status = %d body = %s", kind, rec.Code, rec.Body.String())
		}
	}
}
