package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBrowserSessionsAndRevokeOthers(t *testing.T) {
	store := authTestStore(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, "session-user", "session-password", RoleListener)
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	current, err := store.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatalf("CreateSession current: %v", err)
	}
	other, err := store.CreateSession(ctx, user.ID, time.Hour)
	if err != nil {
		t.Fatalf("CreateSession other: %v", err)
	}
	if _, err := store.CreateSession(ctx, user.ID, -time.Minute); err != nil {
		t.Fatalf("CreateSession expired: %v", err)
	}
	sessions, err := store.Sessions(ctx, user.ID, current)
	if err != nil || len(sessions) != 2 {
		t.Fatalf("Sessions = %+v err=%v", sessions, err)
	}
	currentCount := 0
	for _, session := range sessions {
		if session.Current {
			currentCount++
		}
	}
	if currentCount != 1 {
		t.Fatalf("current session markers = %d", currentCount)
	}
	if _, err := store.RevokeOtherSessions(ctx, user.ID, ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("empty current token error = %v", err)
	}
	revoked, err := store.RevokeOtherSessions(ctx, user.ID, current)
	if err != nil || revoked != 1 {
		t.Fatalf("RevokeOtherSessions = %d err=%v", revoked, err)
	}
	if _, err := store.UserBySession(ctx, current); err != nil {
		t.Fatalf("current session after revoke: %v", err)
	}
	if _, err := store.UserBySession(ctx, other); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other session after revoke error = %v", err)
	}
	remaining, err := store.Sessions(ctx, user.ID, current)
	if err != nil || len(remaining) != 1 || !remaining[0].Current {
		t.Fatalf("remaining sessions = %+v err=%v", remaining, err)
	}
}
