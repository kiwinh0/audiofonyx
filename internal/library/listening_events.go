package library

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	ErrInvalidListenEvent = errors.New("invalid listening event")
	ErrListenThreshold    = errors.New("listening threshold not reached")
	ErrListenConflict     = errors.New("listening event ID already used")
	uuidV4                = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

type QualifiedListen struct {
	EventID    string    `json:"event_id"`
	TrackID    string    `json:"track_id"`
	PlayedMS   int64     `json:"played_ms"`
	OccurredAt time.Time `json:"occurred_at"`
}

// RecordQualifiedListen atomically appends a first-party listen and a replay
// receipt. The same account can safely retry the same event, even after clear.
func (s *Store) RecordQualifiedListen(ctx context.Context, userID string, event QualifiedListen, now time.Time) (bool, error) {
	event.EventID = strings.ToLower(event.EventID)
	if userID == "" || !uuidV4.MatchString(event.EventID) || event.TrackID == "" || len(event.TrackID) > 255 ||
		event.PlayedMS <= 0 || event.PlayedMS > (7*24*time.Hour).Milliseconds() || event.OccurredAt.IsZero() {
		return false, ErrInvalidListenEvent
	}
	stamp := event.OccurredAt.UTC().Format(time.RFC3339Nano)
	// Quoted string fields and a decimal integer produce an unambiguous digest
	// of the normalized tuple without retaining separate listening metadata.
	digest := sha256.Sum256(fmt.Appendf(nil, "listen-v1:%q:%q:%q:%q:%d", userID, event.EventID, event.TrackID, stamp, event.PlayedMS))
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin listen event: %w", err)
	}
	defer tx.Rollback()

	var recordedDigest []byte
	err = tx.QueryRowContext(ctx, `
		SELECT payload_digest FROM qualified_listen_events WHERE user_id = ? AND event_id = ?`,
		userID, event.EventID).Scan(&recordedDigest)
	if err == nil {
		if !bytes.Equal(recordedDigest, digest[:]) {
			return false, ErrListenConflict
		}
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("read listen receipt: %w", err)
	}
	if event.OccurredAt.Before(now.Add(-90*24*time.Hour)) || event.OccurredAt.After(now.Add(5*time.Minute)) {
		return false, ErrInvalidListenEvent
	}

	var durationMS int64
	err = tx.QueryRowContext(ctx, `SELECT duration_ms FROM tracks WHERE id = ? AND missing_at IS NULL`, event.TrackID).Scan(&durationMS)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("find listen duration: %w", err)
	}
	threshold := int64(30_000)
	if durationMS > 0 {
		threshold = min(threshold, durationMS/2+durationMS%2)
	}
	if event.PlayedMS < threshold {
		return false, ErrListenThreshold
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO qualified_listen_events (user_id,event_id,payload_digest) VALUES (?,?,?)`,
		userID, event.EventID, digest[:]); err != nil {
		return false, fmt.Errorf("write listen receipt: %w", err)
	}
	owner := NativeFavoriteOwner(userID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO listen_history (track_id,played_at,submission,owner_scope,owner_id) VALUES (?,?,1,?,?)`,
		event.TrackID, stamp, owner.scope, owner.id); err != nil {
		return false, fmt.Errorf("record qualified listen: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit listen event: %w", err)
	}
	return true, nil
}
