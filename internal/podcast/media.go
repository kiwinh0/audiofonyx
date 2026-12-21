package podcast

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/library"
)

// TagMetadata is the metadata written into a downloaded episode file.
type TagMetadata struct {
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	TrackNumber int
}

// Media is the small boundary around ffprobe/ffmpeg used by the downloader.
type Media interface {
	Probe(ctx context.Context, path string) (library.ProbeResult, error)
	Tag(ctx context.Context, input, output string, metadata TagMetadata) error
}

// FFmpeg implements Media with the system ffmpeg and ffprobe.
type FFmpeg struct {
	FFmpegPath  string
	FFProbePath string
}

func (f FFmpeg) Probe(ctx context.Context, path string) (library.ProbeResult, error) {
	return library.FFProbe{Path: f.FFProbePath}.Probe(ctx, path)
}

func (f FFmpeg) Tag(ctx context.Context, input, output string, metadata TagMetadata) error {
	executable := f.FFmpegPath
	if strings.TrimSpace(executable) == "" {
		executable = "ffmpeg"
	}
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-i", input, "-map_metadata", "-1", "-c", "copy",
	}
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
	args = append(args, output)
	command := exec.CommandContext(ctx, executable, args...)
	outputBytes, err := command.CombinedOutput()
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
