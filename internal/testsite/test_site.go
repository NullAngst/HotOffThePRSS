// Package testsite is a local web server for tests: it serves feeds and
// records what destinations receive.
package testsite

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// Item is one article in a served feed.
type Item struct {
	GUID    string
	Title   string
	Link    string
	Summary string
	Date    time.Time // zero for undated
}

// Post is one request a destination received.
type Post struct {
	Path string
	Body map[string]any
}

// Site serves feeds and receives posts.
type Site struct {
	Server *httptest.Server
	mu     sync.Mutex
	feeds  map[string]func() (string, []byte)
	hooks  map[string]func(w http.ResponseWriter, r *http.Request)
	posts  []Post
}

// New starts a site; Close stops it.
func New() *Site {
	s := &Site{feeds: map[string]func() (string, []byte){}, hooks: map[string]func(http.ResponseWriter, *http.Request){}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Close stops the server.
func (s *Site) Close() { s.Server.Close() }

// URL is the full address of a path on the site.
func (s *Site) URL(path string) string { return s.Server.URL + path }

func (s *Site) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	feed, isFeed := s.feeds[r.URL.Path]
	hook, isHook := s.hooks[r.URL.Path]
	s.mu.Unlock()
	switch {
	case isFeed && r.Method == "GET":
		ctype, body := feed()
		w.Header().Set("Content-Type", ctype)
		w.Write(body)
	case isHook:
		hook(w, r)
	case r.Method == "POST" || r.Method == "PUT":
		s.record(r)
		w.WriteHeader(204)
	default:
		http.NotFound(w, r)
	}
}

func (s *Site) record(r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(b, &body)
	s.mu.Lock()
	s.posts = append(s.posts, Post{r.URL.Path, body})
	s.mu.Unlock()
}

// Feed serves RSS at path with the items items() returns on each request.
func (s *Site) Feed(path string, items func() []Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.feeds[path] = func() (string, []byte) { return "application/rss+xml", RSS(items()) }
}

// Raw serves fixed content at path.
func (s *Site) Raw(path, contentType string, body func() []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.feeds[path] = func() (string, []byte) { return contentType, body() }
}

// Hook replaces the default receiver at path.
func (s *Site) Hook(path string, h func(w http.ResponseWriter, r *http.Request)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks[path] = h
}

// Record stores a post, for custom hooks that also accept it.
func (s *Site) Record(r *http.Request) { s.record(r) }

// Posts returns what was received, optionally only at one path.
func (s *Site) Posts(path string) []Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Post
	for _, p := range s.posts {
		if path == "" || p.Path == path {
			out = append(out, p)
		}
	}
	return out
}

// Titles are the "title" fields of what path received (Discord embeds
// included).
func (s *Site) Titles(path string) []string {
	var out []string
	for _, p := range s.Posts(path) {
		if t, ok := p.Body["title"].(string); ok {
			out = append(out, t)
			continue
		}
		if e, ok := p.Body["embeds"].([]any); ok && len(e) > 0 {
			if m, ok := e[0].(map[string]any); ok {
				out = append(out, fmt.Sprint(m["title"]))
			}
		}
	}
	return out
}

// Reset forgets every post.
func (s *Site) Reset() {
	s.mu.Lock()
	s.posts = nil
	s.mu.Unlock()
}

func esc(t string) string {
	var b strings.Builder
	for _, r := range t {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// RSS renders items as an RSS 2.0 feed.
func RSS(items []Item) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><rss version="2.0"><channel><title>Test feed</title><link>http://example.test/</link><description>t</description>`)
	for _, it := range items {
		b.WriteString("<item><title>" + esc(it.Title) + "</title>")
		if it.Link != "" {
			b.WriteString("<link>" + esc(it.Link) + "</link>")
		}
		if it.GUID != "" {
			b.WriteString(`<guid isPermaLink="false">` + esc(it.GUID) + "</guid>")
		}
		if !it.Date.IsZero() {
			b.WriteString("<pubDate>" + it.Date.UTC().Format(time.RFC1123Z) + "</pubDate>")
		}
		if it.Summary != "" {
			b.WriteString("<description>" + esc(it.Summary) + "</description>")
		}
		b.WriteString("</item>")
	}
	b.WriteString("</channel></rss>")
	return []byte(b.String())
}

// Atom renders items as an Atom feed.
func Atom(items []Item) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?><feed xmlns="http://www.w3.org/2005/Atom"><title>B</title>`)
	for _, it := range items {
		b.WriteString(`<entry><title type="html">` + esc(it.Title) + `</title><link href="` + esc(it.Link) + `"/><id>` +
			esc(it.GUID) + "</id><updated>" + it.Date.UTC().Format("2006-01-02T15:04:05Z") + "</updated></entry>")
	}
	b.WriteString("</feed>")
	return []byte(b.String())
}
