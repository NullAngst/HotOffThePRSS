package destinations

import (
	"regexp"
	"strings"
	"time"
)

// Placeholders a message template can use. Anything else in braces is left
// as it is: plain token replacement, so a template can not reach anything.
var Placeholders = []string{"title", "link", "summary", "feed", "published"}

var tokenRE = regexp.MustCompile(`\{(` + strings.Join(Placeholders, "|") + `)\}`)

func publishedText(ts float64) string {
	if ts == 0 {
		return ""
	}
	return time.Unix(int64(ts), 0).UTC().Format("2006-01-02 15:04 UTC")
}

// RenderTemplate fills a template. escape is applied to the article's values
// only, never to the template, so a service's markup or mentions can come
// from the template but not from a feed's content. escapeLink is its version
// for {link}.
func RenderTemplate(tpl string, a Article, escape, escapeLink func(string) string) string {
	values := map[string]string{"title": a.Title, "link": a.Link, "summary": a.Summary,
		"feed": a.FeedName, "published": publishedText(a.Published)}
	if escape != nil {
		for k, v := range values {
			values[k] = escape(v)
		}
	}
	if escapeLink != nil {
		values["link"] = escapeLink(a.Link)
	}
	out := tokenRE.ReplaceAllStringFunc(tpl, func(m string) string {
		return values[m[1:len(m)-1]]
	})
	return strings.TrimSpace(out)
}
