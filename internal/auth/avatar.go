package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (s *Store) Avatar(ctx context.Context, userID string) ([]byte, error) {
	var data []byte
	err := s.db.QueryRowContext(ctx, "SELECT png FROM user_avatars WHERE user_id = ?", userID).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read avatar: %w", err)
	}
	return data, nil
}

func (s *Store) SetAvatar(ctx context.Context, userID string, png []byte) error {
	result, err := s.db.ExecContext(ctx, `
  INSERT INTO user_avatars (user_id,png) SELECT id,? FROM users WHERE id=?
  ON CONFLICT(user_id) DO UPDATE SET png=excluded.png`, png, userID)
	if err != nil {
		return fmt.Errorf("save avatar: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("save avatar affected rows: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteAvatar(ctx context.Context, userID string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM user_avatars WHERE user_id = ?", userID); err != nil {
		return fmt.Errorf("remove avatar: %w", err)
	}
	return nil
}
