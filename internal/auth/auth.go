// Package auth owns first-party users, browser sessions and personal API
// tokens. Passwords are PBKDF2-HMAC-SHA256; tokens are stored as SHA-256 hashes.
package auth

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	RoleAdmin    = "admin"
	RoleListener = "listener"

	SessionTTL         = 30 * 24 * time.Hour
	passwordIterations = 210000
)

var (
	ErrNotFound           = errors.New("auth: not found")
	ErrInvalidInput       = errors.New("auth: invalid input")
	ErrAlreadyExists      = errors.New("auth: already exists")
	ErrLastAdmin          = errors.New("auth: cannot delete the last admin")
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrTOTPRequired       = errors.New("auth: totp required")
)

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Role        string    `json:"role"`
	TOTPEnabled bool      `json:"totp_enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

const (
	TokenScopeLegacy = "legacy"
	TokenScopeMedia  = "media"
)

type APIToken struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	Scope      string     `json:"scope"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// BrowserSession is the safe view of a session; the token hash is never
// exposed.
type BrowserSession struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"`
}

// Store is the auth persistence layer.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// HasUsers is false only for a fresh loopback-only installation that still
// needs the first admin account.
func (s *Store) HasUsers(ctx context.Context) (bool, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&count); err != nil {
		return false, fmt.Errorf("count users: %w", err)
	}
	return count > 0, nil
}

func validateUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	length := utf8.RuneCountInString(username)
	if length < 2 || length > 64 || strings.ContainsAny(username, " \t\r\n:") {
		return "", fmt.Errorf("%w: username must be 2-64 characters without spaces", ErrInvalidInput)
	}
	return username, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 512 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	return nil
}

func validRole(role string) bool {
	return role == RoleAdmin || role == RoleListener
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, 32)
	if err != nil {
		return "", err
	}
	return "pbkdf2-sha256$" + strconv.Itoa(passwordIterations) + "$" +
		base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(key), nil
}

func verifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 10000 || iterations > 10_000_000 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(expected))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(key, expected) == 1
}

// CreateUser hashes the password and inserts a user.
func (s *Store) CreateUser(ctx context.Context, username, password, role string) (User, error) {
	username, err := validateUsername(username)
	if err != nil {
		return User{}, err
	}
	if err := validatePassword(password); err != nil {
		return User{}, err
	}
	if !validRole(role) {
		return User{}, fmt.Errorf("%w: role must be admin or listener", ErrInvalidInput)
	}
	var existing string
	err = s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ? COLLATE NOCASE`, username).Scan(&existing)
	if err == nil {
		return User{}, ErrAlreadyExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("look up username: %w", err)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := randomID("usr_")
	if err != nil {
		return User{}, err
	}
	created := nowText()
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO users (id, username, password_hash, role, created_at)
		VALUES (?, ?, ?, ?, ?)`, id, username, hash, role, created); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return User{}, ErrAlreadyExists
		}
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return s.User(ctx, id)
}

