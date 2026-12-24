package catalog

import (
	"regexp"
	"strings"
	"unicode"
)

const nameNoise = `official|oficial|video|videoclip|audio|lyrics?|letra|visuali[sz]er|` +
	`remaster(?:ed)?|remasterizad[oa]|hd|hq|4k|mv|m/v|deluxe|expanded|anniversary|aniversario|` +
	`edition|edici[oó]n|explicit|feat|ft|featuring|with|con|bonus`

var (
	noisyBracket = regexp.MustCompile(`(?i)\s*[(\[][^)\]]*\b(?:` + nameNoise + `)\b[^)\]]*[)\]]`)
	noisyTail    = regexp.MustCompile(`(?i)\s+[-–|]\s+(?:\d{4}\s+)?(?:remaster(?:ed)?|remasterizad[oa]|official|video oficial|audio oficial|lyrics?|letra)\b.*$`)
	guestTail    = regexp.MustCompile(`(?i)\s+(?:feat|ft|featuring)\b.*$`)
	channelTail  = regexp.MustCompile(`(?i)\s*(?:-\s*topic|vevo)\s*$`)
	artistSplit  = regexp.MustCompile(`(?i)\s*[,;&/]\s*|\s+(?:feat|ft|featuring|x)\b\.?\s*`)
	titleSplit   = regexp.MustCompile(`\s+[-–]\s+`)
)

// withoutNoise drops what video titles and reissues add to a name.
func withoutNoise(name string) string {
	name = noisyBracket.ReplaceAllString(name, "")
	name = noisyTail.ReplaceAllString(name, "")
	return strings.TrimSpace(guestTail.ReplaceAllString(name, ""))
}

// plainName leaves the letters and digits of a name, without accents.
func plainName(name string) string {
	return strings.Join(strings.FieldsFunc(normalizeSearchText(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}), " ")
}

func sameName(left, right string) bool {
	left, right = plainName(withoutNoise(left)), plainName(withoutNoise(right))
	return left != "" && left == right
}

// sameArtist accepts the catalogue's artist when it is one of those credited.
func sameArtist(credited, found string) bool {
	found = plainName(found)
	if found == "" {
		return false
	}
	credited = channelTail.ReplaceAllString(credited, "")
	if name := plainName(credited); name == found || strings.ReplaceAll(name, " ", "") == strings.ReplaceAll(found, " ", "") {
		return true
	}
	for _, part := range artistSplit.Split(credited, -1) {
		if plainName(part) == found {
			return true
		}
	}
	return false
}
