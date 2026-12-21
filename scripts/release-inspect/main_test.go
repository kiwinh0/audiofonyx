package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStrictChecksumManifest(t *testing.T) {
	s := strings.Repeat("a", 64)
	line := func(name string) string { return s + "  " + name + "\n" }
	good := line(assets[0].name) + line(assets[1].name)
	if _, err := parseSums([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for name, fixture := range map[string]string{
		"duplicate":   line(assets[0].name) + line(assets[0].name),
		"missing":     line(assets[0].name),
		"arbitrary":   line(assets[0].name) + line("../private"),
		"bad digest":  strings.Replace(good, "aaaa", "xyzq", 1),
		"extra entry": good + line("extra"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseSums([]byte(fixture)); err == nil {
				t.Fatal("invalid checksum manifest accepted")
			}
		})
	}
}

type entry struct {
	name string
	body []byte
	mode int64
	link string
}

func gzipFixture(t *testing.T, data []byte) []byte {
	t.Helper()
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

func tarFixture(t *testing.T, entries []entry) []byte {
	t.Helper()
	var raw bytes.Buffer
	w := tar.NewWriter(&raw)
	for _, e := range entries {
		h := tar.Header{Name: e.name, Mode: e.mode, ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR}
		h.Typeflag, h.Size = tar.TypeReg, int64(len(e.body))
		if e.link != "" {
			h.Typeflag, h.Linkname, h.Size = tar.TypeSymlink, e.link, 0
		}
		if err := w.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func TestRejectsUnexpectedArchivePathsTypesAndEntries(t *testing.T) {
	bin := entry{"audiofonyx", []byte("fixture, never executed"), 0o755, ""}
	license := entry{"LICENSE", []byte("license fixture"), 0o644, ""}
	for name, entries := range map[string][]entry{
		"traversal":  {{name: "../outside", body: bin.body, mode: 0o755}, license},
		"symlink":    {{name: "audiofonyx", mode: 0o755, link: "../outside"}, license},
		"duplicate":  {bin, license, bin},
		"extra":      {bin, license, {name: "unrelated", body: license.body, mode: 0o644}},
		"missing":    {bin},
		"wrong mode": {{name: "audiofonyx", body: bin.body, mode: 0o777}, license},
	} {
		t.Run(name, func(t *testing.T) {
			err := inspectArchive(gzipFixture(t, tarFixture(t, entries)), assets[0])
			if err == nil || strings.Contains(err.Error(), "ELF") {
				t.Fatalf("unsafe archive should fail before ELF inspection: %v", err)
			}
		})
	}
}

func TestRejectsBrokenCompressionAndExtraData(t *testing.T) {
	raw := tarFixture(t, []entry{{"audiofonyx", []byte("binary fixture"), 0o755, ""}, {"LICENSE", []byte("license"), 0o644, ""}})
	compressed := gzipFixture(t, raw)
	tampered := bytes.Clone(compressed)
	tampered[len(tampered)-8] ^= 0xff // Corrupt the CRC, not the tar entries.
	for name, fixture := range map[string][]byte{
		"truncated tar": gzipFixture(t, raw[:len(raw)-512]),
		"surplus tar":   gzipFixture(t, append(bytes.Clone(raw), 0)),
		"extra member":  append(bytes.Clone(compressed), compressed...),
		"bad CRC":       tampered,
	} {
		t.Run(name, func(t *testing.T) {
			if err := inspectArchive(fixture, assets[0]); err == nil || strings.Contains(err.Error(), "ELF") {
				t.Fatalf("compression must fail before ELF checks: %v", err)
			}
		})
	}
}

func TestRejectsSwappedArchitectureEvenWithValidChecksum(t *testing.T) {
	const elf64Header = 64
	armStub := make([]byte, elf64Header)
	copy(armStub, []byte("\x7fELF\x02\x01\x01"))
	binary.LittleEndian.PutUint16(armStub[16:], 2)   // ET_EXEC
	binary.LittleEndian.PutUint16(armStub[18:], 183) // EM_AARCH64
	binary.LittleEndian.PutUint32(armStub[20:], 1)   // ELF current version
	binary.LittleEndian.PutUint16(armStub[52:], elf64Header)
	a := gzipFixture(t, tarFixture(t, []entry{{"audiofonyx", armStub, 0o755, ""}, {"LICENSE", []byte("license"), 0o644, ""}}))
	dir := t.TempDir()
	data := fmt.Sprintf("%x  %s\n%x  %s\n", sha256.Sum256(a), assets[0].name, sha256.Sum256(a), assets[1].name)
	for name, body := range map[string][]byte{"SHA256SUMS": []byte(data), assets[0].name: a, assets[1].name: a} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := inspectRelease(dir); err == nil || !strings.Contains(err.Error(), "no corresponde a Linux amd64") {
		t.Fatalf("ARM64 accepted as AMD64 or wrong error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, assets[0].name), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := inspectRelease(dir); err == nil || !strings.Contains(err.Error(), "no coincide con SHA256SUMS") {
		t.Fatalf("tampering did not fail before inspection: %v", err)
	}
}

func TestInspectionRejectsSymlinkBundleFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "outside-marker")
	if err := os.WriteFile(target, []byte("foreign marker"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "SHA256SUMS")); err != nil {
		t.Fatal(err)
	}
	for _, asset := range assets {
		if err := os.WriteFile(filepath.Join(dir, asset.name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := inspectRelease(dir); err == nil || !strings.Contains(err.Error(), "no es un archivo regular") {
		t.Fatalf("symlink not rejected: %v", err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "foreign marker" {
		t.Fatalf("external fixture was touched: %q, err=%v", data, err)
	}
}