func (s *Store) User(ctx context.Context, id string) (User, error) {
	user, err := scanUser(s.db.QueryRowContext(ctx, `
		SELECT id, username, role, created_at, totp_enabled FROM users WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, username, role, created_at, totp_enabled FROM users ORDER BY username COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (s *Store) DeleteUser(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var role string
	if err := tx.QueryRowContext(ctx, `SELECT role FROM users WHERE id = ?`, id).Scan(&role); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return fmt.Errorf("look up user: %w", err)
	}
	if role == RoleAdmin {
		var admins int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE role = ?`, RoleAdmin).Scan(&admins); err != nil {
			return err
		}
		if admins <= 1 {
			return ErrLastAdmin
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return tx.Commit()
}

// Authenticate validates username/password and returns the user.
func (s *Store) Authenticate(ctx context.Context, username, password string) (User, error) {
	user, _, _, err := s.authenticate(ctx, username, password)
	return user, err
}

// AuthenticateWithTOTP validates the password and, when the account has TOTP
// enabled, also requires a valid code.
func (s *Store) AuthenticateWithTOTP(ctx context.Context, username, password, totpCode string) (User, error) {
	user, secret, enabled, err := s.authenticate(ctx, username, password)
	if err != nil {
		return User{}, err
	}
	if !enabled {
		return user, nil
	}
	if strings.TrimSpace(totpCode) == "" {
		return User{}, ErrTOTPRequired
	}
	if !VerifyTOTP(secret, totpCode, time.Now()) {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *Store) authenticate(ctx context.Context, username, password string) (User, string, bool, error) {
	username = strings.TrimSpace(username)
	var id, hash, role, created, totpSecret string
	var totpEnabled bool
	err := s.db.QueryRowContext(ctx, `
		SELECT id, password_hash, role, created_at, totp_secret, totp_enabled FROM users WHERE username = ? COLLATE NOCASE`,
		username).Scan(&id, &hash, &role, &created, &totpSecret, &totpEnabled)
	if err != nil {
		// Verify a dummy hash so a missing username takes the same work as a
		// wrong password.
		verifyPassword("pbkdf2-sha256$210000$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", password)
		if !errors.Is(err, sql.ErrNoRows) {
			return User{}, "", false, fmt.Errorf("read user credentials: %w", err)
		}
		return User{}, "", false, ErrInvalidCredentials
	}
	if !verifyPassword(hash, password) {
		return User{}, "", false, ErrInvalidCredentials
	}
	parsed, _ := time.Parse(time.RFC3339Nano, created)
	return User{ID: id, Username: username, Role: role, TOTPEnabled: totpEnabled, CreatedAt: parsed}, totpSecret, totpEnabled, nil
}

// ChangePassword verifies the current password, stores the new one and
// invalidates every existing session for the user. The handler creates a fresh
// session for the browser that made the change.
func (s *Store) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ?`, userID).Scan(&hash); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	if !verifyPassword(hash, currentPassword) {
		return ErrInvalidCredentials
	}
	newHash, err := hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, newHash, userID); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("invalidate sessions: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password change: %w", err)
	}
	return nil
}

// TOTPState returns the stored secret and enabled flag for a user.
func (s *Store) TOTPState(ctx context.Context, userID string) (string, bool, error) {
	var secret string
	var enabled bool
	if err := s.db.QueryRowContext(ctx, `
		SELECT totp_secret, totp_enabled FROM users WHERE id = ?`, userID).
		Scan(&secret, &enabled); errors.Is(err, sql.ErrNoRows) {
		return "", false, ErrNotFound
	} else if err != nil {
		return "", false, fmt.Errorf("read totp state: %w", err)
	}
	return secret, enabled, nil
}

// SetTOTPSecret stores a new secret and disables TOTP until it is confirmed.
func (s *Store) SetTOTPSecret(ctx context.Context, userID, secret string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE users SET totp_secret = ?, totp_enabled = 0
		WHERE id = ? AND totp_enabled = 0`, secret, userID)
	if err != nil {
		return fmt.Errorf("store totp secret: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("store totp secret: %w", err)
	} else if affected == 0 {
		return ErrInvalidInput
	}
	return nil
}

// EnableTOTP confirms a pending secret.
func (s *Store) EnableTOTP(ctx context.Context, userID string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE users SET totp_enabled = 1 WHERE id = ? AND totp_secret <> ''`, userID)
	if err != nil {
		return fmt.Errorf("enable totp: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("enable totp: %w", err)
	} else if affected == 0 {
		return ErrInvalidInput
	}
	return nil
}

// DisableTOTP clears the secret and disables TOTP.
func (s *Store) DisableTOTP(ctx context.Context, userID string) error {
	if _, err := s.db.ExecContext(ctx, `
		UPDATE users SET totp_secret = '', totp_enabled = 0 WHERE id = ?`, userID); err != nil {
		return fmt.Errorf("disable totp: %w", err)
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, userID string, ttl time.Duration) (string, error) {
	raw, err := randomToken(32)
	if err != nil {
		return "", err
	}
	id, err := randomID("ses_")
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, created_at, expires_at, public_id) VALUES (?, ?, ?, ?, ?)`,
		hashToken(raw), userID, now.Format(time.RFC3339Nano), now.Add(ttl).Format(time.RFC3339Nano), id)
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return raw, nil
}

func (s *Store) UserBySession(ctx context.Context, rawToken string) (User, error) {
	if strings.TrimSpace(rawToken) == "" {
		return User{}, ErrNotFound
	}
	user, err := scanUser(s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.role, u.created_at, u.totp_enabled
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`, hashToken(rawToken), nowText()))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("session lookup: %w", err)
	}
	return user, nil
}

func (s *Store) DeleteSession(ctx context.Context, rawToken string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hashToken(rawToken))
	return err
}

func (s *Store) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, nowText())
	if err != nil {
		return 0, fmt.Errorf("cleanup sessions: %w", err)
	}
	n, _ := result.RowsAffected()
	return n, nil
}

func (s *Store) Sessions(ctx context.Context, userID, currentRawToken string) ([]BrowserSession, error) {
	currentHash := ""
	if strings.TrimSpace(currentRawToken) != "" {
		currentHash = hashToken(currentRawToken)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT public_id, token_hash, created_at, expires_at FROM sessions
		WHERE user_id = ? AND expires_at > ?
		ORDER BY created_at DESC`, userID, nowText())
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()
	sessions := []BrowserSession{}
	for rows.Next() {
		var id, tokenHash, created, expires string
		if err := rows.Scan(&id, &tokenHash, &created, &expires); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		session := BrowserSession{ID: id, Current: currentHash != "" && tokenHash == currentHash}
		session.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		session.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
		sessions = append(sessions, session)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}
	return sessions, nil
}

func (s *Store) RevokeOtherSessions(ctx context.Context, userID, currentRawToken string) (int64, error) {
	if strings.TrimSpace(currentRawToken) == "" {
		return 0, fmt.Errorf("%w: current session token is required", ErrInvalidInput)
	}
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE user_id = ? AND token_hash <> ? AND expires_at > ?`,
		userID, hashToken(currentRawToken), nowText(),
	)
	if err != nil {
		return 0, fmt.Errorf("revoke other sessions: %w", err)
	}
	revoked, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count revoked sessions: %w", err)
	}
	return revoked, nil
}

func (s *Store) CreateAPIToken(ctx context.Context, userID, label string) (string, APIToken, error) {
	return s.createAPIToken(ctx, userID, label, TokenScopeLegacy, nil)
}

func (s *Store) CreateMediaToken(ctx context.Context, userID, label string, lifetimeDays int) (string, APIToken, error) {
	if lifetimeDays < 1 || lifetimeDays > 365 || strings.TrimSpace(label) == "" {
		return "", APIToken{}, ErrInvalidInput
	}
	expiry := time.Now().UTC().AddDate(0, 0, lifetimeDays)
	return s.createAPIToken(ctx, userID, label, TokenScopeMedia, &expiry)
}

func (s *Store) createAPIToken(ctx context.Context, userID, label, scope string, expiry *time.Time) (string, APIToken, error) {
	if _, err := s.User(ctx, userID); err != nil {
		return "", APIToken{}, err
	}
	label = strings.TrimSpace(label)
	if utf8.RuneCountInString(label) > 100 {
		label = string([]rune(label)[:100])
	}
	raw, err := randomToken(24)
	if err != nil {
		return "", APIToken{}, err
	}
	token := "afx_" + hex.EncodeToString([]byte(raw))
	id, err := randomID("tok_")
	if err != nil {
		return "", APIToken{}, err
	}
	now := time.Now().UTC()
	var expires sql.NullString
	if expiry != nil {
		expires = sql.NullString{String: expiry.Format(time.RFC3339Nano), Valid: true}
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO api_tokens (id, user_id, label, token_hash, created_at, scope, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, userID, label, hashToken(token), now.Format(time.RFC3339Nano), scope, expires); err != nil {
		return "", APIToken{}, fmt.Errorf("create API token: %w", err)
	}
	return token, APIToken{ID: id, Label: label, Scope: scope, CreatedAt: now, ExpiresAt: expiry}, nil
}

func (s *Store) UserByAPIToken(ctx context.Context, token string) (User, error) {
	user, _, err := s.UserAndScopeByAPIToken(ctx, token)
	return user, err
}

// RevokeMediaToken deletes the token of a device that signs out. Tokens of
// other scopes are revoked only from the account.
func (s *Store) RevokeMediaToken(ctx context.Context, token string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE token_hash=? AND scope=?`, hashToken(token), TokenScopeMedia); err != nil {
		return fmt.Errorf("revoke device token: %w", err)
	}
	return nil
}

