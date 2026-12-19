package articles_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/feedparse"
)

// testdata/expected.json holds what the last Python release made of each
// feed in testdata/feeds (make_golden.py). Ids and aliases decide whether
// an article was already posted, so they must match exactly.

type goldenEntry struct {
	AID       string   `json:"aid"`
	Aliases   []string `json:"aliases"`
	Title     string   `json:"title"`
	Link      string   `json:"link"`
	Summary   string   `json:"summary"`
	Image     string   `json:"image"`
	Published int64    `json:"published"`
}

type goldenFeed struct {
	ContentType string        `json:"content_type"`
	IsFeed      bool          `json:"is_feed"`
	Title       string        `json:"title"`
	Entries     []goldenEntry `json:"entries"`
}

// textDiffers lists feeds whose text deliberately differs from what Python
// produced. Ids, aliases, links and dates must still match.
var textDiffers = map[string]string{
	// feedparser kept control characters such as \x01 in titles; they are
	// dropped here, which only changes what the post shows.
	"control_chars.xml": "control characters are dropped",
}

func TestFeedsMatchThePythonRelease(t *testing.T) {
	b, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden map[string]goldenFeed
	if err := json.Unmarshal(b, &golden); err != nil {
		t.Fatal(err)
	}
	for name, want := range golden {
		t.Run(name, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join("testdata/feeds", name))
			if err != nil {
				t.Fatal(err)
			}
			f, err := feedparse.Parse(body, want.ContentType)
			isFeed := err == nil && (len(f.Entries) > 0 || f.Version != "")
			if isFeed != want.IsFeed {
				t.Fatalf("is a feed: %v, Python said %v", isFeed, want.IsFeed)
			}
			if !isFeed {
				return
			}
			if got := articles.CleanText(f.Title, 120); got != want.Title {
				t.Errorf("feed title %q, want %q", got, want.Title)
			}
			if len(f.Entries) != len(want.Entries) {
				t.Fatalf("%d entries, want %d", len(f.Entries), len(want.Entries))
			}
			for i, e := range f.Entries {
				a := articles.Build("Feed", e, e.Published, "")
				got := goldenEntry{AID: articles.EntryID(e), Aliases: articles.EntryAliases(e, e.Published), Title: a.Title,
					Link: a.Link, Summary: a.Summary, Image: a.Image, Published: int64(e.Published)}
				w := want.Entries[i]
				if len(w.Aliases) == 0 {
					w.Aliases = nil
				}
				if _, ok := textDiffers[name]; ok {
					got.Title, got.Summary, w.Title, w.Summary = "", "", "", ""
				}
				if !reflect.DeepEqual(got, w) {
					t.Errorf("entry %d:\n got  %+v\n want %+v", i, got, w)
				}
			}
		})
	}
}
