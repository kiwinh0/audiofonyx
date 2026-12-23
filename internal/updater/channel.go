package updater

import (
	"context"

	"github.com/kiwinho/audiofonyx/internal/settings"
)

const betasSetting = "updates.betas"

const (
	channelBeta   = "beta"
	channelStable = "stable"
)

// releaseChannel returns the channel a canonical tag belongs to, or "".
func releaseChannel(tag string) string {
	switch {
	case betaTag.MatchString(tag):
		return channelBeta
	case stableTag.MatchString(tag):
		return channelStable
	}
	return ""
}

// WithStableApply records whether the installed launcher can apply a stable.
// A launcher from beta 5 or earlier drops such a request, and only the system
// installer replaces a launcher.
func (s *Service) WithStableApply(enabled bool) *Service {
	s.stableApply = enabled && s.managedApply
	return s
}

func (s *Service) launcherAccepts(tag string) bool {
	return releaseChannel(tag) == channelBeta || s.stableApply
}

// UseSettings loads whether betas are offered. The first start keeps the channel
// of the installed version, and saves it so that taking a stable later does not
// turn betas off for someone who was testing them.
func (s *Service) UseSettings(ctx context.Context, store *settings.Store) error {
	value, saved, err := store.Get(ctx, betasSetting)
	if err != nil {
		return err
	}
	s.settings = store
	if saved {
		s.betas.Store(value == "true")
		return nil
	}
	if releaseChannel(s.current) == "" {
		return nil
	}
	return s.SetBetas(ctx, s.betas.Load())
}

// SetBetas chooses whether betas are offered next to stables.
func (s *Service) SetBetas(ctx context.Context, enabled bool) error {
	if s.settings != nil {
		value := "false"
		if enabled {
			value = "true"
		}
		if err := s.settings.Set(ctx, betasSetting, value); err != nil {
			return err
		}
	}
	s.betas.Store(enabled)
	// What was checked with the other choice says nothing about this one.
	s.checked.Store(nil)
	return nil
}
