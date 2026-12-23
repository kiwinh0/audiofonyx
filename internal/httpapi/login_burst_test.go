package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

// Guesses sent at once must not get more tries than guesses sent one by one,
// nor undo the block that the fifth mistake starts.
func TestParallelGuessesStayWithinTheLimit(t *testing.T) {
	const password = "fixture-password-123"
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	if _, err := opts.Auth.CreateUser(t.Context(), "owner", password, auth.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	login := func(password string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			strings.NewReader(`{"username":"owner","password":"`+password+`"}`))
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec.Code
	}

	const guesses = 24
	codes := make([]int, guesses)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for i := range guesses {
		wait.Go(func() {
			<-start
			codes[i] = login("wrong-password")
		})
	}
	close(start)
	wait.Wait()

	checked := 0
	for _, code := range codes {
		switch code {
		case http.StatusUnauthorized:
			checked++
		case http.StatusTooManyRequests:
		default:
			t.Fatalf("unexpected answer %d", code)
		}
	}
	if checked > 5 {
		t.Errorf("%d passwords were checked, want 5 at most", checked)
	}
	// The scheduler may have let fewer than five through at once.
	for range 5 - checked {
		login("wrong-password")
	}
	if code := login(password); code != http.StatusTooManyRequests {
		t.Fatalf("after the burst = %d, want 429", code)
	}
}

// Someone who has the password right and is then asked for the code has not
// made a mistake, however often it happens.
func TestMissingOneTimeCodeIsNotAMistake(t *testing.T) {
	const password = "fixture-password-123"
	opts, db := testOptions(t)
	opts.Auth = auth.NewStore(db.DB)
	user, err := opts.Auth.CreateUser(t.Context(), "owner", password, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(opts.Auth.SetTOTPSecret(t.Context(), user.ID, secret), opts.Auth.EnableTOTP(t.Context(), user.ID)); err != nil {
		t.Fatal(err)
	}
	handler := New(opts)
	for i := range 7 {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			strings.NewReader(`{"username":"owner","password":"`+password+`"}`))
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "totp_required") {
			t.Fatalf("try %d = %d %s", i, rec.Code, rec.Body)
		}
	}
}
