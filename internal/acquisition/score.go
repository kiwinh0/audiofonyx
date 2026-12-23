package acquisition

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var bracketRE = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

var bracketNoiseWords = []string{
	"official", "video", "audio", "lyrics", "lyric", "letra", "visualizer",
	"remaster", "remastered", "hd", "hq", "4k", "m/v", "music",
}

var noiseTitleTokens = map[string]struct{}{
	"official": {}, "video": {}, "audio": {}, "lyrics": {}, "lyric": {},
	"letra": {}, "visualizer": {}, "remaster": {}, "remastered": {},
	"hd": {}, "hq": {}, "4k": {}, "music": {},
}

var variantPhrases = [][]string{
	{"live"}, {"en", "vivo"}, {"ao", "vivo"}, {"acoustic"}, {"acustico"},
	{"unplugged"}, {"cover"}, {"karaoke"}, {"instrumental"}, {"remix"},
	{"remixed"}, {"sped", "up"}, {"speed", "up"}, {"slowed"}, {"nightcore"},
	{"8d"}, {"reverb"}, {"bass", "boosted"}, {"demo"}, {"tutorial"},
	{"reaction"}, {"ringtone"}, {"piano", "version"}, {"guitar", "version"},
}

// scoreCandidate evaluates one provider candidate against the wanted track.
// It fills Score, Accepted and Reasons and returns the updated candidate. Each
// reason is a code and, after a space, its value; the interface puts it in words.
func scoreCandidate(wanted Wanted, candidate Candidate) Candidate {
	titleScore := titleSimilarity(wanted.Title, candidate.Title)
	artistScore := artistSimilarity(wanted.Artist, withoutVEVO(candidate.Artist))
	// Video uploads are often titled "Artist - Song" on a channel that is not the artist's.
	if rest, ok := titleWithoutArtist(wanted.Artist, candidate.Title); ok {
		titleScore = max(titleScore, titleSimilarity(wanted.Title, rest))
		artistScore = 1
	}
	durationScore, durationReason, durationRejected := durationMatch(wanted.DurationMs, candidate.DurationMs)

	score := 100 * (0.65*titleScore + 0.25*artistScore + 0.10*durationScore)
	reasons := []string{
		fmt.Sprintf("title_match %.0f", titleScore*100),
		fmt.Sprintf("artist_match %.0f", artistScore*100),
		durationReason,
	}
	accepted := true

	if variant, keyword := unwantedVariant(wanted.Title, candidate.Title); variant {
		accepted = false
		reasons = append(reasons, "rejected_version "+keyword)
	}
	if durationRejected {
		accepted = false
	} else if titleScore < 0.5 {
		accepted = false
		reasons = append(reasons, "rejected_title")
	}
	if wanted.Artist != "" && candidate.Artist != "" && artistScore < 0.3 {
		accepted = false
		reasons = append(reasons, "rejected_artist")
	}

	candidate.Score = math.Round(score*10) / 10
	candidate.Accepted = accepted
	candidate.Reasons = reasons
	return candidate
}

var titleSeparatorRE = regexp.MustCompile(`\s+[-–—|]\s+`)

// titleWithoutArtist removes the wanted artist when it is a whole part of the title.
func titleWithoutArtist(artist, title string) (string, bool) {
	name := strings.Join(meaningfulArtistTokens(artist), " ")
	parts := titleSeparatorRE.Split(title, -1)
	if name == "" || len(parts) < 2 {
		return "", false
	}
	for i, part := range parts {
		if strings.Join(meaningfulArtistTokens(part), " ") == name {
			return strings.Join(slices.Delete(parts, i, i+1), " "), true
		}
	}
	return "", false
}

// withoutVEVO turns a channel such as "SomeArtistVEVO" back into words that can
// be compared: VEVO channels glue the name together.
func withoutVEVO(artist string) string {
	name, found := strings.CutSuffix(artist, "VEVO")
	if !found {
		return artist
	}
	var spaced strings.Builder
	var previous rune
	for _, r := range name {
		if unicode.IsUpper(r) && unicode.IsLower(previous) {
			spaced.WriteByte(' ')
		}
		spaced.WriteRune(r)
		previous = r
	}
	return spaced.String()
}

