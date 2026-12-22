package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testKey(t *testing.T) (public ed25519.PublicKey, private, installer []byte) {
	t.Helper()
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	spki, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	private = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spki})
	return public, private, fmt.Appendf(nil, "x = 1\nOFFICIAL_PUBLIC_KEY_PEM = b\"\"\"%s\"\"\"\n", publicPEM)
}

func testBundles(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	var sums strings.Builder
	for _, name := range bundleNames {
		data := []byte("contents of " + name)
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(data), name)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(sums.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSignWritesAManifestTheTrustedKeyVerifies(t *testing.T) {
	public, private, installer := testKey(t)
	for version, channel := range map[string]string{"v1.2.3-beta.4": "beta", "v1.2.3": "stable"} {
		dir := testBundles(t)
		if err := sign(dir, version, private, installer); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, manifestName))
		if err != nil {
			t.Fatal(err)
		}
		signature, err := os.ReadFile(filepath.Join(dir, manifestName+".sig"))
		if err != nil {
			t.Fatal(err)
		}
		if !ed25519.Verify(public, raw, signature) {
			t.Errorf("%s: the signature does not verify", version)
		}
		var got manifest
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.Schema != 1 || got.Version != version || got.Channel != channel || len(got.Assets) != 2 {
			t.Errorf("%s: manifest %+v", version, got)
		}
	}
}

func TestSignRefuses(t *testing.T) {
	_, private, installer := testKey(t)
	_, other, _ := testKey(t)
	untouched := func(string) error { return nil }
	for name, test := range map[string]struct {
		version string
		key     []byte
		change  func(dir string) error
		want    string
	}{
		"another key": {"v1.2.3", other, untouched, "not the one install.sh trusts"},
		"no key":      {"v1.2.3", nil, untouched, "is missing"},
		"padded beta": {"v1.2.3-beta.04", private, untouched, "not a release version"},
		"candidate":   {"v1.2.3-rc.1", private, untouched, "not a release version"},
		"changed bundle": {"v1.2.3", private, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, bundleNames[0]), []byte("x"), 0o644)
		}, "do not match"},
		"missing bundle": {"v1.2.3", private, func(dir string) error {
			return os.Remove(filepath.Join(dir, bundleNames[1]))
		}, "no such file"},
		"empty bundle": {"v1.2.3", private, func(dir string) error {
			return os.Truncate(filepath.Join(dir, bundleNames[0]), 0)
		}, "0 bytes"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := testBundles(t)
			if err := test.change(dir); err != nil {
				t.Fatal(err)
			}
			err := sign(dir, test.version, test.key, installer)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
			if _, err := os.Stat(filepath.Join(dir, manifestName)); err == nil {
				t.Error("a manifest was written")
			}
		})
	}
}

func TestInstallerKeyIsReadable(t *testing.T) {
	installer, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := trustedKey(installer); err != nil {
		t.Fatal(err)
	}
}
