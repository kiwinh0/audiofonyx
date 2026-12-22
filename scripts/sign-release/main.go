// Command sign-release writes the signed manifest of a release next to its two bundles.
//
// Usage, from the root of the repository:
//
//	RELEASE_SIGNING_KEY="$(cat key.pem)" go run ./scripts/sign-release <dir> <version>
//
// The key has to be the one install.sh trusts: a release signed with any other
// would be refused by every installation.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	manifestName = "audiofonyx-release.json"
	maxBundle    = 64 << 20
)

var (
	releaseVersion = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})(\.(0|[1-9][0-9]{0,8})){2}(-beta\.[1-9][0-9]{0,8})?$`)
	publicKeyPEM   = regexp.MustCompile(`(?s)OFFICIAL_PUBLIC_KEY_PEM = b"""(-----BEGIN PUBLIC KEY-----\n.+?-----END PUBLIC KEY-----\n)"""`)
	bundleNames    = []string{"audiofonyx-linux-amd64.tar.gz", "audiofonyx-linux-arm64.tar.gz"}
)

type bundle struct {
	SHA256 string `json:"sha256"`
	Size   int    `json:"size"`
}

type manifest struct {
	Schema  int               `json:"schema"`
	Version string            `json:"version"`
	Channel string            `json:"channel"`
	Assets  map[string]bundle `json:"assets"`
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: sign-release <dir> <version>")
		os.Exit(2)
	}
	installer, err := os.ReadFile("install.sh")
	if err == nil {
		err = sign(os.Args[1], os.Args[2], []byte(os.Getenv("RELEASE_SIGNING_KEY")), installer)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sign-release:", err)
		os.Exit(1)
	}
	fmt.Println("Signed", manifestName, "for", os.Args[2])
}

func sign(dir, version string, keyPEM, installer []byte) error {
	if !releaseVersion.MatchString(version) {
		return fmt.Errorf("%q is not a release version", version)
	}
	key, err := signingKey(keyPEM)
	if err != nil {
		return err
	}
	trusted, err := trustedKey(installer)
	if err != nil {
		return err
	}
	if !trusted.Equal(key.Public()) {
		return errors.New("the signing key is not the one install.sh trusts")
	}

	release := manifest{Schema: 1, Version: version, Channel: "stable", Assets: map[string]bundle{}}
	if strings.Contains(version, "-beta.") {
		release.Channel = "beta"
	}
	var sums strings.Builder
	for _, name := range bundleNames {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if len(data) == 0 || len(data) > maxBundle {
			return fmt.Errorf("%s has %d bytes, which installations do not accept", name, len(data))
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(data))
		release.Assets[name] = bundle{SHA256: digest, Size: len(data)}
		fmt.Fprintf(&sums, "%s  %s\n", digest, name)
	}
	built, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		return err
	}
	if !bytes.Equal(built, []byte(sums.String())) {
		return errors.New("the bundles do not match the SHA256SUMS of the build")
	}

	raw, err := json.Marshal(release)
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(filepath.Join(dir, manifestName), raw, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, manifestName+".sig"), ed25519.Sign(key, raw), 0o644)
}

func signingKey(raw []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("RELEASE_SIGNING_KEY is missing or is not a PEM key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("RELEASE_SIGNING_KEY is not a PKCS #8 key")
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("RELEASE_SIGNING_KEY is not an Ed25519 key")
	}
	return key, nil
}

func trustedKey(installer []byte) (ed25519.PublicKey, error) {
	match := publicKeyPEM.FindSubmatch(installer)
	if match == nil {
		return nil, errors.New("install.sh has no public key")
	}
	block, _ := pem.Decode(match[1])
	if block == nil {
		return nil, errors.New("the public key in install.sh is not valid")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("the public key in install.sh: %w", err)
	}
	key, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("the public key in install.sh is not Ed25519")
	}
	return key, nil
}
