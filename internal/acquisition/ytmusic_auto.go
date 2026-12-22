package acquisition

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	ytMusicSearchBudget = 10 * time.Second
	ytMusicSearchLimit  = 6
	ytMusicResolveLimit = 2
)

var (
	errYTMusicSearchTimeout    = errors.New("se agotó el tiempo de búsqueda en YouTube Music")
	errYTMusicSearchIncomplete = errors.New("no se pudo completar la comprobación de resultados de YouTube Music")
	youtubeVideoID             = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
)

type automaticSearchProvider interface {
	SearchAutomatic(context.Context, Query) ([]Candidate, error)
}

// SearchAutomatic uses the flat page as a shortlist, never as an accepted
// match. At most two watch pages are resolved serially in the same budget.
func (p *YTMusicProvider) SearchAutomatic(ctx context.Context, query Query) ([]Candidate, error) {
	return p.searchAutomatic(ctx, query, ytMusicSearchBudget)
}

func (p *YTMusicProvider) searchAutomatic(parent context.Context, query Query, budget time.Duration) ([]Candidate, error) {
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()

	searchURL := "https://music.youtube.com/search?q=" + url.QueryEscape(searchText(query))
	entries, err := p.client.searchEntries(ctx, []string{
		"--ignore-config", "--no-warnings", "--flat-playlist", "--dump-json", "--playlist-end", strconv.Itoa(ytMusicSearchLimit), searchURL,
	})
	if err != nil {
		return nil, ytMusicSearchError(parent, ctx, errYTMusicSearchIncomplete)
	}

	ranked := ytMusicShortlist(entries, query)
	wanted := Wanted{Title: query.Title, Artist: query.Artist, DurationMs: query.DurationMs}
	verified := make([]Candidate, 0, ytMusicResolveLimit)
	matched, incomplete := false, len(ranked) > ytMusicResolveLimit
	for _, flat := range ranked[:min(len(ranked), ytMusicResolveLimit)] {
		// Treat extractor URLs as hints, not authority to fetch arbitrary
		// resources. Only the canonical watch URL for a valid video ID is used.
		watchURL := "https://music.youtube.com/watch?v=" + flat.ID
		full, err := p.client.searchEntries(ctx, []string{
			"--ignore-config", "--no-warnings", "--skip-download", "--no-playlist", "--dump-json", watchURL,
		})
		if err != nil {
			// Don't launch another watch lookup after an extractor failure
			// (which may be a provider-side refusal or rate limit).
			return nil, ytMusicSearchError(parent, ctx, errYTMusicSearchIncomplete)
		}
		if err := ctx.Err(); err != nil {
			return nil, ytMusicSearchError(parent, ctx, err)
		}
		if len(full) != 1 || full[0].ID != flat.ID || len(full[0].Entries) != 0 ||
			(full[0].Type != "" && full[0].Type != "video") {
			incomplete = true
			continue
		}
		entry := full[0]
		entry.WebpageURL = watchURL
		candidate, ok := candidateFromEntry(entry, p.Name())
		if !ok || (strings.TrimSpace(query.Artist) != "" && len(meaningfulArtistTokens(candidate.Artist)) == 0) {
			incomplete = true
			continue
		}
		verified = append(verified, candidate)
		scored := scoreCandidate(wanted, candidate)
		if scored.Accepted {
			matched = true
			if scored.Score == 100 {
				return verified, nil // No other result can outrank this result.
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, ytMusicSearchError(parent, ctx, err)
	}
	if incomplete && !matched {
		return nil, errYTMusicSearchIncomplete
	}
	return verified, nil
}

func ytMusicSearchError(parent, budget context.Context, cause error) error {
	if err := parent.Err(); err != nil {
		return err
	}
	if errors.Is(budget.Err(), context.DeadlineExceeded) {
		return errYTMusicSearchTimeout
	}
	return cause
}

func ytMusicShortlist(entries []ytEntry, query Query) []ytEntry {
	type rankedEntry struct {
		entry ytEntry
		rank  float64
	}
	potential := make([]rankedEntry, 0, ytMusicSearchLimit)
	seen := make(map[string]bool, ytMusicSearchLimit)
	for _, entry := range entries[:min(len(entries), ytMusicSearchLimit)] {
		if !youtubeVideoID.MatchString(entry.ID) || seen[entry.ID] ||
			(entry.Type != "" && entry.Type != "url" && entry.Type != "url_transparent" && entry.Type != "video") {
			continue
		}
		title := strings.TrimSpace(entry.Title)
		titleScore := titleSimilarity(query.Title, title)
		if variant, _ := unwantedVariant(query.Title, title); variant || (title != "" && titleScore < 0.5) {
			continue
		}
		// Channel and duration are often incomplete or approximate in flat
		// results. Rank hints, but let the full metadata reject the track.
		entry.WebpageURL = "https://music.youtube.com/watch?v=" + entry.ID
		hint, _ := candidateFromMetadata(entry, "ytmusic", true)
		duration, _, _ := durationMatch(query.DurationMs, hint.DurationMs)
		rank := 0.65*titleScore + 0.25*artistSimilarity(query.Artist, hint.Artist) + 0.10*duration
		seen[entry.ID] = true
		potential = append(potential, rankedEntry{entry, rank})
	}
	slices.SortStableFunc(potential, func(a, b rankedEntry) int {
		switch {
		case a.rank > b.rank:
			return -1
		case a.rank < b.rank:
			return 1
		default:
			return 0
		}
	})
	out := make([]ytEntry, len(potential))
	for i, ranked := range potential {
		out[i] = ranked.entry
	}
	return out
}
