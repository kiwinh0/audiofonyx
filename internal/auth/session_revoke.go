package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrCurrentSession = errors.New("auth: use logout for the current browser session")

// RevokeBrowserSession removes only a different session belonging to the current
// browser account. Missing and already-closed sessions are successful no-ops.
func (s *Store) RevokeBrowserSession(ctx context.Context, userID, currentRawToken, targetID string) error {
	if currentRawToken == "" {
		return ErrInvalidCredentials
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var currentID string
	now := nowText()
	err = tx.QueryRowContext(ctx, `SELECT public_id FROM sessions WHERE token_hash=? AND user_id=? AND expires_at>?`, hashToken(currentRawToken), userID, now).Scan(&currentID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return fmt.Errorf("check current browser session: %w", err)
	}
	if currentID == targetID {
		return ErrCurrentSession
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id=? AND public_id=? AND expires_at>?`, userID, targetID, now); err != nil {
		return fmt.Errorf("revoke browser session: %w", err)
	}
	return tx.Commit()
}
