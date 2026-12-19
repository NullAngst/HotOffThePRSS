package config

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Keyword filter limits.
const (
	MaxTerms   = 50
	MaxTermLen = 200
)

// CleanTerms turns text (one rule per line) or a list into rules.
func CleanTerms(raw any) []string {
	var list []any
	switch x := raw.(type) {
	case string:
		for _, l := range splitLines(x) {
			list = append(list, l)
		}
	case []any:
		list = x
	case []string:
		for _, s := range x {
			list = append(list, s)
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, v := range list {
		t := pyvalue.Cut(pyvalue.Strip(pyvalue.Str(v)), MaxTermLen)
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	if len(out) > MaxTerms {
		out = out[:MaxTerms]
	}
	return out
}

// splitLines is Python's str.splitlines() for the line breaks people type.
func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Split(s, "\n")
}

func normalizeFilters(raw any) *Filters {
	m, _ := raw.(map[string]any)
	f := &Filters{Include: CleanTerms(m["include"]), Exclude: CleanTerms(m["exclude"])}
	if len(f.Include) == 0 && len(f.Exclude) == 0 {
		return nil
	}
	return f
}
