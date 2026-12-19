package destinations

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Slack incoming webhooks.

const (
	slackSectionLimit = 3000
	slackContextLimit = 300
	slackDigestMax    = 2900
)

var slackConfigErrors = []string{"no_service", "channel_not_found", "invalid_token", "no_team"}

var slackEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func slackEscape(s string) string { return slackEscaper.Replace(s) }

// slackLinkTarget: | and > end a Slack link early.
func slackLinkTarget(u string) string {
	return strings.NewReplacer("|", "%7C", "<", "%3C", ">", "%3E").Replace(u)
}

func slackPayload(a Article, withImage bool) map[string]any {
	title := strings.ReplaceAll(slackEscape(a.Title), "|", "∣")
	head := "*" + title + "*"
	if a.Link != "" {
		head = "*<" + slackLinkTarget(a.Link) + "|" + title + ">*"
	}
	body := head
	if a.Summary != "" {
		body += "\n" + slackEscape(a.Summary)
	}
	section := map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": pyvalue.Cut(body, slackSectionLimit)}}
	if withImage && a.Image != "" {
		section["accessory"] = map[string]any{"type": "image", "image_url": a.Image, "alt_text": "thumbnail"}
	}
	blocks := []any{section, map[string]any{"type": "context",
		"elements": []any{map[string]any{"type": "mrkdwn", "text": pyvalue.Cut(slackEscape(a.FeedName), slackContextLimit)}}}}
	fallback := a.Title
	if a.Link != "" {
		fallback += " " + a.Link
	}
	return map[string]any{"text": fallback, "blocks": blocks}
}

func sendSlack(d Destination, a Article, quick bool) Result {
	res := send(request{Method: "POST", URL: d.URL, JSON: slackPayload(a, true), Quick: quick, ConfigErrors: slackConfigErrors})
	if res.OK || !res.Permanent || a.Image == "" {
		return res
	}
	// Slack refuses the whole message when it can not load the thumbnail.
	return send(request{Method: "POST", URL: d.URL, JSON: slackPayload(a, false), Quick: quick, ConfigErrors: slackConfigErrors})
}

func sendSlackText(d Destination, text string, _ Article, quick bool) Result {
	return send(request{Method: "POST", URL: d.URL, Quick: quick, ConfigErrors: slackConfigErrors,
		JSON: map[string]any{"text": pyvalue.Cut(text, slackSectionLimit*10)}})
}

func slackDigestLine(it DigestItem) string {
	title := strings.ReplaceAll(slackEscape(it.Title), "|", "\u2223")
	if it.Link != "" {
		return "• <" + slackLinkTarget(it.Link) + "|" + title + ">"
	}
	return "• " + title
}

func sendSlackDigest(d Destination, dg Digest, quick bool) Result {
	blocks := []any{
		map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": "*" + slackEscape(dg.Header) + "*"}},
		map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": pyvalue.Cut(strings.Join(dg.Lines, "\n"), slackSectionLimit)}},
		map[string]any{"type": "context", "elements": []any{map[string]any{"type": "mrkdwn", "text": pyvalue.Cut(slackEscape(dg.FeedName), slackContextLimit)}}},
	}
	return send(request{Method: "POST", URL: d.URL, Quick: quick, ConfigErrors: slackConfigErrors,
		JSON: map[string]any{"text": dg.Header, "blocks": blocks}})
}
