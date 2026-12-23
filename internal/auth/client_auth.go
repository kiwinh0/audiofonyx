package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type verifiedPassword struct {
	hash string
	key  [32]byte
	mac  []byte
}

// AuthenticateClient checks the account password of a media client that sends
// it with every request and cannot ask for a second factor. An account with
// two-factor sign-in is refused with ErrTOTPRequired once its password matches.
//
// Deriving the key on each request would stall such a client, so a match is
// remembered in memory as a keyed digest. It only counts while the stored hash
// is the one that was checked, so a new password ends it at once, and the
// account is read every time.
func (s *Store) AuthenticateClient(ctx context.Context, username, password string) (User, error) {
	username = strings.TrimSpace(username)
	var user User
	var hash string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, password_hash, role, totp_enabled FROM users WHERE username = ? COLLATE NOCASE`,
		username).Scan(&user.ID, &user.Username, &hash, &user.Role, &user.TOTPEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		// The same work as a wrong password.
		_, _, _, err = s.authenticate(ctx, username, password)
		if err == nil {
			err = ErrInvalidCredentials
		}
		return User{}, err
	}
	if err != nil {
		return User{}, fmt.Errorf("read user credentials: %w", err)
	}
	if !s.passwordMatches(user.ID, hash, password) {
		return User{}, ErrInvalidCredentials
	}
	if user.TOTPEnabled {
		return User{}, ErrTOTPRequired
	}
	return user, nil
}

func (s *Store) passwordMatches(userID, hash, password string) bool {
	digest := func(key [32]byte) []byte {
		mac := hmac.New(sha256.New, key[:])
		mac.Write([]byte(password))
		return mac.Sum(nil)
	}
	s.verifiedMu.Lock()
	seen, ok := s.verified[userID]
	s.verifiedMu.Unlock()
	if ok && seen.hash == hash && hmac.Equal(seen.mac, digest(seen.key)) {
		return true
	}
	if !verifyPassword(hash, password) {
		return false
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return true // Matched; only the shortcut is lost.
	}
	s.verifiedMu.Lock()
	defer s.verifiedMu.Unlock()
	if s.verified == nil {
		s.verified = map[string]verifiedPassword{}
	}
	s.verified[userID] = verifiedPassword{hash: hash, key: key, mac: digest(key)}
	return true
}
