package acquisition

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/scratch"
)

// Query describes the metadata used to look for candidates.
type Query struct {
	Title      string
	Artist     string
	Album      string
	DurationMs int64
}

// SearchProvider finds candidates for a wanted track.
type SearchProvider interface {
	Name() string
	Search(ctx context.Context, query Query) ([]Candidate, error)
}

// Downloader fetches a candidate's audio into destDir and returns the file path.
type Downloader interface {
	Download(ctx context.Context, candidate Candidate, destDir string, progress func(downloaded, total int64)) (string, error)
}

// URLResolver turns a user supplied URL into a candidate with metadata.
type URLResolver interface {
	Resolve(ctx context.Context, rawURL string) (Candidate, error)
}

// YTDLP wraps the yt-dlp executable. It is used for searches, URL lookups and
// downloads; nothing in this package calls a shell.
type YTDLP struct {
	Bin string
	// ResolveBin and ResolveJSRuntime are optional dynamic resolvers used by
	// the toolchain: installing a new managed version takes effect on the
	// next command without restarting the server.
	ResolveBin       func() string
	ResolveJSRuntime func() string
	// TempRoot holds the temporary files of each run; the system's when empty.
	TempRoot string
}

func NewYTDLP(bin string) *YTDLP {
	if strings.TrimSpace(bin) == "" {
		bin = "yt-dlp"
	}
	return &YTDLP{Bin: bin}
}

func (y *YTDLP) binary(ctx context.Context) string {
	if tools := toolsForAttempt(ctx); tools != nil {
		return tools.YTDLP
	}
	if y.ResolveBin != nil {
		if path := strings.TrimSpace(y.ResolveBin()); path != "" {
			return path
		}
	}
	if bin := strings.TrimSpace(y.Bin); bin != "" {
		return bin
	}
	return "yt-dlp"
}

func (y *YTDLP) toolArgs(ctx context.Context, args []string) []string {
	var qjs, location string
	if tools := toolsForAttempt(ctx); tools != nil {
		qjs, location = tools.QuickJS, tools.location
	} else if y.ResolveJSRuntime != nil {
		qjs = strings.TrimSpace(y.ResolveJSRuntime())
	}
	if qjs != "" {
		args = append(args, "--no-js-runtimes", "--js-runtimes", "quickjs:"+qjs)
	}
	if location != "" {
		args = append(args, "--ffmpeg-location", location)
	}
	return args
}

// command prepares a run of yt-dlp. done removes its temporary files and is
// called after the process has ended, however it ended.
func (y *YTDLP) command(ctx context.Context, args []string) (cmd *exec.Cmd, done func(), err error) {
	if tools := toolsForAttempt(ctx); tools != nil {
		if err := tools.checked(tools.YTDLP, tools.QuickJS, tools.FFmpeg, tools.FFProbe); err != nil {
			return nil, nil, err
		}
	}
	args = append(args, "--socket-timeout", "15")
	cmd = exec.CommandContext(ctx, y.binary(ctx), y.toolArgs(ctx, args)...)
	configureProcess(cmd)
	done, err = scratch.Use(cmd, y.TempRoot)
	if err != nil {
		return nil, nil, err
	}
	return cmd, done, nil
}

type ytEntry struct {
	Type        string   `json:"_type"`
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Duration    float64  `json:"duration"`
	Channel     string   `json:"channel"`
	Uploader    string   `json:"uploader"`
	Artists     []string `json:"artists"`
	Artist      string   `json:"artist"`
	Album       string   `json:"album"`
	ReleaseYear int      `json:"release_year"`
	WebpageURL  string   `json:"webpage_url"`
	URL         string   `json:"url"`
	Entries     []any    `json:"entries"`
}

// YTMusicProvider exposes full metadata for manual search and bounded
// discovery plus verification for automatic acquisition.
type YTMusicProvider struct {
	client *YTDLP
}

func NewYTMusicProvider(client *YTDLP) *YTMusicProvider {
	return &YTMusicProvider{client: client}
}

func (p *YTMusicProvider) Name() string { return "ytmusic" }

func (p *YTMusicProvider) Search(ctx context.Context, query Query) ([]Candidate, error) {
	searchURL := "https://music.youtube.com/search?q=" + url.QueryEscape(searchText(query))
	entries, err := p.client.searchEntries(ctx, []string{
		"--ignore-config", "--no-warnings", "--dump-json", "--playlist-end", "6", searchURL,
	})
	if err != nil {
		return nil, err
	}
	return candidatesFromEntries(entries, "ytmusic"), nil
}

// YouTubeProvider is the fallback chain step: fast flat YouTube search results,
// which still include title, channel and duration.
type YouTubeProvider struct {
	client *YTDLP
}

func NewYouTubeProvider(client *YTDLP) *YouTubeProvider {
	return &YouTubeProvider{client: client}
}

func (p *YouTubeProvider) Name() string { return "youtube" }

func (p *YouTubeProvider) Search(ctx context.Context, query Query) ([]Candidate, error) {
	entries, err := p.client.searchEntries(ctx, []string{
		"--ignore-config", "--no-warnings", "--flat-playlist", "--dump-json",
		"ytsearch7:" + searchText(query),
	})
	if err != nil {
		return nil, err
	}
	return candidatesFromEntries(entries, "youtube"), nil
}

