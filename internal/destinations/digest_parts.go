package destinations

import (
	"fmt"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// SplitLines groups consecutive lines so each group, joined with newlines,
// is at most budget characters. A single line longer than that is cut.
func SplitLines(lines []string, budget int) [][]string {
	var parts [][]string
	var current []string
	size := 0
	for _, line := range lines {
		line = pyvalue.Cut(line, budget)
		n := pyvalue.Len(line)
		extra := n
		if len(current) > 0 {
			extra++
		}
		if len(current) > 0 && size+extra > budget {
			parts = append(parts, current)
			current, size, extra = nil, 0, n
		}
		current = append(current, line)
		size += extra
	}
	if len(current) > 0 {
		parts = append(parts, current)
	}
	return parts
}

// DigestHeader is the first line of a digest part.
func DigestHeader(feedName string, total, part, parts int) string {
	s := "s"
	if total == 1 {
		s = ""
	}
	head := fmt.Sprintf("%s: %d new article%s", feedName, total, s)
	if parts > 1 {
		head += fmt.Sprintf(" (part %d of %d)", part, parts)
	}
	return head
}
