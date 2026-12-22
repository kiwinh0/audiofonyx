package transcode

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"
)

const (
	maxSeekDuration = 8 * 60 * 1000
	maxSeekInput    = 64 << 20
	maxSeekOutput   = 20 << 20
)

var ErrSeekableLimit = errors.New("track exceeds seekable transcoding limits")

type SeekableCapability struct {
	MaxDurationMS  int `json:"max_duration_ms"`
	MaxInputBytes  int `json:"max_input_bytes"`
	MaxOutputBytes int `json:"max_output_bytes"`
}

type seekCache struct {
	sync.Mutex
	dir     string
	source  [32]byte
	bitrate int
	file    *os.File
	size    int64
	etag    string
	readers int
}

func temporaryArtifact(dir string) (*os.File, error) {
	f, err := os.CreateTemp(dir, ".audiofonyx-encoded-")
	if err != nil {
		return nil, err
	}
	if err := os.Remove(f.Name()); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// EnableSeekable verifies that the application can create private temporary
// storage. An unlinked file is reclaimed on process exit, even after a crash.
func (m *MP3) EnableSeekable(dir string) {
	if m == nil {
		return
	}
	f, err := temporaryArtifact(dir)
	if err != nil {
		return
	}
	f.Close()
	m.seek = &seekCache{dir: dir}
}

type cancellableReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancellableReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func digestInput(ctx context.Context, input *os.File) (key [32]byte, err error) {
	if _, err = input.Seek(0, io.SeekStart); err != nil {
		return
	}
	hash := sha256.New()
	var n int64
	n, err = io.Copy(hash, io.LimitReader(cancellableReader{ctx, input}, maxSeekInput+1))
	if err != nil {
		return
	}
	if n > maxSeekInput {
		return key, ErrSeekableLimit
	}
	copy(key[:], hash.Sum(nil))
	_, err = input.Seek(0, io.SeekStart)
	return
}

func (m *MP3) ServeSeekable(w http.ResponseWriter, r *http.Request, input *os.File, bitrate int, durationMS int64) error {
	if m == nil || m.seek == nil {
		return ErrUnavailable
	}
	info, err := input.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ErrConversion
	}
	if durationMS <= 0 || durationMS > maxSeekDuration || info.Size() > maxSeekInput {
		return ErrSeekableLimit
	}
	cache := m.seek
	if !cache.TryLock() {
		return ErrBusy
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	source, err := digestInput(ctx, input)
	if err != nil {
		cache.Unlock()
		return err
	}
	if cache.file == nil || cache.source != source || cache.bitrate != bitrate {
		if cache.readers != 0 {
			cache.Unlock()
			return ErrBusy
		}
		select {
		case m.slots <- struct{}{}:
		default:
			cache.Unlock()
			return ErrBusy
		}
		if cache.file != nil {
			cache.file.Close()
			cache.file = nil
		}
		artifact, size, etag, err := m.renderSeekable(ctx, cache.dir, input, source, bitrate)
		<-m.slots
		if err != nil {
			cache.Unlock()
			return err
		}
		cache.source, cache.bitrate = source, bitrate
		cache.file, cache.size, cache.etag = artifact, size, etag
	}
	body, etag := io.NewSectionReader(cache.file, 0, cache.size), cache.etag
	cache.readers++
	cache.Unlock()
	defer func() { cache.Lock(); cache.readers--; cache.Unlock() }()
	controller := http.NewResponseController(w)
	if controller.SetWriteDeadline(time.Now().Add(45*time.Second)) == nil {
		defer controller.SetWriteDeadline(time.Time{})
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Audiofonyx-Bitrate", fmt.Sprint(bitrate))
	http.ServeContent(w, r, "audio.mp3", time.Time{}, body)
	return nil
}

func (m *MP3) renderSeekable(ctx context.Context, dir string, input *os.File, source [32]byte, bitrate int) (*os.File, int64, string, error) {
	artifact, err := temporaryArtifact(dir)
	if err != nil {
		return nil, 0, "", ErrUnavailable
	}
	keep := false
	defer func() {
		if !keep {
			artifact.Close()
		}
	}()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.binary, ffmpegArgs(bitrate, 0, "-format_whitelist", "mp3,flac,mov,mp4,m4a,3gp,3g2,mj2,ogg,aac,wav")...)
	cmd.Stdin = input
	cmd.WaitDelay = time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, 0, "", ErrConversion
	}
	defer out.Close()
	if err = cmd.Start(); err != nil {
		return nil, 0, "", ErrConversion
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(artifact, hash), io.LimitReader(out, maxSeekOutput+1))
	if err != nil || n > maxSeekOutput {
		cancel()
	}
	waitErr := cmd.Wait()
	if n > maxSeekOutput {
		return nil, 0, "", ErrSeekableLimit
	}
	if err != nil || waitErr != nil || n == 0 {
		return nil, 0, "", ErrConversion
	}
	after, err := digestInput(ctx, input)
	if err != nil || source != after {
		return nil, 0, "", ErrConversion
	}
	keep = true
	return artifact, n, `"sha256-` + hex.EncodeToString(hash.Sum(nil)) + `"`, nil
}
