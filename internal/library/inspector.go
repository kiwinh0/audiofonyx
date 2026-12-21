package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dhowden/tag"
)

// AudioMetadata is what the scanner needs to know about one audio file.
type AudioMetadata struct {
	Title       string
	Artist      string
	AlbumArtist string
	Album       string
	Year        string
	Genre       string
	TrackNumber int
	DiscNumber  int
	DurationMs  int64
	Codec       string
	Bitrate     int
	SampleRate  int
	Channels    int
	HasCover    bool
}

// Inspector extracts metadata from a file. It is an interface so scanner
// tests can run without real audio files or ffprobe.
type Inspector interface {
	Inspect(ctx context.Context, path string) (AudioMetadata, error)
}

// ProbeResult holds the technical fields provided by ffprobe.
type ProbeResult struct {
	DurationMs int64
	Codec      string
	Bitrate    int
	SampleRate int
	Channels   int
}

// Prober is the small boundary around ffprobe.
type Prober interface {
	Probe(ctx context.Context, path string) (ProbeResult, error)
}

// LocalInspector reads tags with github.com/dhowden/tag and, when a Prober is
// configured, fills technical fields (duration, codec, bitrate) with ffprobe.
type LocalInspector struct {
	Prober Prober
}

func (i LocalInspector) Inspect(ctx context.Context, path string) (AudioMetadata, error) {
	file, err := os.Open(path)
	if err != nil {
		return AudioMetadata{}, fmt.Errorf("open audio file: %w", err)
	}
	metadata, tagErr := tag.ReadFrom(file)
	_ = file.Close()

	var meta AudioMetadata
	if tagErr == nil && metadata != nil {
		meta.Title = strings.TrimSpace(metadata.Title())
		meta.Artist = strings.TrimSpace(metadata.Artist())
		meta.AlbumArtist = strings.TrimSpace(metadata.AlbumArtist())
		meta.Album = strings.TrimSpace(metadata.Album())
		meta.Genre = strings.TrimSpace(metadata.Genre())
		if year := metadata.Year(); year > 0 {
			meta.Year = strconv.Itoa(year)
		}
		if track, _ := metadata.Track(); track > 0 {
			meta.TrackNumber = track
		}
		if disc, _ := metadata.Disc(); disc > 0 {
			meta.DiscNumber = disc
		}
		if picture := metadata.Picture(); picture != nil && len(picture.Data) > 0 {
			meta.HasCover = true
		}
	}

	if meta.Title == "" {
		meta.Title = strings.TrimSpace(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	}
	if meta.Title == "" {
		meta.Title = "Unknown Title"
	}
	if meta.Artist == "" {
		meta.Artist = meta.AlbumArtist
	}
	if meta.Artist == "" {
		meta.Artist = UnknownArtist
	}
	if meta.AlbumArtist == "" {
		meta.AlbumArtist = meta.Artist
	}
	if meta.Album == "" {
		meta.Album = UnknownAlbum
	}

	if i.Prober != nil {
		if probe, err := i.Prober.Probe(ctx, path); err == nil {
			meta.DurationMs = probe.DurationMs
			meta.Codec = probe.Codec
			meta.Bitrate = probe.Bitrate
			meta.SampleRate = probe.SampleRate
			meta.Channels = probe.Channels
		}
	}
	return meta, nil
}

// FFProbe runs ffprobe as a subprocess and parses its JSON output.
type FFProbe struct {
	Path string
}

type ffprobeOutput struct {
	Streams []struct {
		CodecType  string `json:"codec_type"`
		CodecName  string `json:"codec_name"`
		SampleRate string `json:"sample_rate"`
		Channels   int    `json:"channels"`
		BitRate    string `json:"bit_rate"`
		Duration   string `json:"duration"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
		BitRate  string `json:"bit_rate"`
	} `json:"format"`
}

func (p FFProbe) Probe(ctx context.Context, path string) (ProbeResult, error) {
	return p.probe(ctx, path, nil)
}

// ProbeLocalMP3 accepts only a staged local MP3, not a playlist or network input.
func (p FFProbe) ProbeLocalMP3(ctx context.Context, path string) (ProbeResult, error) {
	if !filepath.IsAbs(path) {
		return ProbeResult{}, errors.New("expected an absolute, local MP3 path")
	}
	return p.probe(ctx, path, []string{"-protocol_whitelist", "file", "-f", "mp3"})
}

func (p FFProbe) probe(ctx context.Context, path string, inputOptions []string) (ProbeResult, error) {
	executable := p.Path
	if executable == "" {
		executable = "ffprobe"
	}
	args := []string{
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
	}
	args = append(args, inputOptions...)
	cmd := exec.CommandContext(ctx, executable, append(args, path)...)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return ProbeResult{}, fmt.Errorf("ffprobe: %s: %w", strings.TrimSpace(string(exitErr.Stderr)), exitErr)
		}
		return ProbeResult{}, fmt.Errorf("ffprobe: %w", err)
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return ProbeResult{}, fmt.Errorf("decode ffprobe output: %w", err)
	}

	var result ProbeResult
	for index := range parsed.Streams {
		stream := &parsed.Streams[index]
		if stream.CodecType != "audio" {
			continue
		}
		result.Codec = stream.CodecName
		result.SampleRate = parseInt(stream.SampleRate)
		result.Channels = stream.Channels
		result.Bitrate = parseInt(stream.BitRate)
		result.DurationMs = parseDurationMs(stream.Duration)
		break
	}
	if result.Bitrate == 0 {
		result.Bitrate = parseInt(parsed.Format.BitRate)
	}
	if result.DurationMs == 0 {
		result.DurationMs = parseDurationMs(parsed.Format.Duration)
	}
	return result, nil
}

func parseInt(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 {
		return 0
	}
	return parsed
}

func parseDurationMs(value string) int64 {
	seconds, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || seconds < 0 {
		return 0
	}
	return int64(math.Round(seconds * 1000))
}
