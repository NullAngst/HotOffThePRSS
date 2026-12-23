// Package feedparse reads RSS 0.9x/2.0, RSS 1.0 (RDF) and Atom feeds.
//
// It follows the rules of Python's feedparser, which every earlier version
// used, wherever they decide what an article is remembered by: which element
// gives the id, which link counts, which title wins, how dates and text are
// read. An article that keeps its id across the switch to this program is
// not posted again. Tests compare it with feedparser on a set of real-world
// feed shapes.
package feedparse

import (
	"encoding/xml"
	"errors"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Media is a media:content element.
type Media struct{ URL, Medium, Type string }

// Enclosure is a link with rel="enclosure".
type Enclosure struct{ Href, Type string }

// Entry is one article, with the fields feedparser would have produced.
type Entry struct {
	ID           string
	Link         string
	Title        string
	Summary      string
	Published    float64 // published, else updated, else created; 0 when none
	Thumbnails   []string
	MediaContent []Media
	Enclosures   []Enclosure

	subtitle                               string
	hasID, hasLink, hasSummary, hasContent bool
	idDepth, titleDepth, summaryDepth      int
	titleLocked                            int // depth of the title that may not be replaced, -1 none
	dates                                  [3]*float64
	dateSeen                               [3]bool
}

// Feed is a parsed document.
type Feed struct {
	Version string // empty when the document is not a feed
	Title   string
	Entries []*Entry
}

// ErrNotFeed means the document is not XML at all.
var ErrNotFeed = errors.New("not a feed")

// namespaces maps namespace addresses to the prefixes feedparser used. The
// RSS and Atom namespaces map to no prefix.
var namespaces = map[string]string{
	"": "", "http://backend.userland.com/rss": "", "http://blogs.law.harvard.edu/tech/rss": "",
	"http://purl.org/rss/1.0/": "", "http://my.netscape.com/rdf/simple/0.9/": "",
	"http://purl.org/atom/ns#": "", "http://www.w3.org/2005/Atom": "",
	"http://purl.org/rss/1.0/modules/rss091#": "", "http://example.com/newformat#": "",
	"http://example.com/necho": "", "http://purl.org/echo/": "", "uri/of/echo/namespace#": "",
	"http://purl.org/pie/":                        "",
	"http://purl.org/rss/1.0/modules/content/":    "content",
	"http://purl.org/dc/elements/1.1/":            "dc",
	"http://purl.org/dc/terms/":                   "dcterms",
	"http://www.itunes.com/dtds/podcast-1.0.dtd":  "itunes",
	"http://example.com/dtds/podcast-1.0.dtd":     "itunes",
	"http://search.yahoo.com/mrss":                "media",
	"http://search.yahoo.com/mrss/":               "media",
	"http://www.w3.org/1999/02/22-rdf-syntax-ns#": "rdf",
	"http://www.w3.org/1999/xhtml":                "xhtml",
	"http://www.w3.org/xml/1998/namespace":        "xml",
}

func init() {
	lower := make(map[string]string, len(namespaces))
	for k, v := range namespaces {
		lower[strings.ToLower(k)] = v
	}
	namespaces = lower
}

// knownPrefixes is used when a document uses a prefix without declaring it.
var knownPrefixes = map[string]bool{"content": true, "dc": true, "dcterms": true, "itunes": true,
	"media": true, "rdf": true, "xhtml": true, "xml": true, "atom": true}

func elementKey(n xml.Name) string {
	local := strings.ToLower(n.Local)
	space := strings.ToLower(n.Space)
	if strings.Contains(space, "backend.userland.com/rss") {
		space = ""
	}
	prefix, ok := namespaces[space]
	if !ok {
		switch {
		case space == "atom":
			prefix = ""
		case knownPrefixes[space]:
			prefix = space
		default:
			prefix = "?"
		}
	}
	if prefix == "" {
		return local
	}
	return prefix + ":" + local
}

// frame is one open element.
type frame struct {
	key   string
	local string
	base  string
}

// capture collects the text of one element.
type capture struct {
	field string // title, link, id, summary, content, published, updated, created, thumb, feedtitle
	depth int
	buf   strings.Builder
	ctype string
	perma bool // guid acts as link
	base  string
}

var (
	upperHexRef = regexp.MustCompile(`&#X([0-9A-Fa-f]+);`)
	ampEntity   = regexp.MustCompile(`&([A-Za-z0-9_]+);`)
	uriFixer    = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+,\-.]*://)(/*)(.*?)`)
	htmlTypes   = map[string]bool{"text/html": true, "application/xhtml+xml": true}
	contentType = map[string]string{"text": "text/plain", "html": "text/html", "xhtml": "application/xhtml+xml"}
)

