package updater

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func migrationFixture(s *Service, target, prefix string) {
	s.WithMigrationIdentity(26, strings.Repeat("a", 64))
	s.inspectMigration = func(context.Context, string, string, Asset, int, string, bool) (verifiedIdentity, error) {
		return verifiedIdentity{digest: target, prefix: prefix}, nil
	}
}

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
	migrationFixture(s, strings.Repeat("a", 64), "")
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
	migrationFixture(s, strings.Repeat("b", 64), strings.Repeat("a", 64))
	if result, err := s.ScheduleApply(t.Context(), staged.Version); !errors.Is(err, ErrMigrationRequired) || result.ApplyReadiness != readinessRequired {
		t.Fatalf("legacy readiness: %+v %v", result, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("mismatch queued an update")
	}
	s.WithSchemaMigration(true)
	migrationFixture(s, strings.Repeat("a", 64), "")
	if _, err := s.ScheduleMigration(t.Context(), staged.Version); !errors.Is(err, ErrMigrationNotRequired) {
		t.Fatalf("unnecessary migration: %v", err)
	}
	migrationFixture(s, strings.Repeat("b", 64), strings.Repeat("a", 64))

	if !s.Status().CanMigrate {
		t.Fatal("managed supervisor did not advertise migration capability")
	}
	if result, err := s.ScheduleApply(t.Context(), staged.Version); !errors.Is(err, ErrMigrationRequired) || result.ApplyReadiness != readinessMigration {
		t.Fatalf("migration needs explicit path: %+v %v", result, err)
	}
	migrationFixture(s, strings.Repeat("b", 64), strings.Repeat("c", 64))
	if _, err := s.ScheduleMigration(t.Context(), staged.Version); !errors.Is(err, ErrMigrationHistory) {
		t.Fatalf("rewritten prefix: %v", err)
	}
	migrationFixture(s, strings.Repeat("b", 64), strings.Repeat("a", 64))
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
