package database

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"modernc.org/sqlite"
)

// SQLite's own lower() and LIKE only fold ASCII, so queries that compare names
// typed by a person use search_fold(text).
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("search_fold", 1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			text, ok := args[0].(string)
			if !ok {
				return nil, fmt.Errorf("search_fold: unsupported type %T", args[0])
			}
			return SearchFold(text), nil
		})
}

// SearchFold lowers text, joins its words with single spaces and removes accents,
// the same folding the track search index applies.
func SearchFold(text string) string {
	for i := range len(text) {
		if text[i] >= utf8.RuneSelf {
			text = strings.Map(func(r rune) rune {
				if unicode.Is(unicode.Mn, r) {
					return -1
				}
				return r
			}, norm.NFD.String(text))
			break
		}
	}
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}
