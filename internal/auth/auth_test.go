package auth

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiwinho/audiofonyx/internal/database"
)

func authTestStore(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewStore(db.DB)
}

func TestUsersPasswordsAndLastAdmin(t *testing.T) {
	store := authTestStore(t)
	ctx := context.Background()
	if ok, err := store.HasUsers(ctx); err != nil || ok {
		t.Fatalf("empty HasUsers = %v, %v", ok, err)
	}
	admin, err := store.CreateUser(ctx, "Admin", "correct-horse", RoleAdmin)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if admin.Username != "Admin" || admin.Role != RoleAdmin || admin.ID == "" {
		t.Fatalf("admin = %+v", admin)
	}
	var stored string
	if err := store.db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, admin.ID).Scan(&stored); err != nil {
		t.Fatalf("read hash: %v", err)
	}
	if strings.Contains(stored, "correct-horse") || !strings.HasPrefix(stored, "pbkdf2-sha256$") {
		t.Fatalf("password stored insecurely: %q", stored)
	}
	if _, err := store.CreateUser(ctx, "admin", "other-password", RoleListener); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("duplicate username error = %v", err)
	}
	if _, err := store.CreateUser(ctx, "x", "short", RoleListener); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("short password error = %v", err)
	}
	listed, err := store.Authenticate(ctx, "admin", "correct-horse")
	if err != nil || listed.ID != admin.ID {
		t.Fatalf("Authenticate = %+v, %v", listed, err)
	}
	if _, err := store.Authenticate(ctx, "admin", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}
	if _, err := store.Authenticate(ctx, "missing", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("missing user error = %v", err)
	}
	if err := store.DeleteUser(ctx, admin.ID); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("delete last admin error = %v", err)
	}
	listener, err := store.CreateUser(ctx, "listener", "listen-password", RoleListener)
	if err != nil {
		t.Fatalf("create listener: %v", err)
	}
	if err := store.DeleteUser(ctx, listener.ID); err != nil {
		t.Fatalf("delete listener: %v", err)
	}
	secondAdmin, err := store.CreateUser(ctx, "admin2", "another-password", RoleAdmin)
	if err != nil {
		t.Fatalf("create second admin: %v", err)
	}
	if err := store.DeleteUser(ctx, admin.ID); err != nil {
		t.Fatalf("delete admin with peer: %v", err)
	}
	users, err := store.Users(ctx)
	if err != nil || len(users) != 1 || users[0].ID != secondAdmin.ID {
		t.Fatalf("Users after delete = %+v, %v", users, err)
	}
}

func TestTOTPEnableAndAuthenticate(t *testing.T) {
	store := authTestStore(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, "Admin", "correct-horse", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetTOTPSecret(ctx, user.ID, secret); err != nil {
		t.Fatal(err)
	}
	code, err := TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnableTOTP(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AuthenticateWithTOTP(ctx, "Admin", "correct-horse", ""); !errors.Is(err, ErrTOTPRequired) {
		t.Fatalf("missing totp error = %v", err)
	}
	if _, err := store.AuthenticateWithTOTP(ctx, "Admin", "correct-horse", code); err != nil {
		t.Fatalf("valid totp rejected: %v", err)
	}
	if _, err := store.AuthenticateWithTOTP(ctx, "Admin", "correct-horse", "000000"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong totp error = %v", err)
	}
}

func TestSessionsAndAPITokens(t *testing.T) {
	store := authTestStore(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, "session-user", "session-password", RoleAdmin)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	token, err := store.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	bySession, err := store.UserBySession(ctx, token)
	if err != nil || bySession.ID != user.ID {
		t.Fatalf("UserBySession = %+v, %v", bySession, err)
	}
	if err := store.DeleteSession(ctx, token); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if _, err := store.UserBySession(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session error = %v", err)
	}
	expired, err := store.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatalf("create expiring session: %v", err)
	}
	if _, err := store.db.Exec(`UPDATE sessions SET expires_at = ? WHERE token_hash = ?`,
		time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano), hashToken(expired)); err != nil {
		t.Fatalf("expire session: %v", err)
	}
	if _, err := store.UserBySession(ctx, expired); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session error = %v", err)
	}
	if cleaned, err := store.CleanupExpiredSessions(ctx); err != nil || cleaned != 1 {
		t.Fatalf("cleanup = %d, %v", cleaned, err)
	}

	raw, issued, err := store.CreateAPIToken(ctx, user.ID, "laptop")
	if err != nil {
		t.Fatalf("CreateAPIToken: %v", err)
	}
	if !strings.HasPrefix(raw, "afx_") || issued.ID == "" || issued.Label != "laptop" {
		t.Fatalf("issued token = %q %+v", raw, issued)
	}
	if byToken, err := store.UserByAPIToken(ctx, raw); err != nil || byToken.ID != user.ID {
		t.Fatalf("UserByAPIToken = %+v, %v", byToken, err)
	}
	tokens, err := store.Tokens(ctx, user.ID)
	if err != nil || len(tokens) != 1 || tokens[0].LastUsedAt == nil {
		t.Fatalf("Tokens = %+v, %v", tokens, err)
	}
	// A recent use is not written again; an older one is brought up to date.
	for _, test := range []struct {
		age     time.Duration
		updated bool
	}{{tokenUseResolution / 2, false}, {2 * tokenUseResolution, true}} {
		before := time.Now().Add(-test.age).UTC()
		if _, err := store.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE id = ?`,
			before.Format(time.RFC3339Nano), issued.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := store.UserByAPIToken(ctx, raw); err != nil {
			t.Fatal(err)
		}
		tokens, err := store.Tokens(ctx, user.ID)
		if err != nil || !tokens[0].LastUsedAt.Equal(before) != test.updated {
			t.Fatalf("used %v ago: last use = %v err=%v, want updated %v", test.age, tokens[0].LastUsedAt, err, test.updated)
		}
	}
	if err := store.DeleteAPIToken(ctx, user.ID, issued.ID); err != nil {
		t.Fatalf("DeleteAPIToken: %v", err)
	}
	if _, err := store.UserByAPIToken(ctx, raw); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted token error = %v", err)
	}
	if err := store.DeleteAPIToken(ctx, user.ID, issued.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete again error = %v", err)
	}
}

func TestChangePasswordInvalidatesOldSessions(t *testing.T) {
	store := authTestStore(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, "password-user", "old-password", RoleAdmin)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	oldSession, err := store.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if err := store.ChangePassword(ctx, user.ID, "wrong-password", "new-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong current password error = %v", err)
	}
	if err := store.ChangePassword(ctx, user.ID, "old-password", "new-password"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, err := store.UserBySession(ctx, oldSession); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old session after password change error = %v", err)
	}
	if _, err := store.Authenticate(ctx, "password-user", "old-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password error = %v", err)
	}
	if _, err := store.Authenticate(ctx, "password-user", "new-password"); err != nil {
		t.Fatalf("new password authentication: %v", err)
	}
}
