package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSetupCodeRequiresPrivateToken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, setupCodeFile)
	code := strings.Repeat("Ab_-", 8)
	if _, err := loadSetupCode(dir); err == nil {
		t.Fatal("missing setup code accepted")
	}
	if err := os.WriteFile(path, []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := loadSetupCode(dir); err != nil || got != code {
		t.Fatalf("setup code not loaded: %v", err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSetupCode(dir); err == nil {
		t.Fatal("public setup code accepted")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("!", 32)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSetupCode(dir); err == nil {
		t.Fatal("invalid code accepted")
	}
}
