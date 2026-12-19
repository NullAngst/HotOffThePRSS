package fetch

import (
	"net/http"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
)

// cookieTransport adds a feed's pasted cookies, exactly as pasted, to
// requests for the feed's own host and its subdomains. A redirect to another
// site never receives them.
type cookieTransport struct {
	base    http.RoundTripper
	host    string
	cookies []config.Cookie
}

func (t *cookieTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	h := strings.ToLower(req.URL.Hostname())
	if len(t.cookies) == 0 || (h != t.host && !strings.HasSuffix(h, "."+t.host)) {
		return t.base.RoundTrip(req)
	}
	pasted := map[string]bool{}
	parts := make([]string, 0, len(t.cookies))
	for _, c := range t.cookies {
		pasted[c.Name] = true
		parts = append(parts, c.Name+"="+c.Value)
	}
	for _, c := range req.Cookies() { // set by the site during this download
		if !pasted[c.Name] {
			parts = append(parts, c.Name+"="+c.Value)
		}
	}
	r := req.Clone(req.Context())
	r.Header.Set("Cookie", strings.Join(parts, "; "))
	return t.base.RoundTrip(r)
}
