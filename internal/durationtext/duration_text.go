// Package durationtext writes how long something has been going on, in
// words: "1 day 3 hours". Used by alert messages and the web pages.
package durationtext

import (
	"fmt"
	"strings"
)

func unit(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// Text turns seconds into words.
func Text(seconds float64) string {
	s := int(seconds)
	days, rest := s/86400, s%86400
	hours, rest := rest/3600, rest%3600
	minutes := rest / 60
	var parts []string
	if days > 0 {
		parts = append(parts, unit(days, "day"))
	}
	if hours > 0 {
		parts = append(parts, unit(hours, "hour"))
	}
	if days == 0 && minutes > 0 {
		parts = append(parts, unit(minutes, "minute"))
	}
	if len(parts) == 0 {
		return "under a minute"
	}
	return strings.Join(parts, " ")
}
