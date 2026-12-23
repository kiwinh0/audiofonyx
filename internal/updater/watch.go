package updater

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	firstCheck = 10 * time.Second
	checkEvery = time.Hour
)

// offer is a newer version whose signature was verified.
type offer struct{ tag, notes string }

func (s *Service) noteCheck() {
	now := time.Now().UTC()
	s.checked.Store(&now)
}

// offered leaves out a beta found before betas were turned off.
func (s *Service) offered() *offer {
	found := s.found.Load()
	if found == nil || (releaseChannel(found.tag) == channelBeta && !s.betas.Load()) {
		return nil
	}
	return found
}

// Available returns the newer version that the last check found, or "".
func (s *Service) Available() string {
	if found := s.offered(); found != nil {
		return found.tag
	}
	return ""
}

// Watch looks for a new version shortly after the start and then every hour, so
// that administrators are told without asking. It installs nothing.
func (s *Service) Watch(ctx context.Context, logger *slog.Logger) {
	if _, ok := parseVersion(s.current); !ok || !s.Status().Configured {
		return
	}
	failing := false
	timer := time.NewTimer(firstCheck)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		_, err := s.Check(ctx)
		switch {
		case err == nil, errors.Is(err, ErrNotNew):
			failing = false
		case errors.Is(err, ErrBusy), ctx.Err() != nil:
		case !failing:
			// Once per outage: a server without internet would repeat it every hour.
			failing = true
			logger.Warn("could not look for a new version", "error", err)
		}
		timer.Reset(checkEvery)
	}
}
