package passkeys

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/kiwinho/audiofonyx/internal/auth"
)

const maxCredentials = 20

var ErrNotFound = errors.New("passkeys: credential not found")
var ErrCredentialLimit = errors.New("passkeys: credential limit reached")

type Store struct {
	db   *sql.DB
	rpID string
}

func NewStore(db *sql.DB, rpID string) *Store { return &Store{db: db, rpID: rpID} }

type User struct {
	Account     auth.User
	Handle      []byte
	Credentials []webauthn.Credential
}

func (u User) WebAuthnID() []byte                         { return u.Handle }
func (u User) WebAuthnName() string                       { return u.Account.Username }
func (u User) WebAuthnDisplayName() string                { return u.Account.Username }
func (u User) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }

type Entry struct {
	ID       string     `json:"id"`
	Label    string     `json:"label"`
	Created  time.Time  `json:"created_at"`
	LastUsed *time.Time `json:"last_used_at,omitempty"`
}

func (s *Store) EnrollmentUser(ctx context.Context, account auth.User) (User, error) {
	var handle []byte
	err := s.db.QueryRowContext(ctx, `SELECT user_handle FROM passkey_users WHERE rp_id=? AND user_id=?`, s.rpID, account.ID).Scan(&handle)
	if errors.Is(err, sql.ErrNoRows) {
		p := make([]byte, 64)
		if _, err := rand.Read(p); err != nil {
			return User{}, err
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO passkey_users(rp_id,user_id,user_handle) VALUES(?,?,?) ON CONFLICT(rp_id,user_id) DO NOTHING`, s.rpID, account.ID, p); err != nil {
			return User{}, err
		}
		err = s.db.QueryRowContext(ctx, `SELECT user_handle FROM passkey_users WHERE rp_id=? AND user_id=?`, s.rpID, account.ID).Scan(&handle)
	}
	if err != nil {
		return User{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT credential_json FROM passkey_credentials WHERE rp_id=? AND user_id=?`, s.rpID, account.ID)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	u := User{Account: account, Handle: handle}
	for rows.Next() {
		var payload []byte
		var c webauthn.Credential
		if err := rows.Scan(&payload); err != nil {
			return User{}, err
		}
		if err := json.Unmarshal(payload, &c); err != nil {
			return User{}, err
		}
		u.Credentials = append(u.Credentials, c)
	}
	return u, rows.Err()
}

func (s *Store) Discover(ctx context.Context, accounts *auth.Store, id, handle []byte) (User, error) {
	var userID string
	var payload []byte
	err := s.db.QueryRowContext(ctx, `SELECT c.user_id,c.credential_json FROM passkey_credentials c
 JOIN passkey_users u USING(rp_id,user_id) WHERE c.rp_id=? AND c.credential_id=? AND u.user_handle=?`, s.rpID, id, handle).Scan(&userID, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	account, err := accounts.User(ctx, userID)
	if err != nil {
		return User{}, err
	}
	var c webauthn.Credential
	if err := json.Unmarshal(payload, &c); err != nil {
		return User{}, err
	}
	return User{Account: account, Handle: handle, Credentials: []webauthn.Credential{c}}, nil
}

func (s *Store) Add(ctx context.Context, userID, label string, c *webauthn.Credential) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	r, err := s.db.ExecContext(ctx, `INSERT INTO passkey_credentials(rp_id,user_id,credential_id,label,credential_json,created_unix)
 SELECT ?,?,?,?,?,? WHERE (SELECT COUNT(*) FROM passkey_credentials WHERE rp_id=? AND user_id=?) < ?`,
		s.rpID, userID, c.ID, label, data, time.Now().Unix(), s.rpID, userID, maxCredentials)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrCredentialLimit
	}
	return nil
}

// RecordLogin only updates an existing, owned credential and will not restore a revoked key.
func (s *Store) RecordLogin(ctx context.Context, userID string, c *webauthn.Credential) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	r, err := s.db.ExecContext(ctx, `UPDATE passkey_credentials SET credential_json=?,last_used_unix=? WHERE rp_id=? AND user_id=? AND credential_id=?`,
		data, time.Now().Unix(), s.rpID, userID, c.ID)
	return requireRow(r, err)
}

func (s *Store) List(ctx context.Context, userID string) ([]Entry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT credential_id,label,created_unix,last_used_unix FROM passkey_credentials WHERE rp_id=? AND user_id=? ORDER BY created_unix,credential_id`, s.rpID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Entry, 0)
	for rows.Next() {
		var key []byte
		var v Entry
		var created int64
		var used sql.NullInt64
		if err := rows.Scan(&key, &v.Label, &created, &used); err != nil {
			return nil, err
		}
		v.ID = base64.RawURLEncoding.EncodeToString(key)
		v.Created = time.Unix(created, 0).UTC()
		if used.Valid {
			t := time.Unix(used.Int64, 0).UTC()
			v.LastUsed = &t
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (s *Store) Remove(ctx context.Context, userID, encodedID string) error {
	id, err := base64.RawURLEncoding.Strict().DecodeString(encodedID)
	if err != nil || len(id) == 0 {
		return ErrNotFound
	}
	r, err := s.db.ExecContext(ctx, `DELETE FROM passkey_credentials WHERE rp_id=? AND user_id=? AND credential_id=?`, s.rpID, userID, id)
	return requireRow(r, err)
}

func requireRow(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
