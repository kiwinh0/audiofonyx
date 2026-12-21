package acquisition

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/library"
)

func writeFixtureTool(t *testing.T, dir, name, script string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+script), 0o750); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDownloadUsesTheSameToolsAfterActiveVersionsChange(t *testing.T) {
	f := newImportFixture(t)
	log := filepath.Join(t.TempDir(), "steps")
	switchFile := filepath.Join(t.TempDir(), "next-version")
	t.Setenv("AUDIOFONYX_TEST_LOG", log)
	t.Setenv("AUDIOFONYX_TEST_SWITCH", switchFile)
	toolset := func(label string) AttemptTools {
		dir := t.TempDir()
		header := "version=" + label + "\n"
		ff := writeFixtureTool(t, dir, "ffmpeg", header+`
echo "$version ffmpeg" >> "$AUDIOFONYX_TEST_LOG"
input=
output=
while [ "$#" -gt 0 ]; do
  if [ "$1" = -i ]; then shift; input=$1; fi
  output=$1
  shift
done
if [ -n "$input" ]; then /bin/cp "$input" "$output"; fi
`)
		probe := writeFixtureTool(t, dir, "ffprobe", header+`
for arg do path=$arg; done
echo "$version ffprobe ${path##*/}" >> "$AUDIOFONYX_TEST_LOG"
echo '{"streams":[{"codec_type":"audio","codec_name":"aac","duration":"200.0"}],"format":{"duration":"200.0"}}'
`)
		qjs := writeFixtureTool(t, dir, "qjs", header+`echo "$version qjs" >> "$AUDIOFONYX_TEST_LOG"`)
		yt := writeFixtureTool(t, dir, "yt-dlp", header+`
mode=search
js=
ff=
output=
cleared=
while [ "$#" -gt 0 ]; do
  case "$1" in
    --dump-single-json) mode=resolve ;;
    --no-js-runtimes) cleared=yes ;;
    --js-runtimes) shift; js=${1#quickjs:} ;;
    --ffmpeg-location) shift; ff=$1 ;;
    -o) shift; output=$1; mode=download ;;
  esac
  shift
done
[ "$cleared" = yes ] && [ -n "$js" ] && [ -n "$ff" ]
echo "$version $mode" >> "$AUDIOFONYX_TEST_LOG"
"$js"
if [ "$mode" = download ]; then
  "$ff/ffmpeg"
  "$ff/ffprobe" conversion
  printf 'fixture audio' > "${output%.*}.m4a"
else
  printf '%s\n' '{"id":"fixture","title":"Synthetic Song","uploader":"Fixture Artist","duration":200,"webpage_url":"https://fixture.invalid/song"}'
  : > "$AUDIOFONYX_TEST_SWITCH"
fi
`)
		return AttemptTools{YTDLP: yt, QuickJS: qjs, FFmpeg: ff, FFProbe: probe, Summary: label}
	}
	a, b := toolset("old"), toolset("new")
	resolved := 0
	f.manager.snapshotTools = func(context.Context) (AttemptTools, func()) {
		tools := a
		if _, err := os.Stat(switchFile); err == nil {
			tools = b
		}
		return tools, func() { resolved++ }
	}
	ytdlp := NewYTDLP("/must-not-execute")
	f.manager.providers = []SearchProvider{NewYouTubeProvider(ytdlp)}
	f.manager.resolver, f.manager.downloader, f.manager.media = ytdlp, ytdlp, FFmpeg{}
	f.manager.scanner = library.NewScanner(f.db.DB, library.LocalInspector{})
	for i, input := range []Input{
		{Title: "Synthetic Song", Artist: "Fixture Artist", Album: "Proof", DurationMs: 200000},
		{Title: "Other Song", Artist: "Fixture Artist", Album: "Proof", DurationMs: 200000, SourceURL: "https://fixture.invalid/other"},
	} {
		job, err := f.store.Create(t.Context(), input)
		if err != nil {
			t.Fatal(err)
		}
		f.manager.runJob(t.Context(), job)
		got, err := f.store.Get(t.Context(), job.ID)
		if err != nil || got.State != StateReady || got.TrackID == "" || got.ToolVersions != []string{"old", "new"}[i] {
			t.Fatalf("job = %+v, err = %v", got, err)
		}
	}
	if resolved != 2 {
		t.Fatalf("released %d snapshots, want 2", resolved)
	}
	output, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := `old search
old qjs
old download
old qjs
old ffmpeg
old ffprobe conversion
old ffprobe audio.m4a
old ffmpeg
old ffprobe Synthetic Song.m4a
new resolve
new qjs
new download
new qjs
new ffmpeg
new ffprobe conversion
new ffprobe audio.m4a
new ffmpeg
new ffprobe Other Song.m4a
`
	if string(output) != want {
		t.Fatalf("tool invocations:\n%s\nwant:\n%s", strings.TrimSpace(string(output)), strings.TrimSpace(want))
	}
}

func TestPinnedAttemptRejectsSystemBinaryReplacement(t *testing.T) {
	dir := t.TempDir()
	path := writeFixtureTool(t, dir, "ffprobe", "echo old")
	snapshot := AttemptTools{FFProbe: path}
	ctx, cleanup, err := snapshot.bind(t.Context(), dir, false)
	defer cleanup()
	if err != nil {
		t.Fatal(err)
	}
	replacement := writeFixtureTool(t, dir, "new-probe", "echo new")
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	if err := toolsForAttempt(ctx).checked(path); err == nil {
		t.Fatal("snapshot silently accepted a different executable at the same path")
	}
}
