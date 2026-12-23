package destinations_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

type received struct {
	mu    sync.Mutex
	posts []map[string]any
}

func (r *received) add(req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	r.mu.Lock()
	r.posts = append(r.posts, m)
	r.mu.Unlock()
}

// A client turns a POST into a GET when it follows a 301, 302 or 303. The
// page behind the redirect answers 200 and the article is gone.
func TestRedirectedPostIsNotReportedAsSent(t *testing.T) {
	for _, code := range []int{301, 307, 308} {
		var got received
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == "/old":
				http.Redirect(w, r, "/new/secret-token", code)
			case r.Method == "POST":
				got.add(r)
			}
		}))
		res := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL + "/old"}, destinations.Article{Title: "x"}, true)
		srv.Close()
		if res.OK != (len(got.posts) == 1) {
			t.Errorf("%d: said %+v, but %d post(s) arrived", code, res, len(got.posts))
		}
		if !res.OK && (res.Permanent || res.Uncertain || !strings.Contains(res.Message, "address") || strings.Contains(res.Message, "secret")) {
			t.Errorf("%d: %+v", code, res)
		}
	}
}

// The same when a proxy answers an http:// address with a temporary redirect
// to https://.
func TestUpgradeToHTTPSIsNotReportedAsSent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://"+r.Host+r.URL.Path, 302)
	}))
	defer srv.Close()
	res := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL + "/secret"}, destinations.Article{Title: "x"}, true)
	if res.OK || res.Permanent || res.Uncertain || !strings.Contains(res.Message, "https://127.0.0.1") || strings.Contains(res.Message, "secret") {
		t.Fatalf("%+v", res)
	}
}

// Google Apps Script accepts a post and answers with a redirect to a result
// page. Calling that a failure would post the article again every check.
func TestRedirectAfterAcceptingAPostIsSent(t *testing.T) {
	for _, code := range []int{302, 303} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" {
				http.Redirect(w, r, "/result", code)
			}
		}))
		res := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL + "/exec"}, destinations.Article{Title: "x"}, true)
		srv.Close()
		if !res.OK {
			t.Errorf("%d: %+v", code, res)
		}
	}
}

func TestTemplateLinksWithAnAtSignStillWork(t *testing.T) {
	a := destinations.Article{Title: "@everyone look", Link: "https://mastodon.test/@someone/123", FeedName: "F"}
	for _, kind := range []string{"discord", "mattermost"} {
		var got received
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got.add(r) }))
		destinations.SendArticle(destinations.Destination{Type: kind, URL: srv.URL, Template: "{title} {link}"}, a, true)
		srv.Close()
		text, _ := got.posts[0]["content"].(string)
		if text == "" {
			text, _ = got.posts[0]["text"].(string)
		}
		if strings.Contains(text, "@everyone") || strings.Contains(text, "@someone") {
			t.Errorf("%s: could ping: %q", kind, text)
		}
		if !strings.Contains(text, "https://mastodon.test/%40someone/123") {
			t.Errorf("%s: broken link: %q", kind, text)
		}
	}
}

func TestTemplateThatComesOutEmptyUsesTheUsualFormat(t *testing.T) {
	var got received
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got.add(r) }))
	defer srv.Close()
	res := destinations.SendArticle(destinations.Destination{Type: "discord", URL: srv.URL, Template: "{summary}"},
		destinations.Article{Title: "No summary", FeedName: "F"}, true)
	if !res.OK || len(got.posts) != 1 || got.posts[0]["embeds"] == nil {
		t.Fatalf("%+v %v", res, got.posts)
	}
}

func TestMatrixAliasThatMovedIsLookedUpAgain(t *testing.T) {
	var mu sync.Mutex
	room, hits := "!old:x", map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if strings.Contains(r.URL.Path, "/directory/room/") {
			json.NewEncoder(w).Encode(map[string]string{"room_id": room})
			return
		}
		id := strings.Split(strings.SplitN(r.URL.Path, "/rooms/", 2)[1], "/")[0]
		hits[id]++
		if id != room {
			w.WriteHeader(403)
		}
	}))
	defer srv.Close()
	d := destinations.Destination{Type: "matrix", URL: srv.URL, Target: "#news:x", Token: "t"}
	if res := destinations.SendArticle(d, destinations.Article{Title: "1"}, true); !res.OK {
		t.Fatal(res)
	}
	mu.Lock()
	room = "!new:x"
	mu.Unlock()
	destinations.SendArticle(d, destinations.Article{Title: "2"}, true)
	if res := destinations.SendArticle(d, destinations.Article{Title: "2"}, true); !res.OK || hits["!new:x"] != 1 {
		t.Fatalf("still posting to the old room: %+v %v", res, hits)
	}
}

func TestRequestTimeoutAnswerIsRetried(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(408) }))
	defer srv.Close()
	res := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL}, destinations.Article{Title: "x"}, true)
	if res.OK || res.Permanent || res.Uncertain {
		t.Fatalf("a request the server never got in full counts as handled: %+v", res)
	}
}
