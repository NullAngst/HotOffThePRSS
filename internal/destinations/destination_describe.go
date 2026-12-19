package destinations

import (
	"net/url"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Describe is a short display string for a destination with secrets left
// out: no token, no webhook secret.
func Describe(d Destination) string {
	u, err := url.Parse(d.URL)
	host, path := d.URL, ""
	if err == nil {
		path = u.Path
		if u.Host != "" {
			host = u.Host
		}
	}
	switch d.Type {
	case "discord":
		var parts []string
		for _, p := range strings.Split(path, "/") {
			if p != "" {
				parts = append(parts, p)
			}
		}
		if len(parts) >= 4 && parts[0] == "api" && parts[1] == "webhooks" {
			return host + "/api/webhooks/" + parts[2] + "/" + pyvalue.Cut(parts[3], 4) + "…"
		}
		return host + "/…"
	case "slack", "mattermost", "webhook":
		return host + "/…"
	case "matrix":
		return d.Target + " on " + host
	case "telegram":
		return "chat " + d.Target
	case "ntfy":
		return host + path
	}
	return host
}