func titleSimilarity(wantedTitle, candidateTitle string) float64 {
	wanted := meaningfulTitleTokens(wantedTitle)
	candidate := meaningfulTitleTokens(candidateTitle)
	if len(wanted) == 0 || len(candidate) == 0 {
		return 0
	}
	if strings.Join(wanted, " ") == strings.Join(candidate, " ") {
		return 1
	}
	common := commonTokenCount(wanted, candidate)
	if common == 0 {
		return 0
	}
	recall := float64(common) / float64(len(wanted))
	precision := float64(common) / float64(len(candidate))
	f1 := 2 * precision * recall / (precision + recall)
	return 0.7*f1 + 0.3*recall
}

func artistSimilarity(wantedArtist, candidateArtist string) float64 {
	if strings.TrimSpace(wantedArtist) == "" || strings.TrimSpace(candidateArtist) == "" {
		return 0.5
	}
	wanted := meaningfulArtistTokens(wantedArtist)
	candidate := meaningfulArtistTokens(candidateArtist)
	if len(wanted) == 0 || len(candidate) == 0 {
		return 0.5
	}
	if strings.Join(wanted, " ") == strings.Join(candidate, " ") {
		return 1
	}
	common := commonTokenCount(wanted, candidate)
	if common == 0 {
		return 0
	}
	recall := float64(common) / float64(len(wanted))
	precision := float64(common) / float64(len(candidate))
	f1 := 2 * precision * recall / (precision + recall)
	return 0.7*f1 + 0.3*recall
}

func durationMatch(wantedMs, candidateMs int64) (float64, string, bool) {
	if wantedMs <= 0 || candidateMs <= 0 {
		return 0.5, "duration_unknown", false
	}
	diff := wantedMs - candidateMs
	if diff < 0 {
		diff = -diff
	}
	seconds := float64(diff) / 1000
	switch {
	case diff <= 3000:
		return 1, fmt.Sprintf("duration_match %.1f", seconds), false
	case diff <= 10000:
		return 0.8, fmt.Sprintf("duration_close %.1f", seconds), false
	case diff <= 30000:
		return 0.4, fmt.Sprintf("duration_far %.0f", seconds), false
	default:
		return 0, fmt.Sprintf("rejected_duration %.0f", seconds), true
	}
}

func unwantedVariant(wantedTitle, candidateTitle string) (bool, string) {
	wanted := fullTokens(wantedTitle)
	candidate := fullTokens(candidateTitle)
	for _, phrase := range variantPhrases {
		if containsPhrase(candidate, phrase) && !containsPhrase(wanted, phrase) {
			return true, strings.Join(phrase, " ")
		}
	}
	return false, ""
}

func containsPhrase(tokens, phrase []string) bool {
	if len(phrase) == 0 || len(tokens) < len(phrase) {
		return false
	}
	for start := 0; start+len(phrase) <= len(tokens); start++ {
		matches := true
		for offset := range phrase {
			if tokens[start+offset] != phrase[offset] {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}
	return false
}

func meaningfulTitleTokens(title string) []string {
	cleaned := bracketRE.ReplaceAllStringFunc(title, func(segment string) string {
		lower := strings.ToLower(segment)
		for _, word := range bracketNoiseWords {
			if strings.Contains(lower, word) {
				return " "
			}
		}
		return segment
	})
	tokens := fullTokens(cleaned)
	out := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if _, noise := noiseTitleTokens[token]; noise {
			continue
		}
		out = append(out, token)
	}
	return out
}

func meaningfulArtistTokens(artist string) []string {
	tokens := fullTokens(artist)
	out := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if _, noise := noiseTitleTokens[token]; noise {
			continue
		}
		out = append(out, token)
	}
	return out
}

func fullTokens(value string) []string {
	return strings.Fields(normalizeText(value))
}

func commonTokenCount(a, b []string) int {
	set := make(map[string]struct{}, len(a))
	for _, token := range a {
		set[token] = struct{}{}
	}
	seen := make(map[string]struct{}, len(a))
	common := 0
	for _, token := range b {
		if _, ok := set[token]; !ok {
			continue
		}
		if _, dup := seen[token]; dup {
			continue
		}
		seen[token] = struct{}{}
		common++
	}
	return common
}

func normalizeText(value string) string {
	value = strings.ToLower(value)
	var builder strings.Builder
	lastSpace := true
	for _, r := range value {
		r = foldRune(r)
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			builder.WriteRune(r)
			lastSpace = false
		case !lastSpace:
			builder.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(builder.String())
}

func foldRune(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â', 'ã', 'å':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	default:
		return r
	}
}
