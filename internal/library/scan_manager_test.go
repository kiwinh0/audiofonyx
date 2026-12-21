package library

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/settings"
)

func TestScanManagerPersistsStatusAcrossRestart(t *testing.T) {
	ctx := context.Background()
	store, dirs := openTestDB(t)
	root := t.TempDir()
	if _, err := dirs.Set(ctx, []Directory{{Path: root, Kind: DirectoryMusic}}); err != nil {
		t.Fatalf("Set directories: %v", err)
	}
	path := filepath.Join(root, "one.mp3")
	writeTestFile(t, path, "audio")
	scanner := NewScanner(store.db, fakeInspector{metadata: map[string]AudioMetadata{
		path: {Title: "One", Artist: "Artist", Album: "Album", DurationMs: 1000, Codec: "mp3"},
	}})
	manager := NewScanManager(ctx, scanner, dirs)
	if _, err := manager.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if manager.Status().State == ScanStateDone {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	final := manager.Status()
	if final.State != ScanStateDone || final.Found != 1 {
		t.Fatalf("final status = %+v", final)
	}
	restored := NewScanManager(ctx, scanner, dirs).Status()
	if restored.State != ScanStateDone || restored.Found != 1 || restored.Added != 1 {
		t.Fatalf("restored status = %+v", restored)
	}
}

func TestScanManagerMarksInterruptedRunAfterRestart(t *testing.T) {
	ctx := context.Background()
	store, dirs := openTestDB(t)
	started := time.Now().UTC().Add(-time.Minute)
	data, err := json.Marshal(ScanStatus{State: ScanStateRunning, StartedAt: &started})
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.New(store.db).Set(ctx, scanStatusSetting, string(data)); err != nil {
		t.Fatal(err)
	}
	got := NewScanManager(ctx, NewScanner(store.db, fakeInspector{}), dirs).Status()
	if got.State != ScanStateFailed || got.Error == "" || got.FinishedAt == nil {
		t.Fatalf("interrupted status after restart = %+v", got)
	}
}
