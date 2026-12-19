// Package fetch downloads and parses feed addresses, and powers the form's
// Preview button.
package fetch

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Chrome stable ships every four weeks; M132 shipped on 2025-01-14. Deriving
// the version from the date keeps the default current without edits.
var chromeBase = time.Date(2025, 1, 14, 0, 0, 0, 0, time.UTC)

const (
	chromeBaseVersion = 132
	chromeCycle       = 28 * 24 * time.Hour
)

// DefaultUserAgent is the User-Agent for feed requests: PRSS_USER_AGENT, or
// the current Chrome on Windows.
func DefaultUserAgent(now time.Time) string {
	if custom := strings.TrimSpace(os.Getenv("PRSS_USER_AGENT")); custom != "" {
		return custom
	}
	cycles := max(0, int(now.Sub(chromeBase)/chromeCycle))
	return fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "+
		"(KHTML, like Gecko) Chrome/%d.0.0.0 Safari/537.36", chromeBaseVersion+cycles)
}
