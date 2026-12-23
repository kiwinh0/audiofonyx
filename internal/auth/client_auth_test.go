package auth

import (
	"context"
	"errors"
	"testing"
)

func TestAuthenticateClientForgetsAPasswordThatStopsBeingTheStoredOne(t *testing.T) {
	store := authTestStore(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, "listener", "first-password-1", RoleListener)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	for range 2 {
		got, err := store.AuthenticateClient(ctx, "LISTENER", "first-password-1")
		if err != nil || got.ID != user.ID || got.Username != "listener" {
			t.Fatalf("AuthenticateClient = %+v, %v", got, err)
		}
	}
	for _, attempt := range [][2]string{{"listener", "wrong-password-1"}, {"nobody", "first-password-1"}} {
		if _, err := store.AuthenticateClient(ctx, attempt[0], attempt[1]); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("%v: err = %v", attempt, err)
		}
	}
	if err := store.ChangePassword(ctx, user.ID, "first-password-1", "second-password-2"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, err := store.AuthenticateClient(ctx, "listener", "first-password-1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password after change: err = %v", err)
	}
	if _, err := store.AuthenticateClient(ctx, "listener", "second-password-2"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	// Turning on two-factor sign-in must also end the remembered match.
	if _, err := store.db.ExecContext(ctx, `UPDATE users SET totp_enabled = 1 WHERE id = ?`, user.ID); err != nil {
		t.Fatalf("enable totp: %v", err)
	}
	if _, err := store.AuthenticateClient(ctx, "listener", "second-password-2"); !errors.Is(err, ErrTOTPRequired) {
		t.Fatalf("two-factor account: err = %v", err)
	}
	if err := store.DeleteUser(ctx, user.ID); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if _, err := store.AuthenticateClient(ctx, "listener", "second-password-2"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("deleted account: err = %v", err)
	}
}
