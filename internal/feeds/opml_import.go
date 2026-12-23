package feeds

import (
	"encoding/xml"
	"io"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/feedparse"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Importing feeds from an OPML file exported by any feed reader. Go's XML
// decoder does not expand entities defined in the file or load external
// ones, so a crafted file can not exhaust memory or read files.

// MaxImport is the most feeds read from one file.
const MaxImport = 500

const opmlNameLimit = 120

// FoundFeed is one feed in an OPML file.
type FoundFeed struct {
	Name string
	URLs []string
}

type inOutline struct {
	Text     string      `xml:"text,attr"`
	Title    string      `xml:"title,attr"`
	XMLURL   string      `xml:"xmlUrl,attr"`
	PrssFeed string      `xml:"prssFeed,attr"`
	Children []inOutline `xml:"outline"`
}

type inDoc struct {
	XMLName xml.Name
	Body    *struct {
		Outlines []inOutline `xml:"outline"`
	} `xml:"body"`
}

func outlineName(o inOutline, url string) string {
	name := strings.TrimSpace(o.Title)
	if name == "" {
		name = strings.TrimSpace(o.Text)
	}
	if name = pyvalue.Cut(name, opmlNameLimit); name == "" {
		name = httpurl.Host(url)
	}
	return name
}

func walk(list []inOutline, out *[]FoundFeed) {
	for _, o := range list {
		u := strings.TrimSpace(o.XMLURL)
		switch {
		case u != "":
			*out = append(*out, FoundFeed{outlineName(o, u), []string{u}})
		case o.PrssFeed == "1":
			var urls []string
			seen := map[string]bool{}
			for _, c := range o.Children {
				cu := strings.TrimSpace(c.XMLURL)
				if cu != "" && !seen[cu] && len(urls) < config.MaxSources {
					seen[cu] = true
					urls = append(urls, cu)
				}
			}
			if len(urls) > 0 {
				*out = append(*out, FoundFeed{outlineName(o, urls[0]), urls})
			}
		default:
			walk(o.Children, out) // a folder from another reader
		}
	}
}

// ParseOPML reads the feeds in file order. Desktop readers write the file in
// whatever encoding their system uses, so it is decoded like a feed first.
func ParseOPML(data []byte) ([]FoundFeed, error) {
	var doc inDoc
	d := xml.NewDecoder(strings.NewReader(feedparse.Text(data)))
	d.Strict = true
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil } // already decoded
	if err := d.Decode(&doc); err != nil {
		return nil, &users.ActionError{Msg: "That file is not valid OPML (" + err.Error() + ")."}
	}
	if doc.XMLName.Local != "opml" || doc.Body == nil {
		return nil, &users.ActionError{Msg: "That file has no OPML body, so it is not an OPML export."}
	}
	var found []FoundFeed
	walk(doc.Body.Outlines, &found)
	var out []FoundFeed
	for _, f := range found {
		var urls []string
		for _, u := range f.URLs {
			if httpurl.IsHTTP(u) {
				urls = append(urls, u)
			}
		}
		if len(urls) > 0 {
			f.URLs = urls
			out = append(out, f)
		}
	}
	return out, nil
}

// ImportFeeds adds the feeds whose address is not already used. dests are
// full destinations chosen on the server. digest, when set, makes them
// daily digests. Returns (added, skipped).
func ImportFeeds(found []FoundFeed, dests []destinations.Destination, interval int, active, digest bool) (int, int, error) {
	added, skipped := 0, 0
	err := config.Edit(func(cfg *config.Config) error {
		known := map[string]bool{}
		for _, f := range cfg.Feeds {
			for _, u := range f.URLs() {
				known[u] = true
			}
		}
		for i, ff := range found {
			if i == MaxImport {
				break
			}
			dup := false
			for _, u := range ff.URLs {
				dup = dup || known[u]
			}
			if dup {
				skipped++
				continue
			}
			for _, u := range ff.URLs {
				known[u] = true
			}
			hooks := make([]any, len(dests))
			for j, d := range dests {
				hooks[j] = d.AsMap()
			}
			extra := make([]any, 0, len(ff.URLs)-1)
			for _, u := range ff.URLs[1:] {
				extra = append(extra, u)
			}
			m := map[string]any{"id": users.NewUUID(), "name": ff.Name, "url": ff.URLs[0], "extra_urls": extra,
				"update_interval": interval, "active": active, "webhooks": hooks,
				"alert_enabled": true, "alert_after": cfg.Alerts.DefaultAfter}
			if digest {
				m["mode"], m["digest_every"] = "digest", config.DefaultDigestEvery
			}
			if f, ok := config.FeedFromMap(m, cfg.Alerts.DefaultAfter); ok {
				cfg.Feeds = append(cfg.Feeds, f)
				added++
			}
		}
		return nil
	})
	return added, skipped + max(0, len(found)-MaxImport), err
}
