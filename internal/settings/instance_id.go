package settings

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"time"
)

const instanceIDKey = "server.instance_id"

var instanceIDPattern = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

// InstanceID identifies an installation's state lineage, not its network
// location. The value survives backup/restore and is shared by deliberate
// copies of the same database. It is not a credential.
func (s *Store) InstanceID(ctx context.Context) (string, error) {
	if value, ok, err := s.Get(ctx, instanceIDKey); err != nil {
		return "", err
	} else if ok {
		return checkedInstanceID(value)
	}
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", fmt.Errorf("generate server instance ID: %w", err)
	}
	bytes[6] = bytes[6]&0x0f | 0x40
	bytes[8] = bytes[8]&0x3f | 0x80
	value := fmt.Sprintf("%x-%x-%x-%x-%x", bytes[:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:])
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO NOTHING`, instanceIDKey, value, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return "", fmt.Errorf("persist server instance ID: %w", err)
	}
	// A concurrently started process may have inserted the identity first.
	value, _, err := s.Get(ctx, instanceIDKey)
	if err != nil {
		return "", err
	}
	return checkedInstanceID(value)
}

func checkedInstanceID(id string) (string, error) {
	if !instanceIDPattern.MatchString(id) {
		return "", fmt.Errorf("stored server instance ID is invalid")
	}
	return id, nil
}
