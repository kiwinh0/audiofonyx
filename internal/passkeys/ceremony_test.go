package passkeys

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/kiwinho/audiofonyx/internal/config"
)

func TestDiscoverableOptions(t *testing.T) {
	disabled, err := New(config.Passkeys{})
	if disabled != nil || err != nil {
		t.Fatalf("disabled: %v %v", disabled, err)
	}
	library, err := New(config.Passkeys{RPID: "localhost", Origin: "http://localhost:8787"})
	if err != nil {
		t.Fatal(err)
	}
	o, c, err := library.BeginDiscoverableLogin(webauthn.WithLoginOrigin("http://localhost:8787"), webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		t.Fatal(err)
	}
	if o.Response.RelyingPartyID != "localhost" || c.Origin != "http://localhost:8787" || c.UserVerification != protocol.VerificationRequired || c.Challenge == "" || !c.Expires.After(time.Now()) {
		t.Fatalf("unexpected ceremony options: %#v", o.Response)
	}
}

func TestCeremonyMustMatchSessionAndStageAndCanOnlyBeConsumedOnce(t *testing.T) {
	var s Ceremonies
	id, err := s.Put(Ceremony{Stage: Register, Binding: "profile-session", Data: webauthn.SessionData{Expires: time.Now().Add(time.Minute)}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Take(id, Login, "profile-session"); err != ErrCeremonyUnavailable {
		t.Fatalf("different stage: %v", err)
	}
	if _, err = s.Take(id, Register, "another-session"); err != ErrCeremonyUnavailable {
		t.Fatalf("different session: %v", err)
	}
	var success atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Go(func() {
			if _, err := s.Take(id, Register, "profile-session"); err == nil {
				success.Add(1)
			}
		})
	}
	wg.Wait()
	if success.Load() != 1 {
		t.Fatalf("successes: %d", success.Load())
	}
	expired, err := s.Put(Ceremony{Stage: Login, Data: webauthn.SessionData{Expires: time.Now().Add(-time.Minute)}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Take(expired, Login, ""); err != ErrCeremonyUnavailable {
		t.Fatalf("expiry: %v", err)
	}
}
