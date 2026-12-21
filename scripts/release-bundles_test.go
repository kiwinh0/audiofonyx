package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"testing"
)

func TestReleaseLauncherIsDeterministicAndUsesExactModules(t *testing.T) {
	first, err := releaseLauncher(".")
	if err != nil {
		t.Fatal(err)
	}
	second, err := releaseLauncher(".")
	if err != nil || !bytes.Equal(first, second) {
		t.Fatalf("launcher not reproducible: %v", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"__main__.py":               "native-install.py",
		"native_update_apply.py":    "native_update_apply.py",
		"native_update_snapshot.py": "native_update_snapshot.py",
	}
	if len(archive.File) != len(expected) {
		t.Fatal("unexpected launcher members")
	}
	for _, entry := range archive.File {
		path, ok := expected[entry.Name]
		if !ok || !entry.Mode().IsRegular() {
			t.Fatalf("unexpected launcher member %q", entry.Name)
		}
		delete(expected, entry.Name)
		opened, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(opened)
		if err != nil {
			t.Fatal(err)
		}
		if err := opened.Close(); err != nil {
			t.Fatal(err)
		}
		source, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(body, source) {
			t.Fatalf("launcher %q bytes differ: %v", entry.Name, err)
		}
	}
}
