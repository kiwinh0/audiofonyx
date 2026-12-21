package acquisition

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	mp3ResolveTimeout       = 30 * time.Second
	mp3DownloadTimeout      = 4 * time.Minute
	mp3ProbeTimeout         = 15 * time.Second
	maxDirectMP3Bytes       = 100 << 20
	invalidDirectMP3Message = "El archivo no es un MP3 reproducible o no se pudo medir su duración. Comprueba el enlace e inténtalo con un MP3 válido."
)

type directMP3Key struct{}

func stagedDirectMP3(ctx context.Context) bool {
	value, _ := ctx.Value(directMP3Key{}).(bool)
	return value
}

func isExplicitDirectMP3(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" &&
		strings.EqualFold(filepath.Ext(u.Path), ".mp3") && providerFromURL(rawURL) == "direct"
}

// downloadDirectMP3 stages the original bytes. yt-dlp never postprocesses or
// passes this URL to ffprobe; an unknown-length response cannot exceed the write cap.
func (y *YTDLP) downloadDirectMP3(ctx context.Context, rawURL, destDir string) (string, error) {
	if !isExplicitDirectMP3(rawURL) {
		return "", permanent(errors.New("Usa un enlace directo a un archivo MP3."))
	}
	work, cancel := context.WithTimeout(ctx, mp3DownloadTimeout)
	defer cancel()
	cmd, err := y.command(work, []string{
		"--ignore-config", "--no-playlist", "--no-progress", "--no-warnings",
		"--socket-timeout", "15", "--retries", "0", "--fragment-retries", "0",
		"--downloader", "native",
		"-f", "bestaudio[protocol=https]/bestaudio[protocol=http]/best[protocol=https]/best[protocol=http]",
		"-o", "-", rawURL,
	})
	if err != nil {
		return "", err
	}
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	defer stream.Close()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	path := filepath.Join(destDir, "audio.mp3")
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer out.Close()
	complete := false
	defer func() {
		if !complete {
			_ = os.Remove(path)
		}
	}()
	if err := cmd.Start(); err != nil {
		return "", err
	}
	n, tooLarge, copyErr := copyBoundedMP3(out, stream, maxDirectMP3Bytes)
	if tooLarge || copyErr != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if tooLarge {
		return "", permanent(errors.New("El MP3 supera el límite de 100 MiB. Usa un archivo más pequeño."))
	}
	if errors.Is(work.Err(), context.DeadlineExceeded) {
		return "", errors.New("La descarga del MP3 tardó demasiado. Comprueba el enlace o vuelve a intentarlo.")
	}
	if copyErr != nil {
		return "", fmt.Errorf("guardar MP3 temporal: %w", copyErr)
	}
	if waitErr != nil {
		return "", fmt.Errorf("no se pudo descargar el MP3: %s", exitMessage(waitErr, stderr.String()))
	}
	if n == 0 {
		return "", permanent(errors.New("El enlace devolvió un archivo vacío. Comprueba el enlace o elige otro MP3."))
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	complete = true
	return path, nil
}

// The sentinel byte is read only to distinguish an exact fit from overflow.
func copyBoundedMP3(out io.Writer, stream io.Reader, limit int64) (n int64, tooLarge bool, err error) {
	n, err = io.Copy(out, io.LimitReader(stream, limit))
	if err != nil || n < limit {
		return n, false, err
	}
	var extra [1]byte
	size, err := io.ReadFull(stream, extra[:])
	if err == io.EOF {
		err = nil
	}
	return n, size != 0, err
}
