package fetch

import (
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
)

// Preview limits.
const (
	previewTimeout = 15 * time.Second
	previewItems   = 5
)

// PreviewItem is one article in a preview.
type PreviewItem struct {
	Title     string   `json:"title"`
	Published *float64 `json:"published"`
}

// Preview is what the feed form's Preview button shows.
type Preview struct {
	OK           bool          `json:"ok"`
	Error        *string       `json:"error"`
	Status       *int          `json:"status"`
	RedirectedTo *string       `json:"redirected_to"`
	Title        *string       `json:"title"`
	Items        []PreviewItem `json:"items"`
	Count        int           `json:"count"`
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// PreviewFeed loads an address once and summarizes it.
func PreviewFeed(url, cookies, userAgent string) Preview {
	res := FetchFeed(url, Options{Timeout: previewTimeout, Cookies: cookies, UserAgent: userAgent})
	out := Preview{OK: res.Error == "", Error: strPtr(res.Error), Status: res.Status,
		RedirectedTo: strPtr(res.RedirectedTo), Items: []PreviewItem{}}
	p := res.Parsed
	if p == nil {
		return out
	}
	out.Title = strPtr(articles.CleanText(p.Title, 120))
	out.Count = len(p.Entries)
	for i, e := range p.Entries {
		if i == previewItems {
			break
		}
		title := articles.CleanText(e.Title, 160)
		if title == "" {
			title = "Untitled"
		}
		it := PreviewItem{Title: title}
		if e.Published != 0 {
			pub := e.Published
			it.Published = &pub
		}
		out.Items = append(out.Items, it)
	}
	if len(p.Entries) == 0 {
		out.OK = false
		out.Error = strPtr("The feed loaded but contains no articles.")
	}
	return out
}
