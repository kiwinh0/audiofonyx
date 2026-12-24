package acquisition

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/library"
)

// TagMetadata is the set of fields written into a downloaded file.
type TagMetadata struct {
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	TrackNumber int
	// CoverPath is a picture to store in the file instead of the one it has.
	CoverPath string
	// KeepTags leaves the tags of the file as they are.
	KeepTags bool
	// Format names the container when the output has no telling extension.
	Format string
}

// MediaTools is the small boundary around ffmpeg and ffprobe used by the
// pipeline. Tests substitute a fake.
type MediaTools interface {
	Probe(ctx context.Context, path string) (library.ProbeResult, error)
	Tag(ctx context.Context, input, output string, metadata TagMetadata) error
}

// FFmpeg implements MediaTools with the ffmpeg and ffprobe executables.
type FFmpeg struct {
	FFmpegPath  string
	FFProbePath string
}

func (f FFmpeg) Probe(ctx context.Context, path string) (library.ProbeResult, error) {
	executable := f.FFProbePath
	if tools := toolsForAttempt(ctx); tools != nil {
		if err := tools.checked(tools.FFProbe); err != nil {
			return library.ProbeResult{}, err
		}
		executable = tools.FFProbe
	}
	probe := library.FFProbe{Path: executable}
	if !stagedDirectMP3(ctx) {
		return probe.Probe(ctx, path)
	}
	probeCtx, cancel := context.WithTimeout(ctx, mp3ProbeTimeout)
	defer cancel()
	absolute, err := filepath.Abs(path)
	if err != nil {
		return library.ProbeResult{}, err
	}
	result, err := probe.ProbeLocalMP3(probeCtx, absolute)
	if probeCtx.Err() != nil {
		return result, probeCtx.Err()
	}
	var failure *exec.ExitError
	if errors.As(err, &failure) {
		return result, permanent(errors.New(invalidDirectMP3Message))
	}
	return result, err
}

// Tag remuxes the audio without re-encoding and replaces its metadata tags.
func (f FFmpeg) Tag(ctx context.Context, input, output string, metadata TagMetadata) error {
	executable := f.FFmpegPath
	if tools := toolsForAttempt(ctx); tools != nil {
		if err := tools.checked(tools.FFmpeg); err != nil {
			return err
		}
		executable = tools.FFmpeg
	}
	if strings.TrimSpace(executable) == "" {
		executable = "ffmpeg"
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-y"}
	if stagedDirectMP3(ctx) {
		args = append(args, "-protocol_whitelist", "file", "-f", "mp3")
	}
	args = append(args, "-i", input)
	if metadata.CoverPath != "" {
		args = append(args, "-i", metadata.CoverPath, "-map", "0:a", "-map", "1:v", "-disposition:v:0", "attached_pic")
	}
	tags := "-1"
	if metadata.KeepTags {
		tags = "0"
	}
	args = append(args, "-map_metadata", tags, "-c", "copy")
	add := func(key, value string) {
		if strings.TrimSpace(value) != "" {
			args = append(args, "-metadata", key+"="+value)
		}
	}
	add("title", metadata.Title)
	add("artist", metadata.Artist)
	add("album", metadata.Album)
	add("album_artist", metadata.AlbumArtist)
	if metadata.TrackNumber > 0 {
		args = append(args, "-metadata", fmt.Sprintf("track=%d", metadata.TrackNumber))
	}
	if metadata.Format == "mp3" || strings.EqualFold(filepath.Ext(output), ".mp3") {
		args = append(args, "-id3v2_version", "3")
	}
	if metadata.Format != "" {
		args = append(args, "-f", metadata.Format)
	}
	args = append(args, output)

	cmd := exec.CommandContext(ctx, executable, args...)
	configureProcess(cmd)
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		message := strings.TrimSpace(string(outputBytes))
		if len(message) > 1200 {
			message = message[len(message)-1200:]
		}
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("ffmpeg tag: %s", message)
	}
	return nil
}
