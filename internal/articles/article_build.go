package articles

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/feedparse"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
)

// Length limits for what senders get.
const (
	TitleMax    = 256
	FeedNameMax = 200
	SummaryLen  = 350
)

func entryImage(e *feedparse.Entry) string {
	for _, u := range e.Thumbnails {
		if httpurl.IsHTTP(u) {
			return u
		}
	}
	for _, m := range e.MediaContent {
		kind := m.Medium
		if kind == "" {
			kind = m.Type
		}
		if httpurl.IsHTTP(m.URL) && strings.HasPrefix(kind, "image") {
			return m.URL
		}
	}
	for _, l := range e.Enclosures {
		if strings.HasPrefix(l.Type, "image") && httpurl.IsHTTP(l.Href) {
			return l.Href
		}
	}
	return ""
}

// FeedName is a feed's name as shown with posts.
func FeedName(name string) string {
	if n := CleanText(name, FeedNameMax); n != "" {
		return n
	}
	return "RSS"
}

// Build is the platform-neutral article handed to a sender. uid is stable
// per (destination, article), so services that accept an idempotency key
// (Matrix) drop a repeat of the same post.
func Build(feedName string, e *feedparse.Entry, published float64, uid string) destinations.Article {
	title := CleanText(e.Title, TitleMax)
	if title == "" {
		title = "Untitled article"
	}
	link := ""
	if httpurl.IsHTTP(e.Link) {
		link = e.Link
	}
	return destinations.Article{
		Title:     title,
		Link:      link,
		Summary:   CleanText(dropScripts(e.Summary), SummaryLen),
		Published: published,
		Image:     entryImage(e),
		FeedName:  FeedName(feedName),
		UID:       uid,
	}
}
