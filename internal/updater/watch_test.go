package updater

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestWatchFindsANewVersionWithoutBeingAsked(t *testing.T) {
	s, _ := fixture(t, false, false)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		online := s.client.Transport
		var down atomic.Bool
		down.Store(true)
		s.client.Transport = roundtrip(func(r *http.Request) (*http.Response, error) {
			if down.Load() {
				return nil, io.ErrUnexpectedEOF
			}
			return online.RoundTrip(r)
		})
		go s.Watch(ctx, slog.New(slog.DiscardHandler))

		time.Sleep(firstCheck + time.Second)
		synctest.Wait()
		if got := s.Available(); got != "" {
			t.Fatalf("offered %q after a failed check", got)
		}
		if s.Report().CheckedAt != nil {
			t.Fatal("a failed check counts as made")
		}
		down.Store(false)
		time.Sleep(checkEvery)
		synctest.Wait()
		found := s.Available()
		if found == "" || s.Report().Version != found || s.Report().URL == "" || s.Report().CheckedAt == nil {
			t.Fatalf("available %q, status %+v", found, s.Report())
		}
		// An outage does not withdraw what is already known.
		down.Store(true)
		time.Sleep(checkEvery)
		synctest.Wait()
		if s.Available() != found {
			t.Fatal("a failed check withdrew the version")
		}
	})
}

func TestRefreshIfStaleLooksAgainOnlyWhenOld(t *testing.T) {
	s, _ := fixture(t, false, false)
	synctest.Test(t, func(t *testing.T) {
		online := s.client.Transport
		var requests atomic.Int32
		s.client.Transport = roundtrip(func(r *http.Request) (*http.Response, error) {
			requests.Add(1)
			return online.RoundTrip(r)
		})
		s.RefreshIfStale(5*time.Minute, time.Second)
		synctest.Wait()
		if s.Available() == "" {
			t.Fatal("the first page did not find the version")
		}
		first := requests.Load()
		time.Sleep(4 * time.Minute)
		s.RefreshIfStale(5*time.Minute, time.Second)
		synctest.Wait()
		if requests.Load() != first {
			t.Fatal("looked again too soon")
		}
		time.Sleep(2 * time.Minute)
		s.RefreshIfStale(5*time.Minute, time.Second)
		synctest.Wait()
		if requests.Load() == first {
			t.Fatal("did not look again")
		}
	})
}

func TestAvailableFollowsTheChannelAndTheReleases(t *testing.T) {
	s, _ := fixture(t, false, false)
	if _, err := s.Check(t.Context()); err != nil || s.Available() == "" {
		t.Fatalf("available %q: %v", s.Available(), err)
	}
	if err := s.SetBetas(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	if s.Available() != "" || s.Report().Version != "" || s.Report().CheckedAt != nil {
		t.Fatal("a beta is still offered with betas off")
	}
	// With betas off there is nothing newer, which also forgets the beta.
	if _, err := s.Check(t.Context()); err != ErrNotNew {
		t.Fatalf("check: %v", err)
	}
	if err := s.SetBetas(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	if s.Available() != "" {
		t.Fatal("a version that is gone is still offered")
	}
}
