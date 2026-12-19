// Package articles turns feed entries into articles: plain text, the keys an
// article is remembered by, keyword filters, and merging several sources.
package articles

import (
	"html"
	"regexp"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

var tagRE = regexp.MustCompile(`<[^>]*>`)

// CleanText turns feed HTML into short plain text: tags become spaces,
// entities are decoded, whitespace collapses, and text over limit is cut
// with an ellipsis. Identical to the Python version, since titles cleaned
// this way are part of the keys articles are remembered by.
func CleanText(raw string, limit int) string {
	if raw == "" {
		return ""
	}
	text := html.UnescapeString(tagRE.ReplaceAllString(raw, " "))
	var b strings.Builder
	space := false
	for _, r := range text {
		if pyvalue.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	text = b.String()
	if pyvalue.Len(text) > limit {
		text = strings.TrimRightFunc(pyvalue.Cut(text, limit-1), pyvalue.IsSpace) + "…"
	}
	return text
}

var unsafeBlocks = regexp.MustCompile(`(?is)<(script|style)\b[^>]*>.*?</(script|style)\s*>`)

// dropScripts removes script and style blocks, which feedparser's sanitizer
// removed from summaries before they reached the Python version.
func dropScripts(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	return unsafeBlocks.ReplaceAllString(s, " ")
}
