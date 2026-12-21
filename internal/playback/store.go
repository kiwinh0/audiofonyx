// Package playback keeps the single-user, in-memory now-playing and play queue
// state shared by the first-party web player and the OpenSubsonic adapter.
package playback

import "sync"

type Store struct {
	mu         sync.Mutex
	nowPlaying string
	queue      []string
	current    string
}

func New() *Store {
	return &Store{queue: []string{}}
}

func (s *Store) SetNowPlaying(trackID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nowPlaying = trackID
}

func (s *Store) SetQueue(trackIDs []string, currentID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue = append([]string(nil), trackIDs...)
	s.current = currentID
}

// Snapshot returns a copy of the current playback state.
func (s *Store) Snapshot() (nowPlaying string, queue []string, current string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nowPlaying, append([]string(nil), s.queue...), s.current
}
