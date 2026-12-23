// Package transcode provides bounded, opt-in on-the-fly audio conversion.
package transcode

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const DefaultBitrate = 128

// A player reads at playing speed and may leave its buffers full for minutes,
// so a stream has no total limit; one that stops moving frees its slot.
const idleLimit = 5 * time.Minute
const maxStartMS = int64(365 * 24 * time.Hour / time.Millisecond)

var profiles = [...]int{32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}

var (
	ErrInvalid     = errors.New("unsupported streaming format or bitrate")
	ErrUnavailable = errors.New("MP3 transcoding is unavailable")
	ErrBusy        = errors.New("all transcoding slots are busy")
	ErrConversion  = errors.New("the audio file could not be transcoded")
)

// Request returns zero for the original stream, or the MP3 bitrate in kbps.
// The MP3 profile rounds down rather than exceeding the requested ceiling.
func Request(format, bitrate string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "raw":
		return 0, nil
	case "mp3":
		if bitrate == "" || bitrate == "0" {
			return DefaultBitrate, nil
		}
	case "":
		if bitrate == "" || bitrate == "0" {
			return 0, nil
		}
	default:
		return 0, ErrInvalid
	}
	limit, err := strconv.Atoi(bitrate)
	if err != nil || limit < profiles[0] {
		return 0, ErrInvalid
	}
	for i := len(profiles) - 1; i >= 0; i-- {
		if profiles[i] <= limit {
			return profiles[i], nil
		}
	}
	return 0, ErrInvalid
}

// StartOffset parses a nonnegative decimal position with no units or sign.
func StartOffset(values []string, unitMS int64) (int64, error) {
	if len(values) == 0 {
		return 0, nil
	}
	if len(values) != 1 || unitMS <= 0 {
		return 0, ErrInvalid
	}
	offset, err := strconv.ParseUint(values[0], 10, 64)
	if err != nil || offset > uint64(maxStartMS/unitMS) {
		return 0, ErrInvalid
	}
	return int64(offset) * unitMS, nil
}

func validOffset(startMS int64) bool {
	return startMS >= 0 && startMS <= maxStartMS
}

func seconds(ms int64) string {
	return fmt.Sprintf("%d.%03d", ms/1000, ms%1000)
}

// MP3 is shared by the first-party and compatibility APIs so neither can
// bypass the global conversion limit. Its executable is selected at startup.
type MP3 struct {
	binary string
	slots  chan struct{}
	idle   time.Duration // longest wait for the encoder or the listener
	seek   *seekCache
}

type Capabilities struct {
	OriginalByteRanges bool           `json:"original_byte_ranges"`
	MP3                *MP3Capability `json:"mp3,omitempty"`
}

type MP3Capability struct {
	BitratesKbps       []int               `json:"bitrates_kbps"`
	DefaultBitrateKbps int                 `json:"default_bitrate_kbps"`
	ByteRanges         bool                `json:"byte_ranges"`
	TimeOffset         bool                `json:"time_offset"`
	Seekable           *SeekableCapability `json:"seekable,omitempty"`
}

func (m *MP3) Capabilities() Capabilities {
	result := Capabilities{OriginalByteRanges: true}
	if m != nil {
		result.MP3 = &MP3Capability{BitratesKbps: append([]int(nil), profiles[:]...), DefaultBitrateKbps: DefaultBitrate, TimeOffset: true}
		if m.seek != nil {
			result.MP3.Seekable = &SeekableCapability{maxSeekDuration, maxSeekInput, maxSeekOutput}
		}
	}
	return result
}

// NewMP3 checks that the installed FFmpeg can use the fd protocol and emit
// playable-profile MP3 bytes. Missing or unsuitable FFmpeg leaves originals
// available and does not advertise an encoding capability.
func NewMP3(ctx context.Context, binary string) *MP3 {
	if binary == "" {
		return nil
	}
	var err error
	binary, err = filepath.Abs(binary)
	if err != nil {
		return nil
	}
	binary, err = filepath.EvalSymlinks(binary)
	if err != nil {
		return nil
	}
	probe, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probe, binary, ffmpegArgs(DefaultBitrate, 0, "-f", "s16le", "-ar", "44100", "-ac", "2")...)
	cmd.Stdin = bytes.NewReader(make([]byte, 8192))
	cmd.Stdout = io.Discard
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		return nil
	}
	return &MP3{binary: binary, slots: make(chan struct{}, 2), idle: idleLimit}
}

