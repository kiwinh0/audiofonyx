package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

const setupCodeFile = ".setup-code"

var setupCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{32}$`)

// loadSetupCode accepts only the private token created by the native installer.
// A missing or invalid token must stop an uninitialized network-facing service.
func loadSetupCode(dataDir string) (string, error) {
	path := filepath.Join(dataDir, setupCodeFile)
	info, err := os.Lstat(path)
	if err != nil {
		return "", fmt.Errorf("read setup code: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() != 32 {
		return "", fmt.Errorf("setup code must be a private regular 32-byte file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return "", fmt.Errorf("setup code file changed on open")
	}
	raw, err := io.ReadAll(io.LimitReader(file, 33))
	if err != nil || !setupCodePattern.Match(raw) {
		return "", fmt.Errorf("invalid setup code")
	}
	return string(raw), nil
}
