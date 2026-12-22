package updater

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestManagedApplyQueuesExactlyOnePrivateVerifiedRequest(t *testing.T) {
	s, _ := fixture(t, false, false)
	staged, err := s.Stage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ScheduleApply(t.Context(), staged.Version); !errors.Is(err, ErrApplyUnavailable) {
		t.Fatal(err)
	}
	s.managedApply = true
	s.client = &http.Client{Transport: roundtrip(func(*http.Request) (*http.Response, error) { t.Fatal("managed apply must be offline"); return nil, nil })}
	if _, err = s.ScheduleApply(t.Context(), "./release"); !errors.Is(err, ErrInvalidApplyVersion) {
		t.Fatal(err)
	}
	out, err := s.ScheduleApply(t.Context(), staged.Version)
	if err != nil || out.QueuedVersion != staged.Version || s.Status().QueuedVersion != staged.Version {
		t.Fatalf("queued: %+v %v", out, err)
	}
	path := filepath.Join(s.dataDir, "updates", pendingApplyMarker)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		t.Fatalf("private marker: %v %v", info, err)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "{\"schema\":1,\"version\":\"v0.1.0-beta.12\"}\n" {
		t.Fatalf("marker: %q %v", content, err)
	}
	if _, err = s.ScheduleApply(t.Context(), staged.Version); !errors.Is(err, ErrApplyAlreadyQueued) {
		t.Fatal(err)
	}
	rebuilt, err := os.ReadFile(path)
	if err != nil || string(rebuilt) != string(content) {
		t.Fatal("duplicate changed pending marker")
	}
}
func TestManagedApplyRefusesNewMarkerForChangedStageAndNoticeRuntime(t *testing.T) {
	s, _ := fixture(t, false, false)
	staged, err := s.Stage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	s.managedApply = true
	path := filepath.Join(s.dataDir, "updates", staged.StagedFile)
	if err = os.WriteFile(path, []byte("synthetic release byteX"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ScheduleApply(t.Context(), staged.Version); !errors.Is(err, ErrInvalidStaging) {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(s.dataDir, "updates", pendingApplyMarker)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid stage scheduled")
	}
	s.canStage = false
	if _, err = s.ScheduleApply(t.Context(), staged.Version); !errors.Is(err, ErrApplyUnavailable) {
		t.Fatal(err)
	}
}

func TestSchemaMigrationRequestRequiresNegotiatedCapability(t *testing.T) {
	s, _ := fixture(t, false, false)
	staged, err := s.Stage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	s.managedApply = true
	path := filepath.Join(s.dataDir, "updates", pendingApplyMarker)
	if _, err := s.ScheduleMigration(t.Context(), staged.Version); !errors.Is(err, ErrApplyUnavailable) {
		t.Fatalf("unnegotiated schema update: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unnegotiated migration wrote a request")
	}
	s.WithSchemaMigration(true)
	if !s.Status().CanMigrate {
		t.Fatal("managed supervisor did not advertise migration capability")
	}
	out, err := s.ScheduleMigration(t.Context(), staged.Version)
	if err != nil || out.QueuedVersion != staged.Version {
		t.Fatalf("migration request did not queue: %+v %v", out, err)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "{\"schema\":2,\"version\":\""+staged.Version+"\"}\n" {
		t.Fatalf("wrong migration request: %q %v", content, err)
	}
	s.WithSchemaMigration(false)
	if s.Status().QueuedVersion != "" {
		t.Fatal("legacy apply advertised an incompatible request")
	}
}
