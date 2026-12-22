package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestVerifyMigrationCloneRestrictsPaths(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	scratch, err := os.MkdirTemp(root, "audiofonyx-migration-")
	if err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(root, "audiofonyx.db")
	db, err := database.Open(context.Background(), active)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(active, 0o600); err != nil {
		t.Fatal(err)
	}
	cloned := filepath.Join(scratch, "candidate.db")
	var out bytes.Buffer
	if err := run([]string{"verify-migration-clone", active}, &out, &out); err == nil {
		t.Fatal("accepted the active database path")
	}
	if err := os.Symlink(active, cloned); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"verify-migration-clone", cloned}, &out, &out); err == nil {
		t.Fatal("accepted a symlink to the active database")
	}
	if err := os.Remove(cloned); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(active, cloned); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"verify-migration-clone", cloned}, &out, &out); err == nil {
		t.Fatal("accepted a hard link to the active database")
	}
	if err := os.Remove(cloned); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cloned, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"verify-migration-clone", cloned}, &out, &out); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Schema int    `json:"schema"`
		Digest string `json:"migration_sha256"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil ||
		report.Schema < 26 || len(report.Digest) != 64 {
		t.Fatalf("unexpected migration check: %+v %v", report, err)
	}
	after, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(contents, after) {
		t.Fatal("source file was changed")
	}
}
