package articles

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Keyword filters. An article is left out when it matches an exclude rule,
// or when include rules exist and it matches none. Left-out articles are
// remembered as seen, so changing the rules later never posts them.
//
// A rule is a word or phrase, matched as whole words ignoring case, or a
// regular expression between slashes: /linux \d+\.\d+/

const (
	filterTitleLen   = 1000
	filterSummaryLen = 4000
)

type rule interface{ match(text string) bool }

type regexRule struct{ re *regexp.Regexp }

func (r regexRule) match(t string) bool { return r.re.MatchString(t) }

// wordRule matches a phrase that is not part of a longer word.
type wordRule struct{ re *regexp.Regexp }

func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

func (w wordRule) match(t string) bool {
	for start := 0; start <= len(t); {
		loc := w.re.FindStringIndex(t[start:])
		if loc == nil {
			return false
		}
		a, b := start+loc[0], start+loc[1]
		before, _ := utf8.DecodeLastRuneInString(t[:a])
		after, _ := utf8.DecodeRuneInString(t[b:])
		if (a == 0 || !isWord(before)) && (b == len(t) || !isWord(after)) {
			return true
		}
		_, size := utf8.DecodeRuneInString(t[a:])
		start = a + max(size, 1)
	}
	return false
}

func compileRule(term string) (rule, error) {
	if len(term) > 2 && strings.HasPrefix(term, "/") && strings.HasSuffix(term, "/") {
		re, err := regexp.Compile("(?i)" + term[1:len(term)-1])
		if err != nil {
			return nil, err
		}
		return regexRule{re}, nil
	}
	return wordRule{regexp.MustCompile("(?i)" + regexp.QuoteMeta(term))}, nil
}

// RuleProblem is an error message for a regular expression that does not
// compile, or "".
func RuleProblem(term string) string {
	if _, err := compileRule(term); err != nil {
		msg := err.Error()
		if i := strings.Index(msg, ": "); i >= 0 {
			msg = msg[i+2:]
		}
		return fmt.Sprintf("The filter %s is not a valid regular expression (%s).", pyvalue.Cut(term, 60), msg)
	}
	return ""
}

func filterText(a Article) string {
	return CleanText(a.Entry.Title, filterTitleLen) + "\n" + CleanText(a.Entry.Summary, filterSummaryLen)
}

// FilteredOut is the set of article ids the feed's filters leave out.
//
// Rules that do not compile are skipped, except that a feed whose include
// rules all fail leaves out everything: sending every article would be the
// opposite of what the rules asked for.
func FilteredOut(f config.Feed, list []Article) map[string]bool {
	out := map[string]bool{}
	if f.Filters == nil {
		return out
	}
	var include, exclude []rule
	for _, t := range f.Filters.Include {
		if r, err := compileRule(t); err == nil {
			include = append(include, r)
		}
	}
	for _, t := range f.Filters.Exclude {
		if r, err := compileRule(t); err == nil {
			exclude = append(exclude, r)
		}
	}
	allIncludeBroken := len(f.Filters.Include) > 0 && len(include) == 0
	if len(include) == 0 && len(exclude) == 0 && !allIncludeBroken {
		return out
	}
	for _, a := range list {
		if allIncludeBroken {
			out[a.AID] = true
			continue
		}
		text := filterText(a)
		left := false
		for _, r := range exclude {
			if r.match(text) {
				left = true
				break
			}
		}
		if !left && len(include) > 0 {
			left = true
			for _, r := range include {
				if r.match(text) {
					left = false
					break
				}
			}
		}
		if left {
			out[a.AID] = true
		}
	}
	return out
}
