package destinations

import (
	"unicode/utf8"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Measure is how a service counts the size of a message.
type Measure struct {
	Len func(string) int
	Cut func(string, int) string
}

var (
	// Characters is what most services count.
	Characters = Measure{pyvalue.Len, pyvalue.Cut}
	// Bytes is what ntfy and Matrix count. Cyrillic, Greek, Hebrew and Arabic
	// take two bytes per character, Chinese, Japanese and Korean three.
	Bytes = Measure{func(s string) int { return len(s) }, cutBytes}
)

// cutBytes shortens s to at most n bytes without splitting a character.
func cutBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
