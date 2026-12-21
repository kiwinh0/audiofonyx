package acquisition

import (
	"bytes"
	"strings"
	"testing"
)

func TestExplicitMP3MayDeferDurationButSearchAndOtherLinksCannot(t *testing.T) {
	dir := t.TempDir()
	y := NewYTDLP(writeFixtureTool(t, dir, "yt-dlp", `
printf '%s\n' '{"id":"one","title":"Fixture Track","webpage_url":"https://other.invalid/replaced.mp3"}'
`))
	u := "https://fixture.invalid/Music.MP3?download=1"
	got, err := y.Resolve(t.Context(), u)
	if err != nil || got.URL != u || got.DurationMs != 0 || !got.probeDirectMP3 || got.Title != "Fixture Track" {
		t.Fatalf("direct MP3 = %+v, err = %v", got, err)
	}
	for _, link := range []string{
		"https://fixture.invalid/music.wav",
		"https://fixture.invalid/redirect?file=Music.mp3",
		"https://archive.org/download/music.mp3",
		"https://youtu.be/music.mp3",
	} {
		if _, err := y.Resolve(t.Context(), link); err == nil {
			t.Errorf("missing duration accepted for %s", link)
		}
	}
	entries := []ytEntry{{ID: "one", Title: "Fixture Track", URL: u}}
	if candidates := candidatesFromEntries(entries, "youtube"); len(candidates) != 0 {
		t.Fatalf("undated search candidate accepted: %+v", candidates)
	}
}

func TestExplicitMP3CannotSubstituteAPlaylist(t *testing.T) {
	dir := t.TempDir()
	y := NewYTDLP(writeFixtureTool(t, dir, "yt-dlp", `
printf '%s\n' '{"_type":"playlist","title":"Fake Playlist","entries":[]}'
`))
	_, err := y.Resolve(t.Context(), "https://fixture.invalid/list.mp3")
	if err == nil || isRetryable(err) || !strings.Contains(err.Error(), "un solo archivo MP3") {
		t.Fatalf("expected terminal playlist error: %v", err)
	}
}

func TestDirectMP3RejectsOverflowWithoutWritingPastLimit(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
		large bool
	}{
		{"abc", "abc", false}, {"abcd", "abcd", false}, {"abcde", "abcd", true},
	} {
		var out bytes.Buffer
		n, large, err := copyBoundedMP3(&out, strings.NewReader(test.input), 4)
		if string(out.Bytes()) != test.want || n != int64(len(test.want)) || large != test.large || err != nil {
			t.Errorf("input %q: bytes=%q, size=%d, overflow=%v, error=%v", test.input, &out, n, large, err)
		}
	}
}
