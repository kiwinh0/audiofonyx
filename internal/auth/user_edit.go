package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrCannotEditSelf = errors.New("auth: cannot edit own account through admin controls")
	ErrAdminRequired  = errors.New("auth: administrator required")
)

type UserChanges struct {
	Username *string `json:"username"`
	Role     *string `json:"role"`
}

// EditOtherUser updates account details without touching credentials or ownership.
func (s *Store) EditOtherUser(ctx context.Context, actorID, targetID string, changes UserChanges) (User, error) {
	if actorID == targetID {
		return User{}, ErrCannotEditSelf
	}
	if changes.Username == nil && changes.Role == nil {
		return User{}, ErrInvalidInput
	}
	var username string
	if changes.Username != nil {
		var err error
		username, err = validateUsername(*changes.Username)
		if err != nil {
			return User{}, err
		}
	}
	if changes.Role != nil && !validRole(*changes.Role) {
		return User{}, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var actorRole string
	err = tx.QueryRowContext(ctx, "SELECT role FROM users WHERE id = ?", actorID).Scan(&actorRole)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && actorRole != RoleAdmin) {
		return User{}, ErrAdminRequired
	}
	if err != nil {
		return User{}, fmt.Errorf("read editing administrator: %w", err)
	}
	user, err := scanUser(tx.QueryRowContext(ctx, `
  SELECT id, username, role, created_at, totp_enabled FROM users WHERE id = ?`, targetID))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("read editable user: %w", err)
	}
	if changes.Username != nil && username != user.Username {
		var duplicate string
		err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ? COLLATE NOCASE AND id != ?`, username, targetID).Scan(&duplicate)
		if err == nil {
			return User{}, ErrAlreadyExists
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return User{}, fmt.Errorf("check edited username: %w", err)
		}
		user.Username = username
	}
	if changes.Role != nil && user.Role != *changes.Role {
		if user.Role == RoleAdmin {
			var admins int
			if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE role = ?", RoleAdmin).Scan(&admins); err != nil {
				return User{}, fmt.Errorf("count remaining administrators: %w", err)
			}
			if admins <= 1 {
				return User{}, ErrLastAdmin
			}
		}
		user.Role = *changes.Role
	}
	if _, err = tx.ExecContext(ctx, "UPDATE users SET username = ?, role = ? WHERE id = ?", user.Username, user.Role, targetID); err != nil {
		return User{}, fmt.Errorf("edit user: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return User{}, fmt.Errorf("commit edit user: %w", err)
	}
	return user, nil
}
