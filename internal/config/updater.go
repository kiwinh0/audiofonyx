package config

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
)

func (c Config) UpdateKey() (ed25519.PublicKey, error) {
	if c.UpdateMode != "" && c.UpdateMode != "notice" && c.UpdateMode != "native" {
		return nil, errors.New("AUDIOFONYX_UPDATE_MODE must be notice or native")
	}
	if c.UpdatePublicKey == "" {
		return nil, nil
	}
	key, err := hex.DecodeString(c.UpdatePublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("AUDIOFONYX_UPDATE_PUBLIC_KEY must contain a 32-byte Ed25519 public key in hexadecimal")
	}
	return ed25519.PublicKey(key), nil
}
