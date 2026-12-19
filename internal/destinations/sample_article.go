package destinations

import (
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// SampleArticle is the message Send test posts from the forms.
func SampleArticle(label, username string) Article {
	return Article{
		Title:     "Hot Off The PRSS is connected",
		Summary:   "New articles for " + pyvalue.Cut(label, 80) + " will appear here.",
		Published: storage.Now(),
		FeedName:  "Test sent by " + username,
	}
}
