// Package secrets stores small secrets at rest encrypted with a per-install
// key file. It is deliberately narrow: one AES-GCM key, one local file.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	keySize    = 32
	prefix     = "v1:"
	additional = "audiofonyx-secret-v1"
)

// Keyring encrypts and decrypts short strings with AES-256-GCM.
type Keyring struct {
	aead cipher.AEAD
}

// LoadOrCreate reads a 32-byte key from path, creating a 0600 file with a
// random key on first use.
func LoadOrCreate(path string) (*Keyring, error) {
	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != keySize {
			return nil, fmt.Errorf("key file %s: want %d bytes, got %d", path, keySize, len(key))
		}
		return newKeyring(key)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read key file: %w", err)
	}

	key = make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create key directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		// Another process created it between our read and create; use its key.
		return LoadOrCreate(path)
	}
	if err != nil {
		return nil, fmt.Errorf("create key file: %w", err)
	}
	if _, err := file.Write(key); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("write key file: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close key file: %w", err)
	}
	return newKeyring(key)
}

func newKeyring(key []byte) (*Keyring, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}
	return &Keyring{aead: aead}, nil
}

// Encrypt returns a versioned, base64-encoded nonce+ciphertext token.
func (k *Keyring) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, k.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	sealed := k.aead.Seal(nonce, nonce, []byte(plaintext), []byte(additional))
	return prefix + base64.RawURLEncoding.EncodeToString(sealed), nil
}

// Decrypt verifies and opens a token produced by Encrypt.
func (k *Keyring) Decrypt(token string) (string, error) {
	raw, ok := strings.CutPrefix(token, prefix)
	if !ok {
		return "", errors.New("unsupported secret format")
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", fmt.Errorf("decode secret: %w", err)
	}
	nonceSize := k.aead.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("secret is too short")
	}
	plaintext, err := k.aead.Open(nil, data[:nonceSize], data[nonceSize:], []byte(additional))
	if err != nil {
		return "", errors.New("secret authentication failed")
	}
	return string(plaintext), nil
}
