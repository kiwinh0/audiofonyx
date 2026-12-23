package acquisition

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type importCheckpoint struct {
	destination, stagedName, digest string
	provider, providerID, sourceURL string
}

func (s *Store) importCheckpoint(ctx context.Context, id string) (importCheckpoint, bool, error) {
	var cp importCheckpoint
	err := s.db.QueryRowContext(ctx, `
		SELECT destination, staged_name, digest, provider, provider_id, source_url
		FROM acquisition_imports WHERE wanted_id = ?`, id).
		Scan(&cp.destination, &cp.stagedName, &cp.digest, &cp.provider, &cp.providerID, &cp.sourceURL)
	if errors.Is(err, sql.ErrNoRows) {
		return cp, false, nil
	}
	if err != nil {
		return cp, false, fmt.Errorf("leer punto de recuperación: %w", err)
	}
	return cp, true, nil
}

func (s *Store) claimImport(ctx context.Context, id, previousState string, cp *importCheckpoint) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE wanted_tracks SET state = ?, updated_at = ?
		WHERE id = ? AND state = ?`, StateImporting, nowText(), id, previousState)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		if err != nil {
			return err
		}
		return ErrInvalidState
	}
	if cp != nil {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO acquisition_imports (wanted_id, destination, staged_name, digest, provider, provider_id, source_url)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, id, cp.destination, cp.stagedName, cp.digest,
			cp.provider, cp.providerID, cp.sourceURL); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) dropImport(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM acquisition_imports WHERE wanted_id = ?`, id)
	return err
}
