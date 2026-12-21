package subsonic

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kiwinho/audiofonyx/internal/secrets"
	"github.com/kiwinho/audiofonyx/internal/settings"
)

const (
	usernameKey = "subsonic.username"
	passwordKey = "subsonic.password"
)

// ErrInvalidCredentials is returned when username or password is empty.
var ErrInvalidCredentials = errors.New("username and password are required")

// CredentialStore persists the single OpenSubsonic account. The password is
// encrypted with the installation key; it never appears in API responses.
type CredentialStore struct {
	settings *settings.Store
	keyring  *secrets.Keyring
}

func NewCredentialStore(s *settings.Store, keyring *secrets.Keyring) *CredentialStore {
	return &CredentialStore{settings: s, keyring: keyring}
}

// Status is safe to return to the admin UI.
type CredentialStatus struct {
	Username    string `json:"username"`
	PasswordSet bool   `json:"password_set"`
}

type Credentials struct {
	Username string
	Password string
}

func (s *CredentialStore) Status(ctx context.Context) (CredentialStatus, error) {
	username, _, err := s.settings.Get(ctx, usernameKey)
	if err != nil {
		return CredentialStatus{}, err
	}
	_, passwordSet, err := s.settings.Get(ctx, passwordKey)
	if err != nil {
		return CredentialStatus{}, err
	}
	return CredentialStatus{Username: username, PasswordSet: passwordSet}, nil
}

// Get returns the decrypted credentials and whether both parts are stored.
func (s *CredentialStore) Get(ctx context.Context) (Credentials, bool, error) {
	username, hasUsername, err := s.settings.Get(ctx, usernameKey)
	if err != nil {
		return Credentials{}, false, err
	}
	token, hasPassword, err := s.settings.Get(ctx, passwordKey)
	if err != nil {
		return Credentials{}, false, err
	}
	if !hasUsername || !hasPassword || username == "" || token == "" {
		return Credentials{}, false, nil
	}
	password, err := s.keyring.Decrypt(token)
	if err != nil {
		return Credentials{}, false, fmt.Errorf("decrypt subsonic password: %w", err)
	}
	return Credentials{Username: username, Password: password}, true, nil
}

// Set validates and replaces both credentials.
func (s *CredentialStore) Set(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return ErrInvalidCredentials
	}
	token, err := s.keyring.Encrypt(password)
	if err != nil {
		return fmt.Errorf("encrypt subsonic password: %w", err)
	}
	if err := s.settings.Set(ctx, usernameKey, username); err != nil {
		return err
	}
	return s.settings.Set(ctx, passwordKey, token)
}
