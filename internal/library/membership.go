package library

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

type MembershipCandidate struct {
	ID     int64
	Title  string
	Artist string
}

type MembershipCandidates struct {
	Tracks  []MembershipCandidate
	Albums  []MembershipCandidate
	Artists []MembershipCandidate
}

// Membership lists only the IDs of candidates matched in the local library.
type Membership struct {
	Tracks  []int64 `json:"tracks"`
	Albums  []int64 `json:"albums"`
	Artists []int64 `json:"artists"`
}

// Use an uncorrelated set lookup so SQLite scans active music once rather
// than choosing the media-kind index for each outer album or artist.
const membershipAlbumsSQL = `SELECT al.title, ar.name
	FROM albums al JOIN artists ar ON ar.id = al.artist_id
	WHERE al.id IN (SELECT album_id FROM music_tracks)`

const membershipArtistsSQL = `SELECT '', ar.name
	FROM artists ar
	WHERE ar.id IN (SELECT artist_id FROM music_tracks)`

// MatchMembership scans only active catalogue metadata, with no arbitrary row
// cutoff. The normalized title lookup and result sizes are bounded by the
// candidates rather than the size of the library.
func (s *Store) MatchMembership(ctx context.Context, candidates MembershipCandidates) (Membership, error) {
	out := Membership{Tracks: []int64{}, Albums: []int64{}, Artists: []int64{}}
	lower := cases.Lower(language.Und)
	normalize := func(value string) string {
		value = strings.Map(func(r rune) rune {
			if unicode.IsMark(r) {
				return -1
			}
			return r
		}, norm.NFKD.String(value))
		return strings.Join(strings.FieldsFunc(lower.String(value), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		}), " ")
	}
	groups := []struct {
		candidates []MembershipCandidate
		matches    *[]int64
		query      string
	}{
		{candidates.Tracks, &out.Tracks, `SELECT t.title, ar.name
			FROM music_tracks t JOIN artists ar ON ar.id = t.artist_id
			WHERE t.missing_at IS NULL`},
		{candidates.Albums, &out.Albums, membershipAlbumsSQL},
		{candidates.Artists, &out.Artists, membershipArtistsSQL},
	}
	for i, g := range groups {
		byTitle := make(map[string][]MembershipCandidate, len(g.candidates))
		for _, candidate := range g.candidates {
			key := normalize(candidate.Title)
			candidate.Artist = normalize(candidate.Artist)
			if candidate.Artist != "" && (i == 2 || key != "") {
				byTitle[key] = append(byTitle[key], candidate)
			}
		}
		if len(byTitle) == 0 {
			continue
		}
		found, err := s.matchMembershipGroup(ctx, g.query, byTitle, normalize)
		if err != nil {
			return Membership{}, err
		}
		for _, candidate := range g.candidates {
			if _, ok := found[candidate.ID]; ok {
				*g.matches = append(*g.matches, candidate.ID)
				delete(found, candidate.ID)
			}
		}
	}
	return out, nil
}

func (s *Store) matchMembershipGroup(ctx context.Context, query string, byTitle map[string][]MembershipCandidate, normalize func(string) string) (map[int64]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query library membership: %w", err)
	}
	defer rows.Close()
	found := make(map[int64]struct{})
	for rows.Next() {
		var title, artist string
		if err := rows.Scan(&title, &artist); err != nil {
			return nil, fmt.Errorf("scan library membership: %w", err)
		}
		key := normalize(title)
		pending := byTitle[key]
		if len(pending) == 0 {
			continue
		}
		artist = normalize(artist)
		unmatched := pending[:0]
		for _, candidate := range pending {
			if sameMembershipArtist(candidate.Artist, artist) {
				found[candidate.ID] = struct{}{}
			} else {
				unmatched = append(unmatched, candidate)
			}
		}
		if len(unmatched) == 0 {
			delete(byTitle, key)
		} else {
			byTitle[key] = unmatched
		}
		if len(byTitle) == 0 {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate library membership: %w", err)
	}
	return found, nil
}

func sameMembershipArtist(left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	if left == right {
		return true
	}
	return jsStringLength(left) > 2 && jsStringLength(right) > 2 &&
		(strings.Contains(left, right) || strings.Contains(right, left))
}

func jsStringLength(value string) int {
	length := 0
	for _, r := range value {
		length += utf16.RuneLen(r)
	}
	return length
}
