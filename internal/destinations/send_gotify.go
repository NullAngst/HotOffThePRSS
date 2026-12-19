package destinations

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Gotify applications.

const (
	gotifyTitleLimit = 250
	gotifyPriority   = 5
	gotifyDigestMax  = 8000
)

func gotifyPost(d Destination, payload map[string]any, quick bool) Result {
	return send(request{Method: "POST", URL: strings.TrimRight(d.URL, "/") + "/message", JSON: payload,
		Headers: map[string]string{"X-Gotify-Key": d.Token}, Quick: quick})
}

func sendGotify(d Destination, a Article, quick bool) Result {
	msg := a.Summary
	if a.Link != "" {
		if msg != "" {
			msg += "\n\n"
		}
		msg += a.Link
	}
	extras := map[string]any{"client::display": map[string]any{"contentType": "text/plain"}}
	if a.Link != "" {
		extras["client::notification"] = map[string]any{"click": map[string]any{"url": a.Link}}
	}
	return gotifyPost(d, map[string]any{"title": pyvalue.Cut(a.Title, gotifyTitleLimit), "message": orDefault(msg, a.FeedName),
		"priority": gotifyPriority, "extras": extras}, quick)
}

func sendGotifyText(d Destination, text string, a Article, quick bool) Result {
	return gotifyPost(d, map[string]any{"title": pyvalue.Cut(a.Title, gotifyTitleLimit), "message": text,
		"priority": gotifyPriority, "extras": map[string]any{"client::display": map[string]any{"contentType": "text/plain"}}}, quick)
}

func sendGotifyDigest(d Destination, dg Digest, quick bool) Result {
	return gotifyPost(d, map[string]any{"title": pyvalue.Cut(dg.Header, gotifyTitleLimit), "message": strings.Join(dg.Lines, "\n"),
		"priority": gotifyPriority, "extras": map[string]any{"client::display": map[string]any{"contentType": "text/markdown"}}}, quick)
}
