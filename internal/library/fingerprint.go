package library

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var ErrFingerprintUnavailable = errors.New("library: fingerprint unavailable")

// Fingerprinter computes Chromaprint audio fingerprints by shelling out to the
// external `fpcalc` binary. It is optional: the scanner skips it when fpcalc is
// not installed. AcoustID lookup (matching a fingerprint to MusicBrainz
// recordings) is separate and requires an API key.
type Fingerprinter struct {
	Path string
}

func NewFingerprinter(path string) *Fingerprinter {
	return &Fingerprinter{Path: path}
}

func (f *Fingerprinter) Available() bool {
	if f == nil || strings.TrimSpace(f.Path) == "" {
		return false
	}
	info, err := os.Stat(f.Path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// Fingerprint returns the raw Chromaprint fingerprint for an audio file.
func (f *Fingerprinter) Fingerprint(ctx context.Context, path string) (string, error) {
	if !f.Available() {
		return "", ErrFingerprintUnavailable
	}
	output, err := exec.CommandContext(ctx, f.Path, path).Output()
	if err != nil {
		return "", fmt.Errorf("fpcalc: %w", err)
	}
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "FINGERPRINT="); ok {
			if value = strings.TrimSpace(value); value != "" {
				return value, nil
			}
		}
	}
	return "", errors.New("fpcalc: no fingerprint in output")
}