// SoundCloudProvider is the wider-net search step. yt-dlp's scsearch returns
// title, duration, uploader and page URL, which is enough for the same
// candidate scoring used for the music providers.
type SoundCloudProvider struct {
	client *YTDLP
}

func NewSoundCloudProvider(client *YTDLP) *SoundCloudProvider {
	return &SoundCloudProvider{client: client}
}

func (p *SoundCloudProvider) Name() string { return "soundcloud" }

func (p *SoundCloudProvider) Search(ctx context.Context, query Query) ([]Candidate, error) {
	entries, err := p.client.searchEntries(ctx, []string{
		"--ignore-config", "--no-warnings", "--flat-playlist", "--dump-json",
		"scsearch6:" + searchText(query),
	})
	if err != nil {
		return nil, err
	}
	return candidatesFromEntries(entries, "soundcloud"), nil
}

func searchText(query Query) string {
	parts := make([]string, 0, 2)
	if title := strings.TrimSpace(query.Title); title != "" {
		parts = append(parts, title)
	}
	if artist := strings.TrimSpace(query.Artist); artist != "" {
		parts = append(parts, artist)
	}
	return strings.Join(parts, " ")
}

func (y *YTDLP) searchEntries(ctx context.Context, args []string) ([]ytEntry, error) {
	cmd, done, err := y.command(ctx, args)
	if err != nil {
		return nil, err
	}
	defer done()
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("yt-dlp search: %s", exitMessage(err))
	}
	return parseJSONLines(output)
}

func parseJSONLines(output []byte) ([]ytEntry, error) {
	scanner := bufio.NewScanner(bytes.NewReader(output))
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	entries := make([]ytEntry, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var entry ytEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read yt-dlp output: %w", err)
	}
	return entries, nil
}

func candidatesFromEntries(entries []ytEntry, provider string) []Candidate {
	candidates := make([]Candidate, 0, len(entries))
	for _, entry := range entries {
		candidate, ok := candidateFromEntry(entry, provider)
		if !ok {
			continue
		}
		candidates = append(candidates, candidate)
		if len(candidates) >= 12 {
			break
		}
	}
	return candidates
}

func candidateFromEntry(entry ytEntry, provider string) (Candidate, bool) {
	return candidateFromMetadata(entry, provider, false)
}

func candidateFromMetadata(entry ytEntry, provider string, allowMissingDuration bool) (Candidate, bool) {
	title := strings.TrimSpace(entry.Title)
	durationMs := int64(math.Round(entry.Duration * 1000))
	if title == "" || (durationMs <= 0 && !allowMissingDuration) {
		return Candidate{}, false
	}
	pageURL := strings.TrimSpace(entry.WebpageURL)
	if pageURL == "" {
		pageURL = strings.TrimSpace(entry.URL)
	}
	if pageURL == "" {
		return Candidate{}, false
	}

	artist := ""
	if len(entry.Artists) > 0 {
		artist = strings.Join(entry.Artists, ", ")
	}
	if artist == "" {
		artist = strings.TrimSpace(entry.Artist)
	}
	if artist == "" {
		artist = strings.TrimSpace(entry.Channel)
	}
	if artist == "" {
		artist = strings.TrimSpace(entry.Uploader)
	}
	uploader := strings.TrimSpace(entry.Uploader)
	if uploader == "" {
		uploader = strings.TrimSpace(entry.Channel)
	}
	return Candidate{
		Provider:   provider,
		ProviderID: entry.ID,
		URL:        pageURL,
		Title:      title,
		Artist:     artist,
		Album:      strings.TrimSpace(entry.Album),
		Uploader:   uploader,
		DurationMs: durationMs,
	}, true
}

// Resolve looks up one URL and returns candidate metadata. Playlists are
// rejected until a playlist resolver exists.
func (y *YTDLP) Resolve(ctx context.Context, rawURL string) (Candidate, error) {
	if !isCredentialFreeMediaURL(rawURL) {
		return Candidate{}, errors.New("source must be an HTTP(S) URL without embedded credentials")
	}
	explicitMP3 := isExplicitDirectMP3(rawURL)
	if explicitMP3 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, mp3ResolveTimeout)
		defer cancel()
	}

	args := []string{"--ignore-config", "--no-warnings", "--dump-single-json", "--skip-download", "--no-playlist", rawURL}
	cmd, done, err := y.command(ctx, args)
	if err != nil {
		return Candidate{}, err
	}
	defer done()
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return Candidate{}, ctx.Err()
		}
		return Candidate{}, fmt.Errorf("yt-dlp lookup: %s", exitMessage(err))
	}
	var entry ytEntry
	if err := json.Unmarshal(output, &entry); err != nil {
		return Candidate{}, fmt.Errorf("decode yt-dlp lookup: %w", err)
	}
	if entry.Type == "playlist" || len(entry.Entries) > 0 || (explicitMP3 && entry.Type == "multi_video") {
		if explicitMP3 {
			return Candidate{}, permanent(fmt.Errorf("El enlace abre una lista. Usa un enlace directo a un solo archivo MP3."))
		}
		return Candidate{}, fmt.Errorf("only a single track URL is supported for now")
	}
	provider := providerFromURL(rawURL)
	candidate, ok := candidateFromEntry(entry, provider)
	if explicitMP3 && entry.Duration == 0 && (entry.Type == "" || entry.Type == "video") {
		// Never use a substituted extractor URL for the local-MP3 fallback.
		entry.WebpageURL = rawURL
		if strings.TrimSpace(entry.Title) == "" {
			link, _ := url.Parse(rawURL)
			name := filepath.Base(link.Path)
			entry.Title = strings.TrimSuffix(name, filepath.Ext(name))
		}
		candidate, ok = candidateFromMetadata(entry, provider, true)
		candidate.probeDirectMP3 = ok
	}
	if !ok {
		return Candidate{}, fmt.Errorf("yt-dlp returned no usable metadata for this URL")
	}
	if candidate.ProviderID == "" {
		candidate.ProviderID = entry.ID
	}
	candidate.Album = strings.TrimSpace(entry.Album)
	return candidate, nil
}

func providerFromURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "direct"
	}
	host := strings.ToLower(parsed.Hostname())
	switch {
	case host == "music.youtube.com":
		return "ytmusic"
	case host == "youtube.com", host == "www.youtube.com", host == "m.youtube.com", host == "youtu.be":
		return "youtube"
	case host == "soundcloud.com", strings.HasSuffix(host, ".soundcloud.com"):
		return "soundcloud"
	case host == "bandcamp.com", strings.HasSuffix(host, ".bandcamp.com"):
		return "bandcamp"
	case host == "archive.org", strings.HasSuffix(host, ".archive.org"):
		return "archive-org"
	default:
		return "direct"
	}
}

// Download downloads the best audio candidate and converts/remuxes it to m4a.
// Progress lines emitted by yt-dlp via --progress-template are parsed and
// forwarded to the callback.
func (y *YTDLP) Download(ctx context.Context, candidate Candidate, destDir string, progress func(downloaded, total int64)) (string, error) {
	if !isCredentialFreeMediaURL(candidate.URL) {
		return "", errors.New("source must be an HTTP(S) URL without embedded credentials")
	}
	if err := os.MkdirAll(destDir, 0o750); err != nil {
		return "", fmt.Errorf("create staging directory: %w", err)
	}

	if candidate.probeDirectMP3 {
		return y.downloadDirectMP3(ctx, candidate.URL, destDir)
	}

	args := []string{
		"--ignore-config", "--no-playlist", "--newline", "--no-warnings",
		"-f", "bestaudio[ext=m4a]/bestaudio",
		"-x", "--audio-format", "m4a", "--audio-quality", "0", "--embed-thumbnail",
		"--progress-template", "download:PROGRESS %(progress.downloaded_bytes)s %(progress.total_bytes)s",
		"-o", filepath.Join(destDir, "audio.%(ext)s"),
		candidate.URL,
	}
	downloadCtx, cancelDownload := context.WithCancel(ctx)
	defer cancelDownload()
	cmd, done, err := y.command(downloadCtx, args)
	if err != nil {
		return "", err
	}
	defer done()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("yt-dlp stdout: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start yt-dlp: %w", err)
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 1*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		payload, ok := strings.CutPrefix(line, "PROGRESS ")
		if !ok || progress == nil {
			continue
		}
		fields := strings.Fields(payload)
		if len(fields) < 2 {
			continue
		}
		downloaded, errA := strconv.ParseInt(fields[0], 10, 64)
		total, errB := strconv.ParseInt(fields[1], 10, 64)
		if errA == nil && errB == nil && total > 0 {
			progress(downloaded, total)
		}
	}
	scanErr := scanner.Err()
	if scanErr != nil {
		// The producer may be blocked writing to the pipe the scanner no
		// longer drains. Stop the process group before waiting for it.
		cancelDownload()
		_ = stdout.Close()
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if scanErr != nil {
		return "", fmt.Errorf("read yt-dlp progress: %w", scanErr)
	}
	if waitErr != nil {
		return "", fmt.Errorf("yt-dlp download: %s", exitMessage(waitErr, stderr.String()))
	}

	matches, err := filepath.Glob(filepath.Join(destDir, "audio.*"))
	if err != nil {
		return "", fmt.Errorf("find downloaded file: %w", err)
	}
	for _, match := range matches {
		if strings.HasSuffix(match, ".part") {
			continue
		}
		if info, err := os.Stat(match); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			return match, nil
		}
	}
	return "", errors.New("yt-dlp finished but no audio file was produced")
}

func exitMessage(err error, extra ...string) string {
	message := err.Error()
	if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
		message = strings.TrimSpace(string(exitErr.Stderr))
	}
	for _, part := range extra {
		if strings.TrimSpace(part) != "" {
			message = strings.TrimSpace(part)
		}
	}
	if len(message) > 1600 {
		message = "…" + message[len(message)-1600:]
	}
	return message
}
