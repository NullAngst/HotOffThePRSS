package destinations

import (
	"regexp"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Discord webhooks.

const (
	discordColor       = 0x58B9FF
	discordTitleLimit  = 256
	discordDescLimit   = 4096
	discordFooterLimit = 2048
	discordContentMax  = 2000
	discordDigestMax   = 4000
)

var discordNoMentions = map[string]any{"parse": []string{}}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func discordEmbed(a Article) map[string]any {
	e := map[string]any{
		"title":  orDefault(pyvalue.Cut(a.Title, discordTitleLimit), "Untitled article"),
		"color":  discordColor,
		"footer": map[string]any{"text": pyvalue.Cut(orDefault(a.FeedName, "RSS"), discordFooterLimit)},
	}
	if httpurl.IsHTTP(a.Link) {
		e["url"] = a.Link // Discord rejects the whole embed on an invalid url
	}
	if a.Summary != "" {
		e["description"] = a.Summary
	}
	if a.Published != 0 {
		e["timestamp"] = IsoTime(a.Published)
	}
	if a.Image != "" {
		e["thumbnail"] = map[string]any{"url": a.Image}
	}
	return e
}

func discordPlainEmbed(a Article) map[string]any {
	link := ""
	if a.Link != "" {
		link = "\n\n" + a.Link
	}
	e := map[string]any{
		"title":  orDefault(pyvalue.Cut(a.Title, discordTitleLimit), "Untitled article"),
		"color":  discordColor,
		"footer": map[string]any{"text": pyvalue.Cut(orDefault(a.FeedName, "RSS"), discordFooterLimit)},
	}
	if desc := pyvalue.Cut(a.Summary+link, discordDescLimit); desc != "" {
		e["description"] = desc
	}
	return e
}

func sendDiscord(d Destination, a Article, quick bool) Result {
	res := send(request{Method: "POST", URL: d.URL, Quick: quick,
		JSON: map[string]any{"allowed_mentions": discordNoMentions, "embeds": []any{discordEmbed(a)}}})
	if res.OK || !res.Permanent {
		return res
	}
	// Discord rejects the whole message when one embed field is invalid (an
	// unusual image address, an over-long link). Fall back to plainer forms
	// rather than dropping the article.
	text := a.Title
	if a.Link != "" {
		text += "\n" + a.Link
	}
	for _, fallback := range []map[string]any{
		{"allowed_mentions": discordNoMentions, "embeds": []any{discordPlainEmbed(a)}},
		{"allowed_mentions": discordNoMentions, "content": pyvalue.Cut(text, discordContentMax)},
	} {
		retry := send(request{Method: "POST", URL: d.URL, JSON: fallback, Quick: quick})
		if retry.OK || !retry.Permanent {
			return retry
		}
	}
	return res
}

// Template mode. Pings work only for mentions written in the template
// itself, never for ones that arrive inside a feed's content.
var (
	discordRoleRE = regexp.MustCompile(`<@&(\d+)>`)
	discordUserRE = regexp.MustCompile(`<@!?(\d+)>`)
)

const maxMentionIDs = 100

func uniqueMatches(re *regexp.Regexp, s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	if len(out) > maxMentionIDs {
		out = out[:maxMentionIDs]
	}
	return out
}

// TemplateMentions lists which pings a template is allowed to make.
func TemplateMentions(tpl string) map[string]any {
	parse := []string{}
	if strings.Contains(tpl, "@everyone") || strings.Contains(tpl, "@here") {
		parse = []string{"everyone"}
	}
	out := map[string]any{"parse": parse}
	if r := uniqueMatches(discordRoleRE, tpl); len(r) > 0 {
		out["roles"] = r
	}
	if u := uniqueMatches(discordUserRE, tpl); len(u) > 0 {
		out["users"] = u
	}
	return out
}

func sendDiscordText(d Destination, text string, _ Article, quick bool) Result {
	return send(request{Method: "POST", URL: d.URL, Quick: quick,
		JSON: map[string]any{"allowed_mentions": TemplateMentions(d.Template), "content": pyvalue.Cut(text, discordContentMax)}})
}

var discordMarkdown = regexp.MustCompile("([\\\\\\[\\]*_~`|])")

func discordDigestLine(it DigestItem) string {
	title := discordMarkdown.ReplaceAllString(it.Title, `\$1`)
	if httpurl.IsHTTP(it.Link) {
		return "• [" + title + "](" + it.Link + ")"
	}
	return "• " + title
}

func sendDiscordDigest(d Destination, dg Digest, quick bool) Result {
	embed := map[string]any{
		"title":       pyvalue.Cut(dg.Header, discordTitleLimit),
		"color":       discordColor,
		"description": pyvalue.Cut(strings.Join(dg.Lines, "\n"), discordDescLimit),
		"footer":      map[string]any{"text": pyvalue.Cut(orDefault(dg.FeedName, "RSS"), discordFooterLimit)},
	}
	return send(request{Method: "POST", URL: d.URL, Quick: quick,
		JSON: map[string]any{"allowed_mentions": discordNoMentions, "embeds": []any{embed}}})
}