func mapType(t string) string {
	t = strings.ToLower(t)
	if m, ok := contentType[t]; ok {
		return m
	}
	return t
}

// resolve is feedparser's resolve_uri: fix "scheme:////host", then join with
// xml:base when there is one.
func resolve(base, ref string) string {
	ref = uriFixer.ReplaceAllString(ref, "$1$3")
	if base == "" {
		return ref
	}
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	r, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	return b.ResolveReference(r).String()
}

func attrMap(se xml.StartElement) map[string]string {
	m := make(map[string]string, len(se.Attr))
	for _, a := range se.Attr {
		k := strings.ToLower(a.Name.Local)
		space := strings.ToLower(a.Name.Space)
		if p, ok := namespaces[space]; ok && p != "" {
			k = p + ":" + k
		} else if space == "xml" || space == "rdf" || space == "xmlns" {
			k = space + ":" + k
		}
		v := a.Value
		if k == "rel" || k == "type" {
			v = strings.ToLower(v)
		}
		m[k] = v
	}
	return m
}

func escapeText(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func writeStartTag(b *strings.Builder, se xml.StartElement) {
	b.WriteString("<" + se.Name.Local)
	for _, a := range se.Attr {
		if a.Name.Space == "xmlns" || a.Name.Local == "xmlns" {
			continue
		}
		b.WriteString(" " + a.Name.Local + `="` + escapeText(a.Value) + `"`)
	}
	b.WriteString(">")
}

// Parse reads a feed. contentType is the HTTP Content-Type, used for the
// character set.
func Parse(body []byte, contentType string) (*Feed, error) {
	text, enc := decodeBody(body, contentType)
	text = upperHexRef.ReplaceAllString(validXML(text), "&#x$1;")
	p, err := parseText(text, enc)
	if err != nil {
		// Broken markup ended the document early. Keep whichever attempt
		// found more articles.
		if again, err2 := parseText(repairMarkup(text), enc); err2 == nil || len(again.feed.Entries) > len(p.feed.Entries) {
			p, err = again, err2
		}
	}
	if p.root == "" && err != nil {
		return nil, ErrNotFeed
	}
	return p.feed, nil
}

func parseText(text, enc string) (*parser, error) {
	d := xml.NewDecoder(strings.NewReader(text))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	p := &parser{feed: &Feed{}, enc: enc}
	err := p.run(d)
	if n := len(p.feed.Entries); err != nil && p.entry != nil && n > 0 {
		// The article it broke off in may lack its id or date. Posted like
		// that, it would be posted again once it is complete.
		p.feed.Entries = p.feed.Entries[:n-1]
	}
	return p, err
}

type parser struct {
	feed        *Feed
	enc         string
	root        string
	stack       []frame
	entry       *Entry
	entryDepth  int
	sourceDepth int // inside <source> of an entry, 0 when not
	imageDepth  int
	cap         *capture
	feedTitleAt int
	atom10      bool
}

func (p *parser) depth() int { return len(p.stack) }

func (p *parser) base() string {
	if len(p.stack) == 0 {
		return ""
	}
	return p.stack[len(p.stack)-1].base
}

func (p *parser) run(d *xml.Decoder) error {
	p.feedTitleAt = -1
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			p.start(t)
		case xml.EndElement:
			p.end(t)
		case xml.CharData:
			if p.cap != nil {
				if p.depth() > p.cap.depth {
					p.cap.buf.WriteString(escapeText(string(t)))
				} else {
					p.cap.buf.Write(t)
				}
			}
		}
	}
}

