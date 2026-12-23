package destinations

import (
	"strings"
	"time"
)

// IsoTime is a UTC timestamp in the form Python's isoformat() wrote, which
// receivers of the generic webhook have always seen.
func IsoTime(ts float64) string {
	if ts == 0 {
		return ""
	}
	sec := int64(ts)
	t := time.Unix(sec, int64((ts-float64(sec))*1e6+0.5)*1000).UTC()
	if t.Nanosecond() == 0 {
		return t.Format("2006-01-02T15:04:05+00:00")
	}
	return t.Format("2006-01-02T15:04:05.000000+00:00")
}

// pyEscape is Python's html.escape(text, quote=True).
var pyEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;")

// HTMLEscape escapes text for HTML.
func HTMLEscape(s string) string {
	return pyEscaper.Replace(s)
}

// NoMentions stops Mattermost turning @channel or @someone in a webhook's
// text into a ping, with a zero-width space after each @.
func NoMentions(s string) string {
	return strings.ReplaceAll(s, "@", "@\u200b")
}

// linkNoMentions does the same for an address, where a zero-width space
// would break the link. %40 is the same character to the site. Mastodon and
// Medium have an @ in every address.
func linkNoMentions(link string) string {
	host := strings.Index(link, "://")
	if host < 0 {
		return NoMentions(link)
	}
	path := strings.IndexByte(link[host+3:], '/')
	if path < 0 {
		return NoMentions(link)
	}
	path += host + 3
	return NoMentions(link[:path]) + strings.ReplaceAll(link[path:], "@", "%40")
}

// MarkdownLinkText escapes a title for use as [link text].
func MarkdownLinkText(title string) string {
	r := strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`)
	return NoMentions(r.Replace(title))
}

func markdownMessage(a Article) string {
	title := MarkdownLinkText(a.Title)
	var parts []string
	if a.Link != "" {
		parts = append(parts, "**["+title+"]("+a.Link+")**")
	} else {
		parts = append(parts, "**"+title+"**")
	}
	if a.Summary != "" {
		parts = append(parts, NoMentions(a.Summary))
	}
	parts = append(parts, "_"+NoMentions(a.FeedName)+"_")
	return strings.Join(parts, "\n")
}

func htmlMessageParts(a Article) []string {
	title := HTMLEscape(a.Title)
	var parts []string
	if a.Link != "" {
		parts = append(parts, `<b><a href="`+HTMLEscape(a.Link)+`">`+title+`</a></b>`)
	} else {
		parts = append(parts, "<b>"+title+"</b>")
	}
	if a.Summary != "" {
		parts = append(parts, HTMLEscape(a.Summary))
	}
	return append(parts, "<i>"+HTMLEscape(a.FeedName)+"</i>")
}

func plainMessage(a Article) string {
	lines := []string{a.Title}
	if a.Summary != "" {
		lines = append(lines, a.Summary)
	}
	if a.Link != "" {
		lines = append(lines, a.Link)
	}
	return strings.Join(append(lines, a.FeedName), "\n")
}
