package catalog

import (
	"context"
	"database/sql"
	"time"
)

const (
	maxCachedProviderEntries = 128
	maxCachedProviderBody    = 128 << 10
	providerStaleGrace       = 24 * time.Hour
)

// ResponseCache stores a bounded set of successful catalogue responses in SQLite.
type ResponseCache struct {
	db *sql.DB
}

func NewResponseCache(db *sql.DB) *ResponseCache {
	return &ResponseCache{db: db}
}

func (c *ResponseCache) get(ctx context.Context, provider, key string, now time.Time) []byte {
	if c == nil || c.db == nil {
		return nil
	}
	var body []byte
	if err := c.db.QueryRowContext(ctx, `SELECT body FROM catalog_response_cache
		WHERE provider = ? AND request_key = ? AND expires_at > ?`, provider, key, now.UnixMilli()).Scan(&body); err != nil {
		return nil
	}
	return body
}

// stale returns an expired response only within the fixed grace period.
func (c *ResponseCache) stale(ctx context.Context, provider, key string, now time.Time) []byte {
	if c == nil || c.db == nil {
		return nil
	}
	var body []byte
	if err := c.db.QueryRowContext(ctx, `SELECT body FROM catalog_response_cache
		WHERE provider = ? AND request_key = ? AND expires_at <= ? AND expires_at > ?`,
		provider, key, now.UnixMilli(), now.Add(-providerStaleGrace).UnixMilli()).Scan(&body); err != nil {
		return nil
	}
	return body
}

func (c *ResponseCache) put(ctx context.Context, provider, key string, body []byte, now time.Time, ttl time.Duration) {
	if c == nil || c.db == nil || len(body) > maxCachedProviderBody || len(key) > 2048 {
		return
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM catalog_response_cache WHERE provider = ? AND expires_at <= ?`, provider, now.Add(-providerStaleGrace).UnixMilli()); err != nil {
		return
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO catalog_response_cache (provider, request_key, body, stored_at, expires_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT (provider, request_key) DO UPDATE SET
		body=excluded.body, stored_at=excluded.stored_at, expires_at=excluded.expires_at`,
		provider, key, body, now.UnixNano(), now.Add(ttl).UnixMilli()); err != nil {
		return
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM catalog_response_cache WHERE provider = ? AND request_key IN (
		SELECT request_key FROM catalog_response_cache WHERE provider = ?
		ORDER BY stored_at DESC, request_key DESC LIMIT -1 OFFSET ?
	)`, provider, provider, maxCachedProviderEntries); err != nil {
		return
	}
	_ = tx.Commit()
}
