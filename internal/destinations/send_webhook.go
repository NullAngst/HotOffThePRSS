package destinations

import "encoding/json"

// Generic webhooks: a plain JSON object for n8n, Node-RED, Home Assistant.

// Measured in JSON characters; a receiver gets at most this much per post.
const webhookDigestMax = 60000

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func webhookPayload(a Article) map[string]any {
	return map[string]any{"feed": a.FeedName, "title": a.Title, "link": nullable(a.Link),
		"summary": nullable(a.Summary), "published": nullable(IsoTime(a.Published)), "image": nullable(a.Image)}
}

func sendWebhook(d Destination, a Article, quick bool) Result {
	return send(request{Method: "POST", URL: d.URL, JSON: webhookPayload(a), Quick: quick})
}

// sendWebhookText sends the usual fields plus "text", the rendered template.
func sendWebhookText(d Destination, text string, a Article, quick bool) Result {
	p := webhookPayload(a)
	p["text"] = text
	return send(request{Method: "POST", URL: d.URL, JSON: p, Quick: quick})
}

func webhookDigestLine(it DigestItem) string {
	b, _ := json.Marshal(map[string]any{"title": it.Title, "link": nullable(it.Link), "published": nullable(IsoTime(it.Published))})
	return string(b)
}

func sendWebhookDigest(d Destination, dg Digest, quick bool) Result {
	items := make([]any, 0, len(dg.Lines))
	for _, l := range dg.Lines {
		var v any
		_ = json.Unmarshal([]byte(l), &v)
		items = append(items, v)
	}
	return send(request{Method: "POST", URL: d.URL, Quick: quick, JSON: map[string]any{"feed": dg.FeedName, "digest": true,
		"title": dg.Header, "part": dg.Part, "parts": dg.Parts, "items": items}})
}