// tokenUseResolution is how precise the last use of a token is. Clients send
// the token with every cover and stream, and each update is a database write.
const tokenUseResolution = 5 * time.Minute

func (s *Store) UserAndScopeByAPIToken(ctx context.Context, token string) (User, string, error) {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 256 {
		return User{}, "", ErrNotFound
	}
	var user User
	var created, scope string
	var expires, lastUsed sql.NullString
	hashed := hashToken(token)
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id,u.username,u.role,u.created_at,u.totp_enabled,t.scope,t.expires_at,t.last_used_at
		FROM api_tokens t JOIN users u ON u.id=t.user_id
		WHERE t.token_hash=?`, hashed).
		Scan(&user.ID, &user.Username, &user.Role, &created, &user.TOTPEnabled, &scope, &expires, &lastUsed)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, "", ErrNotFound
	}
	if err != nil {
		return User{}, "", fmt.Errorf("API token lookup: %w", err)
	}
	if scope != TokenScopeLegacy && scope != TokenScopeMedia || scope == TokenScopeMedia && !expires.Valid {
		return User{}, "", ErrNotFound
	}
	if expires.Valid {
		expiry, err := time.Parse(time.RFC3339Nano, expires.String)
		if err != nil || !expiry.After(time.Now()) {
			return User{}, "", ErrNotFound
		}
	}
	user.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if last, err := time.Parse(time.RFC3339Nano, lastUsed.String); err != nil || time.Since(last) >= tokenUseResolution {
		_, _ = s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE token_hash = ?`, nowText(), hashed)
	}
	return user, scope, nil
}

