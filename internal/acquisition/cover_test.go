package acquisition

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func testPicture(t *testing.T, width, height int) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := jpeg.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	jfif := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0}
	return append(jfif, out.Bytes()[2:]...) // The header that other tools write.
}

func TestBetterCover(t *testing.T) {
	sleeve, wide, square := testPicture(t, 500, 500), testPicture(t, 1280, 720), testPicture(t, 300, 300)
	asked := 0
	found := func(context.Context, string, string, string, string) ([]byte, error) { asked++; return sleeve, nil }
	missing := func(context.Context, string, string, string, string) ([]byte, error) {
		return nil, errors.New("none")
	}
	m := &Manager{covers: found}
	if got := m.betterCover(context.Background(), "a", "b", "c", "", square); got != nil || asked != 0 {
		t.Fatal("a square picture without a catalogue address must stay, and nothing be asked")
	}
	if got := m.betterCover(context.Background(), "a", "b", "c", "https://x.dzcdn.net/1.jpg", square); !bytes.Equal(got, sleeve) {
		t.Fatal("the catalogue picture must win when the song came from the catalogue")
	}
	if got := m.betterCover(context.Background(), "a", "b", "c", "", wide); !bytes.Equal(got, sleeve) {
		t.Fatal("a video picture must be replaced")
	}
	crop, _ := cropSquare(wide)
	if got := m.betterCover(context.Background(), "a", "b", "c", "", crop); !bytes.Equal(got, sleeve) {
		t.Fatal("an earlier crop of a video picture must be looked up again")
	}
	m.covers = missing
	if m.betterCover(context.Background(), "a", "b", "c", "", crop) != nil {
		t.Fatal("a crop without a sleeve must stay as it is")
	}
	width, height, ok := coverShape(m.betterCover(context.Background(), "a", "b", "c", "", wide))
	if !ok || width != 720 || height != 720 {
		t.Fatalf("without a sleeve the picture is cropped, got %dx%d", width, height)
	}
}

func TestRepairCoversRewritesVideoPictures(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe not installed")
	}
	h := newTestHarness(t, &fakeProvider{name: "none"}, &fakeDownloader{}, FFmpeg{FFmpegPath: ffmpeg, FFProbePath: ffprobe})
	h.manager.scanner = library.NewScanner(h.db, library.LocalInspector{})

	add := func(name string, width, height int) string {
		thumb := filepath.Join(t.TempDir(), "thumb.jpg")
		if err := os.WriteFile(thumb, testPicture(t, width, height), 0o600); err != nil {
			t.Fatal(err)
		}
		path, codec := filepath.Join(h.root, name+".m4a"), "aac"
		if name == "song" {
			path, codec = filepath.Join(h.root, name+".mp3"), "libmp3lame"
		}
		out, err := exec.Command(ffmpeg, "-loglevel", "error", "-f", "lavfi", "-i", "sine=d=2", "-i", thumb,
			"-map", "0:a", "-map", "1:v", "-c:a", codec, "-c:v", "copy", "-disposition:v:0", "attached_pic",
			"-metadata", "title="+name, "-metadata", "artist=Someone", "-metadata", "album=Record", path).CombinedOutput()
		if err != nil {
			t.Fatalf("make %s: %v %s", name, err, out)
		}
		return path
	}
	video, scan := add("video", 1280, 720), add("scan", 600, 450)
	song := add("song", 1280, 720)
	ids := map[string]string{}
	for _, path := range []string{video, scan, song} {
		id, err := h.manager.scanner.IndexFile(h.ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		ids[path] = id
	}
	untouched, err := os.ReadFile(scan)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := h.manager.StartCoverRepair(h.ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for h.manager.CoverRepairStatus().Running {
		if time.Now().After(deadline) {
			t.Fatal("repair did not finish")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if status := h.manager.CoverRepairStatus(); status.Total != 3 || status.Repaired != 2 || status.Failed != 0 {
		t.Fatalf("status = %+v", status)
	}
	data, _, err := library.EmbeddedCover(video)
	if err != nil {
		t.Fatal(err)
	}
	if width, height, ok := coverShape(data); !ok || width != height {
		t.Fatalf("cover is %dx%d", width, height)
	}
	data, _, err = library.EmbeddedCover(song)
	if width, height, ok := coverShape(data); err != nil || !ok || width != height {
		t.Fatalf("mp3 cover is %dx%d, err = %v", width, height, err)
	}
	track, err := h.tracks.Track(h.ctx, ids[video])
	if err != nil || track.Title != "video" {
		t.Fatalf("track = %+v, err = %v", track, err)
	}
	if after, _ := os.ReadFile(scan); !bytes.Equal(after, untouched) {
		t.Fatal("a picture that is not a video's was rewritten in a file that was not downloaded here")
	}
}
