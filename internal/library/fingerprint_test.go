package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeFakeFPCalc(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fpcalc")
	script := "#!/bin/sh\necho 'FINGERPRINT=AQADtEmi'\necho 'DURATION=214'\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFingerprinter(t *testing.T) {
	t.Parallel()
	path := writeFakeFPCalc(t)
	fp := NewFingerprinter(path)
	if !fp.Available() {
		t.Fatal("fake fpcalc should be available")
	}
	fingerprint, err := fp.Fingerprint(context.Background(), "song.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint != "AQADtEmi" {
		t.Fatalf("fingerprint = %q", fingerprint)
	}
}

func TestFingerprinterUnavailable(t *testing.T) {
	t.Parallel()
	fp := NewFingerprinter(filepath.Join(t.TempDir(), "missing-fpcalc"))
	if fp.Available() {
		t.Fatal("missing fpcalc should be unavailable")
	}
	if _, err := fp.Fingerprint(context.Background(), "song.mp3"); !errors.Is(err, ErrFingerprintUnavailable) {
		t.Fatalf("error = %v, want ErrFingerprintUnavailable", err)
	}
}
