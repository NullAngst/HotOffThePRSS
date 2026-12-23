package feedparse

import (
	"strings"
	"testing"
)

func broken(items string) string {
	return `<?xml version="1.0"?><rss version="2.0"><channel><title>T</title>` + items + `</channel></rss>`
}

func rssItem(id, title, extra string) string {
	return `<item><title>` + title + `</title><link>https://ex.test/` + id + `</link><guid isPermaLink="false">` + id +
		`</guid><pubDate>Tue, 22 Dec 2026 01:00:00 GMT</pubDate>` + extra + `</item>`
}

// One bad character in one article must not hide every article after it.
func TestBrokenMarkupDoesNotEndTheFeed(t *testing.T) {
	last := rssItem("3", "Last", "")
	for name, c := range map[string]struct{ items, title string }{
		"less-than in a title":      {rssItem("1", "First", "") + rssItem("2", "Rust < Go", "") + last, "Rust < Go"},
		"heart in a title":          {rssItem("1", "First", "") + rssItem("2", "I <3 this", "") + last, "I <3 this"},
		"less-than before a word":   {rssItem("1", "First", "") + rssItem("2", "a <b and c", "") + last, "a <b and c"},
		"next to CDATA":             {rssItem("1", "<![CDATA[First <i>x</i> < y]]>", "") + rssItem("2", "x < y", "") + last, "x < y"},
		"attribute without quotes":  {rssItem("1", "First", "") + rssItem("2", "Pic", `<enclosure url=https://ex.test/a.jpg type=image/jpeg />`) + last, "Pic"},
		"less-than in an attribute": {rssItem("1", "First", "") + rssItem("2", "Pic", `<enclosure url="https://ex.test/a.jpg" title="a < b" type="image/jpeg"/>`) + last, "Pic"},
		"dashes in a comment":       {rssItem("1", "First", "") + `<!-- a -- b -->` + rssItem("2", "After", "") + last, "After"},
	} {
		f, err := Parse([]byte(broken(c.items)), "application/rss+xml")
		if err != nil || len(f.Entries) != 3 {
			n := 0
			if f != nil {
				n = len(f.Entries)
			}
			t.Errorf("%s: %d entries, %v", name, n, err)
			continue
		}
		e := f.Entries[1]
		if e.ID != "2" || e.Title != c.title || e.Published == 0 || f.Entries[2].ID != "3" {
			t.Errorf("%s: %+v", name, e)
		}
		if strings.Contains(c.items, ".jpg") && (len(e.Enclosures) != 1 || e.Enclosures[0].Href != "https://ex.test/a.jpg") {
			t.Errorf("%s: enclosures %v", name, e.Enclosures)
		}
	}
}

// A document cut off in the middle of an article: that article may lack its
// id or date, so posting it now would post it again once it is complete.
func TestUnfinishedArticleIsLeftOut(t *testing.T) {
	whole := broken(rssItem("1", "First", "") + rssItem("2", "Second", ""))
	cut := whole[:strings.LastIndex(whole, "<guid")]
	f, err := Parse([]byte(cut), "application/rss+xml")
	if err != nil || len(f.Entries) != 1 || f.Entries[0].ID != "1" {
		t.Fatalf("%v %v", f, err)
	}
}
