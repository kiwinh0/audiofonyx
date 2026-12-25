package acquisition

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func TestRecordArtist(t *testing.T) {
	for _, test := range []struct {
		want  string
		songs []recordSong
	}{
		{"Laura", []recordSong{{artist: "Laura"}, {artist: "Ray"}, {artist: "Laura"}}},
		{"Laura", []recordSong{{artist: "Ray"}, {artist: "Ray"}, {artist: "Laura", asked: "Laura"}}},
		{"Laura", []recordSong{{artist: "Laura, Ray"}, {artist: "Laura"}}},
		{variousArtists, []recordSong{{artist: "A"}, {artist: "B"}, {artist: "C"}}},
	} {
		if got := recordArtist(test.songs); got != test.want {
			t.Errorf("recordArtist(%+v) = %q, want %q", test.songs, got, test.want)
		}
	}
}

func TestJoinRecordsNeedsTheSameTitleAndSleeve(t *testing.T) {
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
	add := func(name, artist, album string, side int) string {
		thumb := filepath.Join(t.TempDir(), "thumb.jpg")
		if err := os.WriteFile(thumb, testPicture(t, side, side), 0o600); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(h.root, name)
		codec := "aac"
		if filepath.Ext(name) == ".mp3" {
			codec = "libmp3lame"
		}
		if out, err := exec.Command(ffmpeg, "-loglevel", "error", "-f", "lavfi", "-i", "sine=d=2", "-i", thumb,
			"-map", "0:a", "-map", "1:v", "-c:a", codec, "-c:v", "copy", "-disposition:v:0", "attached_pic",
			"-metadata", "title="+name, "-metadata", "artist="+artist, "-metadata", "album_artist="+artist,
			"-metadata", "album="+album, path).CombinedOutput(); err != nil {
			t.Fatalf("make %s: %v %s", name, err, out)
		}
		id, err := h.manager.scanner.IndexFile(h.ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := add("1.m4a", "Laura", "Hits", 500)
	add("2.m4a", "Laura", "Hits", 500)
	guest := add("3.m4a", "Ray", "Hits", 500)
	guestMP3 := add("4.mp3", "Charles", "Hits", 500)
	otherSleeve := add("5.m4a", "Queen", "Hits", 400)
	otherTitle := add("6.m4a", "Ray", "Songs", 500)

	h.manager.joinRecords(h.ctx)

	album := func(id string) string {
		track, err := h.tracks.Track(h.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return track.AlbumID
	}
	if album(guest) != album(first) || album(guestMP3) != album(first) {
		t.Fatal("the songs with guests are still in albums of their own")
	}
	if album(otherSleeve) == album(first) || album(otherTitle) == album(first) {
		t.Fatal("a different record was joined")
	}
	if track, _ := h.tracks.Track(h.ctx, guest); track.Artist != "Ray" || track.Title != "3.m4a" {
		t.Fatalf("the song lost its own tags: %+v", track)
	}
	if data, _, err := library.EmbeddedCover(filepath.Join(h.root, "4.mp3")); err != nil || len(data) == 0 {
		t.Fatalf("the song lost its sleeve: %v", err)
	}
	if status := h.manager.CoverRepairStatus(); status.Joined != 2 || status.Failed != 0 {
		t.Fatalf("status = %+v", status)
	}
}
