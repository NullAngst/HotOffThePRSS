// Package httpurl holds the address checks shared by fetching, posting and
// the web UI.
package httpurl

import (
	"net/url"
	"strings"
)

// IsHTTP is true for an http:// or https:// address.
func IsHTTP(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// Host is the host name of an address, or the address itself.
func Host(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return s
	}
	return strings.ToLower(u.Hostname())
}
