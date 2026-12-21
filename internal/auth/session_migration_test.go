package auth

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func TestUpgradeBrowserSessionsFromV20PreservesLoginAndAddsOpaqueIDs(t *testing.T) {
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "existing.sqlite")
	old, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	old.SetMaxOpenConns(1)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := old.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("fixture SQL: %v", err)
		}
	}
	exec(`PRAGMA foreign_keys=ON; CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE,applied_at TEXT NOT NULL) STRICT`)
	for i := 1; i <= 20; i++ {
		files, err := filepath.Glob(fmt.Sprintf("../database/migrations/%04d_*.sql", i))
		if err != nil || len(files) != 1 {
			t.Fatalf("prior SQL %d: %v %v", i, files, err)
		}
		body, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		exec(string(body))
		exec(`INSERT INTO schema_migrations VALUES(?,?,?)`, i, filepath.Base(files[0]), "2026-01-01T00:00:00Z")
	}
	prior := NewStore(old)
	user, err := prior.CreateUser(ctx, "fixture-admin", "fixture-strong-password", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	rawTokens := []string{"fixture-previous-browser-one", "fixture-previous-browser-two"}
	for _, raw := range rawTokens {
		exec(`INSERT INTO sessions(token_hash,user_id,created_at,expires_at) VALUES (?,?,?,?)`, hashToken(raw), user.ID, nowText(), time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano))
	}
	if err = old.Close(); err != nil {
		t.Fatal(err)
	}
	upgraded, err := database.Open(ctx, file)
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	var version int
	if err = upgraded.QueryRowContext(ctx, "SELECT version FROM schema_migrations WHERE version=21").Scan(&version); err != nil || version != 21 {
		t.Fatalf("v21 migration not applied: %d %v", version, err)
	}
	store := NewStore(upgraded.DB)
	for _, raw := range rawTokens {
		got, err := store.UserBySession(ctx, raw)
		if err != nil || got.ID != user.ID {
			t.Fatalf("legacy login changed: %+v %v", got, err)
		}
	}
	sessions, err := store.Sessions(ctx, user.ID, rawTokens[0])
	if err != nil || len(sessions) != 2 || sessions[0].ID == sessions[1].ID || sessions[0].Current == sessions[1].Current {
		t.Fatalf("sessions invalid: %+v %v", sessions, err)
	}
	for _, entry := range sessions {
		for _, raw := range rawTokens {
			if entry.ID == "" || entry.ID == raw || entry.ID == hashToken(raw) {
				t.Fatal("the public ID must be independent of credentials")
			}
		}
	}
	again, err := store.Sessions(ctx, user.ID, rawTokens[0])
	if err != nil || len(again) != 2 || again[0].ID != sessions[0].ID || again[1].ID != sessions[1].ID {
		t.Fatal("IDs changed between reads")
	}
}
