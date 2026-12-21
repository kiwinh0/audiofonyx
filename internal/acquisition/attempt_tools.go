package acquisition

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type attemptToolsKey struct{}

// AttemptTools are the effective executable paths and audit label for one attempt.
type AttemptTools struct {
	YTDLP, QuickJS, FFmpeg, FFProbe, Summary string
	location                                 string // Isolated directory holding the paired FFmpeg and ffprobe names for yt-dlp.
	identities                               map[string]os.FileInfo
}

func toolsForAttempt(ctx context.Context) *AttemptTools {
	tools, _ := ctx.Value(attemptToolsKey{}).(*AttemptTools)
	return tools
}

func (tools AttemptTools) bind(ctx context.Context, dataDir string, download bool) (context.Context, func(), error) {
	noCleanup := func() {}
	if tools.FFProbe == "" {
		return ctx, noCleanup, errors.New("ffprobe no está disponible para esta importación")
	}
	tools.identities = make(map[string]os.FileInfo)
	for _, path := range []string{tools.YTDLP, tools.QuickJS, tools.FFmpeg, tools.FFProbe} {
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			return ctx, noCleanup, err
		}
		tools.identities[path] = info
	}
	if !download {
		return context.WithValue(ctx, attemptToolsKey{}, &tools), noCleanup, nil
	}
	if tools.YTDLP == "" || tools.FFmpeg == "" {
		return ctx, noCleanup, errors.New("yt-dlp y FFmpeg deben estar disponibles para descargar")
	}
	dir, err := os.MkdirTemp(dataDir, ".attempt-tools-")
	if err != nil {
		return ctx, noCleanup, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	for _, tool := range []struct{ name, path string }{{"ffmpeg", tools.FFmpeg}, {"ffprobe", tools.FFProbe}} {
		if err := os.Symlink(tool.path, filepath.Join(dir, tool.name)); err != nil {
			cleanup()
			return ctx, noCleanup, fmt.Errorf("preparar %s: %w", tool.name, err)
		}
	}
	tools.location = dir
	return context.WithValue(ctx, attemptToolsKey{}, &tools), cleanup, nil
}

// checked fails instead of silently adopting a different system executable.
// Managed executables are additionally leased against in-process pruning.
func (tools *AttemptTools) checked(paths ...string) error {
	for _, path := range paths {
		if path == "" {
			continue
		}
		recorded := tools.identities[path]
		now, err := os.Stat(path)
		if err != nil {
			return err
		}
		if recorded == nil || !os.SameFile(recorded, now) || recorded.Size() != now.Size() || !recorded.ModTime().Equal(now.ModTime()) {
			return fmt.Errorf("la herramienta %s cambió durante el intento", filepath.Base(path))
		}
	}
	return nil
}
