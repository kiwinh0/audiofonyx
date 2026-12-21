package secrets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadOrCreateAndRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "nested", "secret.key")

	keyring, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat key: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("key permissions = %o, want 600", info.Mode().Perm())
	}

	token, err := keyring.Encrypt("correct horse battery staple")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if !strings.HasPrefix(token, "v1:") {
		t.Errorf("token = %q, want v1: prefix", token)
	}
	plain, err := keyring.Decrypt(token)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if plain != "correct horse battery staple" {
		t.Errorf("plaintext = %q", plain)
	}

	reloaded, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("reload key: %v", err)
	}
	if plain, err := reloaded.Decrypt(token); err != nil || plain != "correct horse battery staple" {
		t.Errorf("reloaded decrypt = %q, %v", plain, err)
	}
}

func TestDecryptRejectsTampering(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "secret.key")
	keyring, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	token, err := keyring.Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	tampered := []byte(token)
	tampered[len(tampered)-1] ^= 1

	if _, err := keyring.Decrypt(string(tampered)); err == nil {
		t.Fatal("Decrypt accepted a tampered token")
	}
	if _, err := keyring.Decrypt("not-a-token"); err == nil {
		t.Fatal("Decrypt accepted an invalid token")
	}
}

func TestLoadOrCreateRejectsWrongKeySize(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "short.key")
	if err := os.WriteFile(path, []byte("too short"), 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if _, err := LoadOrCreate(path); err == nil {
		t.Fatal("LoadOrCreate accepted a key with the wrong size")
	}
}
