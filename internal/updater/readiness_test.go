package updater

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifiedMigrationProbeRequiresMatchingArchiveBeforeExecution(t *testing.T) {
	dir := t.TempDir()
	stage := filepath.Join(dir, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	flag := filepath.Join(dir, "launched")
	before, after := strings.Repeat("a", 64), strings.Repeat("b", 64)
	binary := fmt.Sprintf("#!/bin/sh\n: > %q\ncase \"$1\" in --migration-digest) echo %s;; migration-prefix-digest) test \"$2\" = 26 && echo %s;; esac\n", flag, after, before)
	path := filepath.Join(stage, "bundle.tar.gz")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(file)
	archive := tar.NewWriter(gz)
	for _, item := range []struct {
		name, contents string
		mode           int64
	}{{"audiofonyx", binary, 0755}, {"LICENSE", "fixture", 0644}} {
		if err := archive.WriteHeader(&tar.Header{Name: item.name, Mode: item.mode, Size: int64(len(item.contents)), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write([]byte(item.contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	size := int64(len(raw))
	if _, err := probeVerifiedMigration(t.Context(), stage, filepath.Base(path), Asset{Size: size, SHA: strings.Repeat("f", 64)}, 26, before, true); err == nil {
		t.Fatal("accepted wrong archive checksum")
	}
	if _, err := os.Stat(flag); !os.IsNotExist(err) {
		t.Fatal("unverified executable ran")
	}
	identity, err := probeVerifiedMigration(t.Context(), stage, filepath.Base(path), Asset{Size: size, SHA: fmt.Sprintf("%x", sha256.Sum256(raw))}, 26, before, true)
	if err != nil || identity.digest != after || identity.prefix != before {
		t.Fatalf("%+v %v", identity, err)
	}
	if _, err := os.Stat(flag); err != nil {
		t.Fatal("expected the verified fixture to run")
	}
}
