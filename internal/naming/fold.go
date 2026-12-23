package naming

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Fold reduces a title to what two spellings of it share, so "Evlilik Guzeldir" and
// "Evlilik Güzeldir" are the same name. Marks such as ü and ş are dropped. Letters that are
// different without a mark still differ.
func Fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
