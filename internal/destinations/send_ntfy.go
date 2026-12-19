package destinations

import (
	"net/url"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// ntfy topics, on ntfy.sh or a self-hosted server. Posted as JSON to the
// server root with the topic in the body.

const (
	ntfyTitleLimit   = 250
	ntfyMessageLimit = 3500 // ntfy's limit is 4096 bytes; this leaves room for multi-byte text
	ntfyDigestMax    = 3000
)

func ntfyPost(d Destination, payload map[string]any, quick bool) Result {
	u, err := url.Parse(d.URL)
	if err != nil {
		return Result{Message: "Could not reach the service"}
	}
	for _, p := range strings.Split(u.Path, "/") {
		if p != "" {
			payload["topic"] = p
			break
		}
	}
	headers := map[string]string{}
	if d.Token != "" {
		headers["Authorization"] = "Bearer " + d.Token
	}
	return send(request{Method: "POST", URL: u.Scheme + "://" + u.Host, JSON: payload, Headers: headers, Quick: quick})
}

func sendNtfy(d Destination, a Article, quick bool) Result {
	p := map[string]any{"title": pyvalue.Cut(a.Title, ntfyTitleLimit), "message": orDefault(a.Summary, a.FeedName),
		"tags": []string{"newspaper"}}
	if a.Link != "" {
		p["click"] = a.Link
		p["actions"] = []any{map[string]any{"action": "view", "label": "Open", "url": a.Link}}
	}
	return ntfyPost(d, p, quick)
}

func sendNtfyText(d Destination, text string, a Article, quick bool) Result {
	return ntfyPost(d, map[string]any{"title": pyvalue.Cut(a.Title, ntfyTitleLimit),
		"message": pyvalue.Cut(text, ntfyMessageLimit), "tags": []string{"newspaper"}}, quick)
}

func sendNtfyDigest(d Destination, dg Digest, quick bool) Result {
	return ntfyPost(d, map[string]any{"title": pyvalue.Cut(dg.Header, ntfyTitleLimit),
		"message": pyvalue.Cut(strings.Join(dg.Lines, "\n"), ntfyMessageLimit), "markdown": true,
		"tags": []string{"newspaper"}}, quick)
}