func (s *Store) Tokens(ctx context.Context, userID string) ([]APIToken, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, label, created_at, last_used_at, scope, expires_at FROM api_tokens
		WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list API tokens: %w", err)
	}
	defer rows.Close()
	tokens := []APIToken{}
	for rows.Next() {
		var token APIToken
		var created string
		var last, expires sql.NullString
		if err := rows.Scan(&token.ID, &token.Label, &created, &last, &token.Scope, &expires); err != nil {
			return nil, err
		}
		token.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		if last.Valid {
			parsed, _ := time.Parse(time.RFC3339Nano, last.String)
			token.LastUsedAt = &parsed
		}
		if expires.Valid {
			parsed, err := time.Parse(time.RFC3339Nano, expires.String)
			if err != nil {
				return nil, err
			}
			token.ExpiresAt = &parsed
		}
		tokens = append(tokens, token)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tokens, nil
}

func (s *Store) DeleteAPIToken(ctx context.Context, userID, tokenID string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE id = ? AND user_id = ?`, tokenID, userID)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func scanUser(row interface{ Scan(dest ...any) error }) (User, error) {
	var user User
	var created string
	if err := row.Scan(&user.ID, &user.Username, &user.Role, &created, &user.TOTPEnabled); err != nil {
		return User{}, err
	}
	user.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return user, nil
}

func randomToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func nowText() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
