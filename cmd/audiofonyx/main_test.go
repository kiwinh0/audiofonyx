package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	if err := run([]string{"--version"}, &stdout, &stderr); err != nil {
		t.Fatalf("run --version: %v", err)
	}
	if !strings.Contains(stdout.String(), "Audiofonyx") {
		t.Errorf("stdout = %q, want Audiofonyx version", stdout.String())
	}
}

func TestUnknownFlagIsAnError(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	if err := run([]string{"--definitely-not-a-flag"}, &stdout, &stderr); err == nil {
		t.Fatal("run with unknown flag returned nil error")
	}
}

func TestMigrationDigestDoesNotOpenDataDirectory(t *testing.T) {
	t.Parallel()
	directory := filepath.Join(t.TempDir(), "must-not-exist")
	var a, b, stderr bytes.Buffer
	flags := []string{"--migration-digest", "--data-dir", directory}
	for _, dst := range []*bytes.Buffer{&a, &b} {
		if err := run(flags, dst, &stderr); err != nil {
			t.Fatal(err)
		}
	}
	digest, err := hex.DecodeString(strings.TrimSpace(a.String()))
	if err != nil || len(digest) != 32 || a.String() != b.String() {
		t.Fatalf("inconsistent migration digest: %q, %q (%v)", a.String(), b.String(), err)
	}
	if _, err := os.Lstat(directory); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("digest command accessed its data directory: %v", err)
	}
}
