package subsonic

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrDeviceCredentialNotFound = errors.New("OpenSubsonic device credential not found")
	ErrDeviceCredentialLimit    = errors.New("OpenSubsonic device credential limit reached")
)

type DeviceCredential struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *CredentialStore) Available() bool { return s != nil && s.db != nil && s.keyring != nil }

func (s *CredentialStore) WithAccountDB(db *sql.DB) *CredentialStore {
	s.db = db
	return s
}

func (s *CredentialStore) CreateDevice(ctx context.Context, userID, label string) (DeviceCredential, string, error) {
	label = strings.TrimSpace(label)
	if userID == "" || label == "" || utf8.RuneCountInString(label) > 100 {
		return DeviceCredential{}, "", ErrInvalidCredentials
	}
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return DeviceCredential{}, "", err
	}
	var passwordBytes [32]byte
	if _, err := rand.Read(passwordBytes[:]); err != nil {
		return DeviceCredential{}, "", err
	}
	id := hex.EncodeToString(idBytes[:])
	password := hex.EncodeToString(passwordBytes[:])
	result := DeviceCredential{ID: id, Username: "afx-" + id, Label: label, CreatedAt: time.Now().UTC()}
	legacy, err := s.Status(ctx)
	if err != nil {
		return DeviceCredential{}, "", err
	}
	if result.Username == legacy.Username {
		return DeviceCredential{}, "", ErrInvalidCredentials
	}
	encrypted, err := s.keyring.Encrypt(password)
	if err != nil {
		return DeviceCredential{}, "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DeviceCredential{}, "", err
	}
	defer func() { _ = tx.Rollback() }()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM subsonic_device_credentials WHERE user_id = ?`, userID).Scan(&count); err != nil {
		return DeviceCredential{}, "", err
	}
	if count >= 16 {
		return DeviceCredential{}, "", ErrDeviceCredentialLimit
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO subsonic_device_credentials (id,user_id,username,label,encrypted_password,created_at)
		VALUES (?,?,?,?,?,?)`, id, userID, result.Username, label, encrypted, result.CreatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return DeviceCredential{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return DeviceCredential{}, "", err
	}
	return result, password, nil
}

func (s *CredentialStore) ListDevices(ctx context.Context, userID string) ([]DeviceCredential, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id,username,label,created_at FROM subsonic_device_credentials WHERE user_id = ?
		ORDER BY created_at DESC,id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []DeviceCredential{}
	for rows.Next() {
		var d DeviceCredential
		var created string
		if err := rows.Scan(&d.ID, &d.Username, &d.Label, &created); err != nil {
			return nil, err
		}
		if d.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (s *CredentialStore) DeleteDevice(ctx context.Context, userID, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `DELETE FROM subsonic_device_credentials WHERE user_id = ? AND id = ?`, userID, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrDeviceCredentialNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_playback WHERE user_id = ? AND device_id = ?`, userID, "subsonic-"+id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *CredentialStore) getAccountCredential(ctx context.Context, username string) (Credentials, bool, error) {
	var creds Credentials
	if s.db == nil {
		return creds, false, nil
	}
	var encrypted string
	err := s.db.QueryRowContext(ctx, `
		SELECT id,user_id,username,encrypted_password FROM subsonic_device_credentials WHERE username = ?`, username).
		Scan(&creds.DeviceID, &creds.UserID, &creds.Username, &encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return Credentials{}, false, nil
	}
	if err != nil {
		return Credentials{}, false, err
	}
	creds.Password, err = s.keyring.Decrypt(encrypted)
	if err != nil {
		return Credentials{}, false, err
	}
	return creds, true, nil
}

func (s *CredentialStore) lookup(ctx context.Context, username string) (Credentials, bool, error) {
	creds, ok, err := s.getAccountCredential(ctx, username)
	if ok || err != nil {
		return creds, ok, err
	}
	return s.Get(ctx)
}