func (p *parser) start(se xml.StartElement) {
	key := elementKey(se.Name)
	attrs := attrMap(se)
	base := p.base()
	if b, ok := attrs["xml:base"]; ok {
		base = resolve(base, b)
	}
	if p.root == "" {
		p.setVersion(key, attrs)
		p.atom10 = key == "feed" && strings.EqualFold(se.Name.Space, "http://www.w3.org/2005/Atom")
	}
	p.stack = append(p.stack, frame{key: key, local: se.Name.Local, base: base})
	depth := p.depth()

	if p.cap != nil { // markup inside a text element is kept as markup
		writeStartTag(&p.cap.buf, se)
		return
	}
	if key == "item" || key == "entry" {
		p.entry = &Entry{idDepth: -1, titleDepth: -1, summaryDepth: -1, titleLocked: -1}
		p.entryDepth = depth
		p.feed.Entries = append(p.feed.Entries, p.entry)
		if id := attrs["rdf:about"]; id != "" {
			p.entry.ID = id
			p.entry.hasID = true
		}
		return
	}
	if p.entry == nil {
		if (key == "title" || key == "dc:title") && depth <= 3 && p.feedTitleAt < 0 {
			p.cap = &capture{field: "feedtitle", depth: depth}
		}
		return
	}
	if p.sourceDepth > 0 {
		return
	}
	switch key {
	case "source":
		p.sourceDepth = depth
	case "image":
		p.imageDepth = depth
	case "title", "dc:title", "media:title":
		p.cap = &capture{field: "title", depth: depth, ctype: mapType(attrsDefault(attrs, "type", "text/plain"))}
	case "link":
		p.link(attrs, depth, base)
	case "guid", "id":
		p.cap = &capture{field: "id", depth: depth, perma: attrsDefault(attrs, "ispermalink", "true") == "true", base: base}
	case "subtitle", "itunes:subtitle":
		p.cap = &capture{field: "subtitle", depth: depth}
	case "description", "summary", "abstract", "itunes:summary", "media:description", "dc:description":
		def := "text/plain"
		if key == "description" || key == "media:description" || key == "dc:description" {
			def = "text/html"
		}
		p.cap = &capture{field: "summary", depth: depth, ctype: mapType(attrsDefault(attrs, "type", def))}
	case "content", "body", "xhtml:body":
		def := "text/plain"
		if key != "content" {
			def = "application/xhtml+xml"
		}
		p.entry.hasContent = true
		p.cap = &capture{field: "content", depth: depth, ctype: mapType(attrsDefault(attrs, "type", def))}
	case "content:encoded", "fullitem":
		p.entry.hasContent = true
		p.cap = &capture{field: "content", depth: depth, ctype: mapType(attrsDefault(attrs, "type", "text/html"))}
	case "pubdate", "published", "issued", "dcterms:issued":
		p.cap = &capture{field: "published", depth: depth}
	case "updated", "modified", "lastbuilddate", "dc:date", "dcterms:modified":
		p.cap = &capture{field: "updated", depth: depth}
	case "created", "dcterms:created":
		p.cap = &capture{field: "created", depth: depth}
	case "enclosure":
		href := attrs["href"]
		if href == "" {
			href = attrs["url"]
		}
		p.entry.Enclosures = append(p.entry.Enclosures, Enclosure{Href: href, Type: attrs["type"]})
	case "media:content":
		p.entry.MediaContent = append(p.entry.MediaContent, Media{URL: attrs["url"], Medium: attrs["medium"], Type: attrs["type"]})
	case "media:thumbnail":
		if u := attrs["url"]; u != "" {
			p.entry.Thumbnails = append(p.entry.Thumbnails, u)
		} else {
			p.cap = &capture{field: "thumb", depth: depth}
		}
	}
}

var scriptBlock = regexp.MustCompile(`(?is)<(script|style)\b[^>]*>.*?</(script|style)\s*>`)

func dropScripts(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	return scriptBlock.ReplaceAllString(s, "")
}

func attrsDefault(m map[string]string, k, def string) string {
	if v, ok := m[k]; ok {
		return v
	}
	return def
}

// link handles <link>: Atom style with href, or RSS style with text.
func (p *parser) link(attrs map[string]string, depth int, base string) {
	rel := attrsDefault(attrs, "rel", "alternate")
	typ := "text/html"
	if rel == "self" {
		typ = "application/atom+xml"
	}
	typ = attrsDefault(attrs, "type", typ)
	href, ok := attrs["href"]
	if !ok {
		href, ok = attrs["url"]
	}
	if !ok {
		p.cap = &capture{field: "link", depth: depth, base: base}
		return
	}
	href = resolve(base, href)
	if p.imageDepth == 0 && rel == "enclosure" {
		p.entry.Enclosures = append(p.entry.Enclosures, Enclosure{Href: href, Type: typ})
	}
	if rel == "alternate" && htmlTypes[mapType(typ)] {
		p.entry.Link = href
		p.entry.hasLink = true
	}
}

func (p *parser) setVersion(key string, attrs map[string]string) {
	p.root = key
	switch key {
	case "rss":
		v := strings.ReplaceAll(attrs["version"], ".", "")
		if v == "" {
			v = "20"
		}
		p.feed.Version = "rss" + v
	case "rdf:rdf":
		p.feed.Version = "rss10"
	case "feed":
		p.feed.Version = "atom"
	case "channel":
		p.feed.Version = "rss"
	}
}

