package destinations

import (
	"os"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Telegram bots.

const (
	telegramMessageLimit = 4096
	telegramDigestMax    = 3800
)

var telegramConfigErrors = []string{"chat not found", "not enough rights", "bot was kicked",
	"not a member", "have no rights", "group chat was upgraded"}

// telegramAPI is overridden only for a self-hosted Telegram Bot API server.
func telegramAPI() string {
	if v := os.Getenv("PRSS_TELEGRAM_API"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://api.telegram.org"
}

// telegramPayload: cutting HTML mid-tag makes Telegram refuse the whole
// message, so a long one is shortened by dropping parts instead.
func telegramPayload(d Destination, a Article) map[string]any {
	text := strings.Join(htmlMessageParts(a), "\n")
	if pyvalue.Len(text) > telegramMessageLimit {
		b := a
		b.Summary = ""
		text = strings.Join(htmlMessageParts(b), "\n")
	}
	if pyvalue.Len(text) > telegramMessageLimit {
		return map[string]any{"chat_id": d.Target, "text": pyvalue.Cut(plainMessage(a), telegramMessageLimit)}
	}
	return map[string]any{"chat_id": d.Target, "text": text, "parse_mode": "HTML"}
}

func telegramPost(d Destination, payload map[string]any, quick bool) Result {
	return send(request{Method: "POST", URL: telegramAPI() + "/bot" + d.Token + "/sendMessage", JSON: payload,
		Quick: quick, ConfigErrors: telegramConfigErrors})
}

func sendTelegram(d Destination, a Article, quick bool) Result {
	return telegramPost(d, telegramPayload(d, a), quick)
}

// sendTelegramText sends plain text, so feed content can not inject markup.
func sendTelegramText(d Destination, text string, _ Article, quick bool) Result {
	return telegramPost(d, map[string]any{"chat_id": d.Target, "text": pyvalue.Cut(text, telegramMessageLimit)}, quick)
}

func telegramDigestLine(it DigestItem) string {
	title := HTMLEscape(it.Title)
	if it.Link != "" {
		return `• <a href="` + HTMLEscape(it.Link) + `">` + title + `</a>`
	}
	return "• " + title
}

func sendTelegramDigest(d Destination, dg Digest, quick bool) Result {
	text := "<b>" + HTMLEscape(dg.Header) + "</b>\n" + strings.Join(dg.Lines, "\n")
	return telegramPost(d, map[string]any{"chat_id": d.Target, "text": pyvalue.Cut(text, telegramMessageLimit),
		"parse_mode": "HTML", "link_preview_options": map[string]any{"is_disabled": true}}, quick)
}
