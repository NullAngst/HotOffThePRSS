package scheduler_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/scheduler"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/testsite"
)

// Articles that could not be delivered must go out later, and a destination
// that turns them down must show up as failing.

// feedWithETag serves items the way most sites do: with an ETag that only
// changes when the content does, and 304 for a client that has it.
func feedWithETag(site *testsite.Site, path string, items func() []testsite.Item) {
	site.Hook(path, func(w http.ResponseWriter, r *http.Request) {
		tag := fmt.Sprintf(`"%d"`, len(items()))
		w.Header().Set("ETag", tag)
		if r.Header.Get("If-None-Match") == tag {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write(testsite.RSS(items()))
	})
}

func TestFailedPostIsRetriedWhenTheFeedDidNotChange(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1"}}}
	feedWithETag(site, "/f", l.get)
	var down atomic.Bool
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(500)
			return
		}
		site.Record(r)
		w.WriteHeader(204)
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	down.Store(true)
	l.add(testsite.Item{Title: "New", GUID: "2"})
	check(t, f, 2)
	down.Store(false)
	check(t, f, 2)
	if titles(site) != "New" {
		t.Fatalf("after the destination came back: got %q", titles(site))
	}
}

func TestArticlesLeftByAStopGoOutAfterTheRestart(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1"}}}
	feedWithETag(site, "/f", l.get)
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		site.Record(r)
		w.WriteHeader(204)
		scheduler.New().Stop() // docker stop while the first article is on its way
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.add(testsite.Item{Title: "A", GUID: "2", Date: now.Add(-3 * time.Minute)}, testsite.Item{Title: "B", GUID: "3", Date: now.Add(-2 * time.Minute)})
	check(t, f, 1)
	scheduler.ResetStop()
	check(t, f, 1)
	scheduler.ResetStop()
	if titles(site) != "A|B" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestStopDoesNotWaitOutARateLimitOrLoseTheArticle(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1"}}}
	site.Feed("/f", l.get)
	var limited atomic.Bool
	limited.Store(true)
	asked := make(chan struct{}, 8)
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		if limited.Load() {
			asked <- struct{}{}
			w.WriteHeader(429)
			w.Write([]byte(`{"retry_after": 30}`))
			return
		}
		site.Record(r)
		w.WriteHeader(204)
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.add(testsite.Item{Title: "New", GUID: "2"})
	db, _ := storage.DB()
	_ = state.UpdateFeedState(db, f.ID, state.Fields{"force_requested": storage.Now()})
	s := scheduler.New()
	go s.Run()
	<-asked
	s.Stop()
	select {
	case <-s.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting out the rate limit 5 seconds after the stop")
	}
	limited.Store(false)
	scheduler.ResetStop()
	check(t, f, 1)
	if titles(site) != "New" {
		t.Fatalf("after the restart: got %q", titles(site))
	}
}

func TestRefusedPostsShowAsADeliveryProblem(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	var refuse atomic.Bool
	refuse.Store(true)
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		if refuse.Load() {
			w.WriteHeader(405)
			return
		}
		w.WriteHeader(204)
	})
	save(t, site, nil, nil, nil)
	checkF1(t, 1)
	l.add(testsite.Item{Title: "A", GUID: "1"}, testsite.Item{Title: "B", GUID: "2"})
	checkF1(t, 1)
	s := st(t)
	if s.LastPostOK == nil || *s.LastPostOK != 0 || !strings.Contains(*s.LastPostStatus, "Refused the post (405)") || s.DeliveryErrorSince == nil {
		t.Fatalf("a destination that refused every post looks fine: %v %v", *s.LastPostStatus, s.DeliveryErrorSince)
	}
	refuse.Store(false)
	l.add(testsite.Item{Title: "C", GUID: "3"})
	checkF1(t, 1)
	if s = st(t); *s.LastPostOK != 1 || s.DeliveryErrorSince != nil {
		t.Fatalf("did not recover: %+v", s)
	}
}

func TestInternalErrorsCountTowardAnAlert(t *testing.T) {
	site := setup(t)
	site.Feed("/f", func() []testsite.Item { return nil })
	save(t, site, nil, map[string]any{"destinations": []any{map[string]any{"type": "webhook", "label": "ops", "url": site.URL("/alerts")}}},
		map[string]any{"alert_after": 600})
	db, _ := storage.DB()
	if _, err := db.Exec("DROP TABLE source_state"); err != nil {
		t.Fatal(err)
	}
	run := func() {
		_ = state.UpdateFeedState(db, "f1", state.Fields{"force_requested": storage.Now()})
		s := scheduler.New()
		go s.Run()
		for i := 0; i < 100 && (st(t).ForceRequested != nil || st(t).CheckingSince != nil); i++ {
			time.Sleep(20 * time.Millisecond)
		}
		s.Stop()
		<-s.Done()
		scheduler.ResetStop()
	}
	run()
	if st(t).ErrorSince == nil {
		t.Fatal("the problem is not listed on the Alerts page")
	}
	setState(t, "error_since", storage.Now()-700)
	run()
	if got := site.Titles("/alerts"); len(got) != 1 || got[0] != "Feed problem: Test" {
		t.Fatalf("alerts: %q", got)
	}
}

func TestReturningToADigestStartsANewWindow(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	digest := map[string]any{"mode": "digest", "digest_every": 86400}
	save(t, site, nil, nil, digest)
	checkF1(t, 1)
	setState(t, "last_digest", storage.Now()-5*86400)
	save(t, site, nil, nil, nil)
	checkF1(t, 1)
	save(t, site, nil, nil, digest)
	l.add(testsite.Item{Title: "Story", GUID: "1"})
	checkF1(t, 1)
	if got := digestTitles(site); len(got) != 0 {
		t.Fatalf("a daily digest was sent on its first check: %v", got)
	}
}

// Services limit a message in bytes, and most of the world's scripts take
// two or three bytes per character.
func TestDigestsStayUnderByteLimits(t *testing.T) {
	for _, c := range []struct {
		hook  map[string]any
		limit int
		size  func(p testsite.Post) int
	}{
		{map[string]any{"type": "ntfy", "url": "/topic"}, 4096,
			func(p testsite.Post) int { return len(fmt.Sprint(p.Body["message"])) }},
		{map[string]any{"type": "matrix", "url": "", "target": "!room:x.test", "token": "t"}, 60000,
			func(p testsite.Post) int {
				return len(fmt.Sprint(p.Body["body"])) + len(fmt.Sprint(p.Body["formatted_body"]))
			}},
	} {
		site := setup(t)
		c.hook["url"] = site.URL(c.hook["url"].(string))
		l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
		site.Feed("/f", l.get)
		save(t, site, c.hook, nil, map[string]any{"mode": "digest", "digest_every": 3600})
		checkF1(t, 1)
		for i := 0; i < 300; i++ {
			l.add(testsite.Item{Title: fmt.Sprint(strings.Repeat("新聞の見出し", 10), i, "."), GUID: fmt.Sprint("n", i), Link: fmt.Sprint("https://ex.test/", i)})
		}
		checkF1(t, 1)
		setState(t, "last_digest", storage.Now()-4000)
		checkF1(t, 10)
		all := ""
		for _, p := range site.Posts("") {
			if n := c.size(p); n > c.limit {
				t.Fatalf("%s: a digest part of %d bytes", c.hook["type"], n)
			}
			all += fmt.Sprint(p.Body)
		}
		for i := 0; i < 300; i++ {
			if !strings.Contains(all, fmt.Sprint("見出し", i, ".")) {
				t.Fatalf("%s: headline %d is missing", c.hook["type"], i)
			}
		}
	}
}
