package feeds

import (
	"encoding/xml"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
)

// OPML 2.0, the format every feed reader imports. A feed with one source is
// one outline. A feed with several is an outline holding one child per
// source, marked prssFeed="1" so importing it here rebuilds one feed; other
// readers see a folder. Destinations, cookies and other secrets are never
// written.

type opmlOutline struct {
	XMLName  xml.Name      `xml:"outline"`
	Type     string        `xml:"type,attr,omitempty"`
	Text     string        `xml:"text,attr"`
	Title    string        `xml:"title,attr"`
	XMLURL   string        `xml:"xmlUrl,attr,omitempty"`
	PrssFeed string        `xml:"prssFeed,attr,omitempty"`
	Children []opmlOutline `xml:"outline"`
}

type opmlDoc struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    struct {
		Title       string `xml:"title"`
		DateCreated string `xml:"dateCreated"`
	} `xml:"head"`
	Body struct {
		Outlines []opmlOutline `xml:"outline"`
	} `xml:"body"`
}

// ExportOPML writes every feed as OPML.
func ExportOPML(cfg *config.Config) ([]byte, error) {
	doc := opmlDoc{Version: "2.0"}
	doc.Head.Title = "Hot Off The PRSS feeds"
	doc.Head.DateCreated = time.Now().UTC().Format(time.RFC1123)
	for _, f := range cfg.Feeds {
		urls := f.URLs()
		if len(urls) == 1 {
			doc.Body.Outlines = append(doc.Body.Outlines, opmlOutline{Type: "rss", Text: f.Name, Title: f.Name, XMLURL: urls[0]})
			continue
		}
		g := opmlOutline{Text: f.Name, Title: f.Name, PrssFeed: "1"}
		for _, u := range urls {
			g.Children = append(g.Children, opmlOutline{Type: "rss", Text: f.Name, Title: f.Name, XMLURL: u})
		}
		doc.Body.Outlines = append(doc.Body.Outlines, g)
	}
	b, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), b...), nil
}
