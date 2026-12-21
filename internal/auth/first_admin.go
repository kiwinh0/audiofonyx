package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrSetupComplete = errors.New("auth: first-admin setup is already complete")

// SetupRequired combines the current accounts with the durable setup marker.
// It is false for upgraded installations, even after an out-of-band user removal.
func (s *Store) SetupRequired(ctx context.Context) (bool, error) {
	var required bool
	err := s.db.QueryRowContext(ctx, `SELECT completed=0 AND NOT EXISTS(SELECT 1 FROM users) FROM first_admin_setup WHERE singleton=1`).Scan(&required)
	return required, err
}

// CreateFirstAdmin creates the only bootstrap administrator and browser session in
// one transaction. Losing the response does not reopen setup; the admin can log in.
func (s *Store) CreateFirstAdmin(ctx context.Context, username, password string) (User, string, error) {
	username, err := validateUsername(username)
	if err != nil {
		return User{}, "", err
	}
	if err = validatePassword(password); err != nil {
		return User{}, "", err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return User{}, "", fmt.Errorf("hash initial password: %w", err)
	}
	userID, err := randomID("usr_")
	if err != nil {
		return User{}, "", err
	}
	raw, err := randomToken(32)
	if err != nil {
		return User{}, "", err
	}
	sessionID, err := randomID("ses_")
	if err != nil {
		return User{}, "", err
	}
	now := time.Now().UTC()
	created := now.Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `UPDATE first_admin_setup SET completed=1 WHERE singleton=1 AND completed=0 AND NOT EXISTS (SELECT 1 FROM users)`)
	if err != nil {
		return User{}, "", err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return User{}, "", err
	}
	if n != 1 {
		return User{}, "", ErrSetupComplete
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO users (id,username,password_hash,role,created_at) VALUES (?,?,?,?,?)`, userID, username, passwordHash, RoleAdmin, created); err != nil {
		return User{}, "", fmt.Errorf("create first admin: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO sessions (token_hash,user_id,created_at,expires_at,public_id) VALUES (?,?,?,?,?)`,
		hashToken(raw), userID, created, now.Add(SessionTTL).Format(time.RFC3339Nano), sessionID); err != nil {
		return User{}, "", fmt.Errorf("create first session: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return User{}, "", err
	}
	return User{ID: userID, Username: username, Role: RoleAdmin, CreatedAt: now}, raw, nil
}
