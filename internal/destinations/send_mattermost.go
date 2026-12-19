package destinations

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Mattermost incoming webhooks (Rocket.Chat accepts the same).

const (
	mattermostTextLimit = 16000
	mattermostDigestMax = 12000
)

func sendMattermost(d Destination, a Article, quick bool) Result {
	return send(request{Method: "POST", URL: d.URL, Quick: quick, JSON: map[string]any{"text": markdownMessage(a)}})
}

func sendMattermostText(d Destination, text string, _ Article, quick bool) Result {
	return send(request{Method: "POST", URL: d.URL, Quick: quick, JSON: map[string]any{"text": pyvalue.Cut(text, mattermostTextLimit)}})
}

func markdownDigestLine(it DigestItem) string {
	title := MarkdownLinkText(it.Title)
	if it.Link != "" {
		return "- [" + title + "](" + it.Link + ")"
	}
	return "- " + title
}

func sendMattermostDigest(d Destination, dg Digest, quick bool) Result {
	text := "#### " + NoMentions(dg.Header) + "\n" + strings.Join(dg.Lines, "\n")
	return send(request{Method: "POST", URL: d.URL, Quick: quick, JSON: map[string]any{"text": pyvalue.Cut(text, mattermostTextLimit)}})
}
