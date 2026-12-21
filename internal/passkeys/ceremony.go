package passkeys

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

var ErrCeremonyUnavailable = errors.New("passkeys: no matching ceremony")
var ErrCeremonyCapacity = errors.New("passkeys: ceremony capacity reached")

type Stage uint8

const (
	Register Stage = iota + 1
	Login
)

type Ceremony struct {
	Stage   Stage
	Binding string
	Issuer  string
	Data    webauthn.SessionData
	Label   string
}

type Ceremonies struct {
	mu    sync.Mutex
	items map[string]Ceremony
}

func (s *Ceremonies) Put(c Ceremony) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = make(map[string]Ceremony)
	}
	now := time.Now()
	issued := 0
	for k, v := range s.items {
		if !v.Data.Expires.After(now) {
			delete(s.items, k)
		} else if c.Issuer != "" && v.Issuer == c.Issuer {
			issued++
		}
	}
	if len(s.items) >= 512 || issued >= 32 {
		return "", ErrCeremonyCapacity
	}
	id := rand.Text()
	s.items[id] = c
	return id, nil
}

func (s *Ceremonies) Take(id string, stage Stage, binding string) (Ceremony, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.items[id]
	if !ok || c.Stage != stage || c.Binding != binding {
		return Ceremony{}, ErrCeremonyUnavailable
	}
	delete(s.items, id)
	if !c.Data.Expires.After(time.Now()) {
		return Ceremony{}, ErrCeremonyUnavailable
	}
	return c, nil
}

func (s *Ceremonies) Discard(id string, stage Stage, binding string) {
	_, _ = s.Take(id, stage, binding)
}
