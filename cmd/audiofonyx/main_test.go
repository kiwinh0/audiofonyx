package main

import (
	"bytes"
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