func (p *parser) end(ee xml.EndElement) {
	depth := p.depth()
	if depth == 0 {
		return
	}
	if p.cap != nil && depth > p.cap.depth {
		p.cap.buf.WriteString("</" + ee.Name.Local + ">")
		p.stack = p.stack[:depth-1]
		return
	}
	if p.cap != nil && depth == p.cap.depth {
		p.finish(p.cap, depth)
		p.cap = nil
	}
	if p.entry != nil {
		switch depth {
		case p.sourceDepth:
			p.sourceDepth = 0
		case p.imageDepth:
			p.imageDepth = 0
		case p.entryDepth:
			p.closeEntry()
		}
	}
	p.stack = p.stack[:depth-1]
}

func (p *parser) closeEntry() {
	e := p.entry
	if e.Summary == "" {
		e.Summary = e.subtitle // feedparser's "description" falls back to the subtitle
	}
	for i := range e.dates {
		if e.dates[i] != nil {
			e.Published = *e.dates[i]
			break
		}
	}
	p.entry = nil
	p.entryDepth, p.sourceDepth, p.imageDepth = 0, 0, 0
}

// unwrapDiv removes a <div> that wraps all of an XHTML value, as feedparser
// did.
func unwrapDiv(s string) string {
	if !strings.HasPrefix(s, "<div") || !strings.HasSuffix(s, "</div>") || len(s) < 11 || (s[4] != '>' && s[4] != ' ') {
		return s
	}
	depth := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		closing := strings.HasPrefix(s[i:], "</")
		end := strings.IndexByte(s[i:], '>')
		if end < 0 {
			return s
		}
		if closing {
			depth--
			if depth == 0 {
				if i+end+1 == len(s) {
					return s[strings.IndexByte(s, '>')+1 : len(s)-6]
				}
				return s
			}
		} else if s[i+end-1] != '/' {
			depth++
		}
		i += end
	}
	return s
}

// finish stores a captured value the way feedparser's pop() did. Script and
// style blocks are dropped from HTML values, as feedparser's sanitizer did.
func (p *parser) finish(c *capture, depth int) {
	val := pyvalue.Strip(c.buf.String())
	if c.ctype == "application/xhtml+xml" && p.atom10 {
		val = pyvalue.Strip(unwrapDiv(val))
	}
	if c.field == "title" || c.field == "summary" || c.field == "content" {
		val = pyvalue.Strip(dropScripts(val))
	}
	val = fixText(val, p.enc)
	if c.field == "feedtitle" {
		if val != "" {
			p.feed.Title = val
			p.feedTitleAt = depth
		}
		return
	}
	e := p.entry
	if e == nil {
		return
	}
	switch c.field {
	case "title":
		if val == "" || (e.titleLocked > -1 && e.titleLocked <= depth) {
			return
		}
		if e.titleDepth < 0 || depth <= e.titleDepth {
			e.Title, e.titleDepth = val, depth
		}
		if p.stack[depth-1].key != "media:title" {
			e.titleLocked = depth
		}
	case "id":
		if val != "" && c.perma {
			val = resolve(c.base, val)
		}
		if e.idDepth < 0 || depth <= e.idDepth {
			e.ID, e.idDepth, e.hasID = val, depth, true
		}
		if c.perma && !e.hasLink {
			e.Link, e.hasLink = val, true
		}
	case "link":
		if p.imageDepth != 0 {
			return
		}
		if val != "" {
			val = resolve(c.base, val)
		}
		val = strings.ReplaceAll(val, "&amp;", "&")
		e.Link, e.hasLink = ampEntity.ReplaceAllString(val, "&$1"), true
	case "summary":
		switch {
		case !e.hasSummary:
			e.Summary, e.summaryDepth, e.hasSummary = val, depth, true
		case e.hasContent && depth <= e.summaryDepth:
			e.Summary, e.summaryDepth = val, depth
		case !e.hasContent:
			e.hasContent = true // a second summary is read as content
		}
	case "content":
		if (c.ctype == "text/plain" || htmlTypes[c.ctype]) && !e.hasSummary {
			e.Summary, e.hasSummary = val, true
			e.summaryDepth = 1 << 30
		}
	case "published", "updated", "created":
		i := map[string]int{"published": 0, "updated": 1, "created": 2}[c.field]
		if t, ok := ParseDate(val); ok {
			e.dates[i] = &t
		} else {
			e.dates[i] = nil
		}
	case "subtitle":
		if e.subtitle == "" {
			e.subtitle = val
		}
	case "thumb":
		if val != "" {
			e.Thumbnails = append(e.Thumbnails, val)
		}
	}
}
