package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

// bundle is a release archive whose binary only reports a version.
func bundle(t *testing.T, version string) []byte {
	t.Helper()
	script := []byte("#!/bin/sh\necho 'Audiofonyx " + version + " (test)'\n")
	var out bytes.Buffer
	zipped := gzip.NewWriter(&out)
	archive := tar.NewWriter(zipped)
	if err := archive.WriteHeader(&tar.Header{Name: "audiofonyx", Mode: 0o755, Size: int64(len(script)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Write(script); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(archive.Close(), zipped.Close()); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func selfInstalling(t *testing.T, reported string) (s *Service, executable, data string, restarts *int) {
	t.Helper()
	const tag = "v0.2.0"
	s = publishedPayload(t, "v0.1.0", bundle(t, reported), tag)
	data = t.TempDir()
	db, err := database.Open(t.Context(), filepath.Join(data, "audiofonyx.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	executable = filepath.Join(t.TempDir(), "audiofonyx")
	if err := os.WriteFile(executable, []byte("running"), 0o755); err != nil {
		t.Fatal(err)
	}
	restarts = new(int)
	s.WithSelfInstall(executable, db.DB, func() { *restarts++ })
	if out, err := s.Stage(t.Context()); err != nil || out.ApplyReadiness != readinessSame {
		t.Fatalf("stage = %+v, %v", out, err)
	}
	return s, executable, data, restarts
}

func TestSelfInstallReplacesTheBinaryAndKeepsCopies(t *testing.T) {
	s, executable, data, restarts := selfInstalling(t, "v0.2.0")
	for _, stamp := range []string{"20200101-000000", "20210101-000000", "20220101-000000"} {
		if err := os.WriteFile(filepath.Join(data, "audiofonyx.db"+copySuffix+stamp), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := s.ScheduleApply(t.Context(), "v0.2.0")
	if err != nil || out.QueuedVersion != "v0.2.0" || *restarts != 1 {
		t.Fatalf("install = %+v, %v, restarts %d", out, err, *restarts)
	}
	if now, _ := os.ReadFile(executable); !strings.Contains(string(now), "v0.2.0") {
		t.Fatalf("binary = %q", now)
	}
	if old, _ := os.ReadFile(executable + ".old"); string(old) != "running" {
		t.Fatalf("kept binary = %q", old)
	}
	copies, _ := filepath.Glob(filepath.Join(data, "audiofonyx.db"+copySuffix+"*"))
	if len(copies) != databaseCopies || strings.Contains(copies[0], "20200101") {
		t.Fatalf("copies = %v", copies)
	}
	if _, err := s.ScheduleApply(t.Context(), "v0.2.0"); !errors.Is(err, ErrApplyAlreadyQueued) {
		t.Fatalf("second request = %v", err)
	}
}

func TestSelfInstallSaysWhatItIsDoing(t *testing.T) {
	s, _, _, _ := selfInstalling(t, "v0.2.0")
	if out := s.Status(); !out.CanInstall || out.Step != "" {
		t.Fatalf("before = %+v", out)
	}
	var steps []string
	archive := filepath.Join(s.dataDir, "updates", "v0.2.0", s.assetName)
	if err := s.self.install(t.Context(), archive, "v0.2.0", func(step string) { steps = append(steps, step) }); err != nil {
		t.Fatal(err)
	}
	if strings.Join(steps, " ") != stepCheck+" "+stepInstall {
		t.Fatalf("steps = %v", steps)
	}
}

func TestSelfInstallStopsWithoutACopyOfTheDatabase(t *testing.T) {
	s, executable, _, restarts := selfInstalling(t, "v0.2.0")
	if err := s.self.db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScheduleApply(t.Context(), "v0.2.0"); !errors.Is(err, ErrInstall) || !errors.Is(err, ErrBackup) || *restarts != 0 {
		t.Fatalf("install = %v, restarts %d", err, *restarts)
	}
	if now, _ := os.ReadFile(executable); string(now) != "running" {
		t.Fatalf("binary = %q", now)
	}
	if step := s.Status().Step; step != "" {
		t.Fatalf("step left behind = %q", step)
	}
}

func TestSelfInstallLeavesEverythingWhenTheBinaryIsWrong(t *testing.T) {
	s, executable, data, restarts := selfInstalling(t, "v0.1.0")
	if _, err := s.ScheduleApply(t.Context(), "v0.2.0"); !errors.Is(err, ErrInstall) || !errors.Is(err, ErrUnusable) || *restarts != 0 {
		t.Fatalf("install = %v, restarts %d", err, *restarts)
	}
	if now, _ := os.ReadFile(executable); string(now) != "running" {
		t.Fatalf("binary = %q", now)
	}
	left, _ := filepath.Glob(executable + ".*")
	copies, _ := filepath.Glob(filepath.Join(data, "*"+copySuffix+"*"))
	if len(left)+len(copies) != 0 {
		t.Fatalf("left behind: %v %v", left, copies)
	}
}
