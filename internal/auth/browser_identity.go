package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// BrowserSessionID binds an operation to an active browser session, not an API token.
func (s *Store) BrowserSessionID(ctx context.Context, userID, rawToken string) (string, error) {
	var id string
	if rawToken == "" {
		return "", ErrNotFound
	}
	err := s.db.QueryRowContext(ctx, `SELECT public_id FROM sessions WHERE user_id=? AND token_hash=? AND julianday(expires_at)>julianday(?)`,
		userID, hashToken(rawToken), time.Now().UTC().Format(time.RFC3339Nano)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}
