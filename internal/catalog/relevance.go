package catalog

import (
	"sort"
	"strings"
)

var accentFolder = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a", "å", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o", "ø", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c", "ý", "y", "ÿ", "y",
)

func normalizeSearchText(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = accentFolder.Replace(value)
	return strings.Join(strings.Fields(value), " ")
}

func textMatchScore(text, query string, tokens []string) int {
	normalized := normalizeSearchText(text)
	if normalized == "" || query == "" {
		return 0
	}
	switch {
	case normalized == query:
		return 1000
	case strings.HasPrefix(normalized, query):
		return 800
	case strings.Contains(normalized, query):
		return 600
	}
	matched := 0
	for _, token := range tokens {
		if strings.Contains(normalized, token) {
			matched++
		}
	}
	if matched == len(tokens) {
		return 300 + 20*len(tokens)
	}
	return matched * 60
}

func filterByRelevance[T any](items []T, query string, score func(T, string, []string) int) []T {
	if len(items) == 0 || query == "" {
		return items
	}
	tokens := strings.Fields(query)
	type scored struct {
		item  T
		score int
	}
	ranked := make([]scored, 0, len(items))
	for _, item := range items {
		ranked = append(ranked, scored{item: item, score: score(item, query, tokens)})
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
	cutoff := ranked[0].score / 4
	if cutoff < 100 {
		cutoff = 100
	}
	kept := make([]T, 0, len(ranked))
	for _, entry := range ranked {
		if entry.score < cutoff {
			break
		}
		kept = append(kept, entry.item)
	}
	return kept
}

// rankSearchResults drops popular-but-unrelated API matches and puts the
// closest names first. This is the difference between a search box and noise.
func rankSearchResults(query string, results *SearchResults) {
	query = normalizeSearchText(query)
	results.Artists = filterByRelevance(results.Artists, query, func(artist Artist, query string, tokens []string) int {
		return textMatchScore(artist.Name, query, tokens)
	})
	results.Albums = filterByRelevance(results.Albums, query, func(album Album, query string, tokens []string) int {
		return textMatchScore(album.Title, query, tokens) + textMatchScore(album.Artist, query, tokens)*3/4
	})
	results.Tracks = filterByRelevance(results.Tracks, query, func(track Track, query string, tokens []string) int {
		return textMatchScore(track.Title, query, tokens) +
			textMatchScore(track.Artist, query, tokens)*3/4 +
			textMatchScore(track.Album, query, tokens)*1/4
	})
}

// rankMBSearchResults applies the same exact/prefix/token relevance to
// MusicBrainz search, which otherwise returns popular-but-unrelated names.
func rankMBSearchResults(query string, results *MBSearchResults) {
	query = normalizeSearchText(query)
	results.Artists = filterByRelevance(results.Artists, query, func(artist MBArtist, query string, tokens []string) int {
		return textMatchScore(artist.Name, query, tokens)
	})
	results.ReleaseGroups = filterByRelevance(results.ReleaseGroups, query, func(group MBReleaseGroup, query string, tokens []string) int {
		return textMatchScore(group.Title, query, tokens)/2 + textMatchScore(group.ArtistCredit, query, tokens)*4
	})
	results.Recordings = filterByRelevance(results.Recordings, query, func(recording MBRecording, query string, tokens []string) int {
		return textMatchScore(recording.Title, query, tokens)/2 + textMatchScore(recording.ArtistCredit, query, tokens)*4
	})
}