func ffmpegArgs(bitrate int, startMS int64, input ...string) []string {
	args := []string{"-hide_banner", "-nostdin", "-loglevel", "error", "-xerror",
		"-max_alloc", "67108864", "-filter_threads", "1", "-threads", "1",
		"-protocol_whitelist", "fd"}
	args = append(args, input...)
	// Use the seekable inherited descriptor to skip most of the input. Decode
	// at most one second before the target to fill codecs' bit reservoirs.
	if startMS > 1000 {
		args = append(args, "-ss", seconds(startMS-1000))
	}
	args = append(args, "-i", "fd:")
	if startMS > 0 {
		args = append(args, "-ss", seconds(min(startMS, 1000)))
	}
	return append(args, "-map", "0:a:0", "-map_metadata", "-1", "-map_chapters", "-1",
		"-c:a", "libmp3lame", "-threads", "1", "-ar", "44100", "-ac", "2",
		"-b:a", strconv.Itoa(bitrate)+"k", "-id3v2_version", "0", "-write_xing", "0",
		"-f", "mp3", "pipe:1")
}

// Serve streams encoded bytes from an already opened local regular file.
// FFmpeg sees only its inherited input descriptor, not paths or URLs, and
// cannot open local or remote references embedded in a media container.
// After headers are sent, abort the HTTP stream on conversion failure rather
// than treating a truncated body as completed audio.
func (m *MP3) Serve(w http.ResponseWriter, r *http.Request, file *os.File, bitrate int) error {
	return m.ServeFrom(w, r, file, bitrate, 0)
}

// ServeFrom restarts an MP3 conversion on a media timeline, not a byte range.
func (m *MP3) ServeFrom(w http.ResponseWriter, r *http.Request, file *os.File, bitrate int, startMS int64) error {
	if m == nil {
		return ErrUnavailable
	}
	if !validOffset(startMS) {
		return ErrInvalid
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ErrConversion
	}
	if r.Method == http.MethodHead {
		setStreamHeaders(w, bitrate, startMS)
		w.WriteHeader(http.StatusOK)
		return nil
	}
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	default:
		return ErrBusy
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	watchdog := time.AfterFunc(min(15*time.Second, m.idle), cancel)
	defer watchdog.Stop()
	controller := http.NewResponseController(w)
	defer func() { _ = controller.SetWriteDeadline(time.Time{}) }()
	stream := progressWriter{w, func() {
		watchdog.Reset(m.idle)
		_ = controller.SetWriteDeadline(time.Now().Add(m.idle))
	}}
	cmd := exec.CommandContext(ctx, m.binary, ffmpegArgs(bitrate, startMS,
		"-format_whitelist", "mp3,flac,mov,mp4,m4a,3gp,3g2,mj2,ogg,aac,wav")...)
	cmd.Stdin = file
	cmd.WaitDelay = time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		return ErrConversion
	}
	defer out.Close()
	if err := cmd.Start(); err != nil {
		return ErrConversion
	}

	// Do not commit the response until we have actual encoded bytes.
	var head [1024]byte
	n, readErr := out.Read(head[:])
	if n == 0 || (readErr != nil && readErr != io.EOF) || ctx.Err() != nil {
		cancel()
		_ = cmd.Wait()
		return ErrConversion
	}
	setStreamHeaders(w, bitrate, startMS)
	if _, err := stream.Write(head[:n]); err != nil {
		cancel()
		_ = cmd.Wait()
		return nil
	}
	_, copyErr := io.Copy(stream, out)
	if copyErr != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	if (copyErr != nil || waitErr != nil) && r.Context().Err() == nil {
		panic(http.ErrAbortHandler)
	}
	return nil
}

// progressWriter gives each write, and the read that follows it, a fresh limit.
type progressWriter struct {
	w     io.Writer
	renew func()
}

func (p progressWriter) Write(data []byte) (int, error) {
	p.renew()
	n, err := p.w.Write(data)
	p.renew()
	return n, err
}

func setStreamHeaders(w http.ResponseWriter, bitrate int, startMS int64) {
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Accept-Ranges", "none")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Audiofonyx-Bitrate", strconv.Itoa(bitrate))
	w.Header().Set("X-Audiofonyx-Start-Ms", strconv.FormatInt(startMS, 10))
}
