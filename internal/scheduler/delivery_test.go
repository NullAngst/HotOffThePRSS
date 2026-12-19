package scheduler_test

import (
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/fetch"
	"github.com/NullAngst/HotOffThePRSS/internal/migrate"
	"github.com/NullAngst/HotOffThePRSS/internal/scheduler"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/testsite"
)

// End-to-end checks of the scheduler against a local feed and destination.
// Most are the ways an article could be posted twice, or never.

var now = time.Now()

func setup(t *testing.T) *testsite.Site {
	t.Helper()
	storage.CloseDB()
	storage.SetDataDir(t.TempDir())
	t.Cleanup(storage.CloseDB)
	if _, err := migrate.Initialize(); err != nil {
		t.Fatal(err)
	}
	scheduler.PostDelay, scheduler.PartDelay = 0, 0
	scheduler.ResetStop()
	site := testsite.New()
	t.Cleanup(site.Close)
	return site
}

type list struct {
	mu    sync.Mutex
	items []testsite.Item
}

func (l *list) get() []testsite.Item {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]testsite.Item{}, l.items...)
}

func (l *list) add(it ...testsite.Item) {
	l.mu.Lock()
	l.items = append(l.items, it...)
	l.mu.Unlock()
}

// makeFeed saves one feed with a generic webhook destination.
func makeFeed(t *testing.T, site *testsite.Site, paths []string, extra map[string]any) config.Feed {
	t.Helper()
	extraURLs := []any{}
	for _, p := range paths[1:] {
		extraURLs = append(extraURLs, site.URL(p))
	}
	m := map[string]any{"id": "feed-1", "name": "Test", "url": site.URL(paths[0]), "extra_urls": extraURLs,
		"update_interval": 300, "active": true,
		"webhooks": []any{map[string]any{"type": "webhook", "label": "hook", "url": site.URL("/hook")}}}
	for k, v := range extra {
		m[k] = v
	}
	cfg, _ := config.Normalize(map[string]any{"FEEDS": []any{m}})
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	return config.MustLoad().Feeds[0]
}

func check(t *testing.T, f config.Feed, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := scheduler.CheckFeed(f, config.Alerts{}); err != nil {
			t.Fatal(err)
		}
	}
}

func titles(site *testsite.Site) string { return strings.Join(site.Titles("/hook"), "|") }

func TestNewFeedPostsOnlyNewArticles(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1", Date: now.Add(-time.Hour)}}}
	site.Feed("/f", l.get)
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	if titles(site) != "" {
		t.Fatalf("seeding posted %q", titles(site))
	}
	l.add(testsite.Item{Title: "New", GUID: "2", Date: now.Add(-time.Minute)})
	check(t, f, 3)
	if titles(site) != "New" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestChangingTrackingParameterDoesNotRepost(t *testing.T) {
	site := setup(t)
	l := &list{}
	site.Feed("/f", func() []testsite.Item {
		var out []testsite.Item
		for _, it := range l.get() {
			it.Link += fmt.Sprintf("?utm_source=%d", rand.Int())
			out = append(out, it)
		}
		return out
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.add(testsite.Item{Title: "Story", Link: "https://www.ex.test/story/", Date: now.Add(-time.Minute)})
	check(t, f, 4)
	if titles(site) != "Story" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestChangingGUIDDoesNotRepost(t *testing.T) {
	site := setup(t)
	l := &list{}
	site.Feed("/f", func() []testsite.Item {
		var out []testsite.Item
		for _, it := range l.get() {
			it.GUID = fmt.Sprint(rand.Int())
			out = append(out, it)
		}
		return out
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.add(testsite.Item{Title: "Story", Link: "https://ex.test/s", Date: now.Add(-time.Minute)})
	check(t, f, 4)
	if titles(site) != "Story" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestReusedTitleAndLinkStillPost(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Deal of the day", Link: "https://ex.test/", GUID: "d1", Date: now.Add(-2 * time.Hour)}}}
	site.Feed("/f", l.get)
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.mu.Lock()
	l.items = []testsite.Item{{Title: "Deal of the day", Link: "https://ex.test/", GUID: "d2", Date: now.Add(-time.Minute)}}
	l.mu.Unlock()
	check(t, f, 2)
	if titles(site) != "Deal of the day" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestSlowDestinationIsNotPostedTwice(t *testing.T) {
	site := setup(t)
	old := destinations.HTTPTimeout
	destinations.HTTPTimeout = 300 * time.Millisecond
	defer func() { destinations.HTTPTimeout = old }()
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1"}}}
	site.Feed("/f", l.get)
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		site.Record(r)
		time.Sleep(700 * time.Millisecond)
		w.WriteHeader(204)
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.add(testsite.Item{Title: "New", GUID: "2"})
	check(t, f, 3)
	time.Sleep(800 * time.Millisecond)
	if titles(site) != "New" {
		t.Fatalf("got %q", titles(site))
	}
	db, _ := storage.DB()
	d, _ := state.RecentDeliveries(db, 1, 0)
	if len(d) != 1 || !strings.Contains(*d[0].Status, "not retried") {
		t.Fatalf("log: %+v", d)
	}
}

func TestServerErrorIsRetriedNextCheck(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1"}}}
	site.Feed("/f", l.get)
	var mu sync.Mutex
	answers, accepted := []int{500, 204}, 0
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		code := 204
		if len(answers) > 0 {
			code, answers = answers[0], answers[1:]
		}
		if code == 204 {
			accepted++
		}
		mu.Unlock()
		w.WriteHeader(code)
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	l.add(testsite.Item{Title: "New", GUID: "2"})
	check(t, f, 3)
	if accepted != 1 {
		t.Fatalf("accepted %d times", accepted)
	}
}

func TestSharedDestinationGetsArticleOnce(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Old", GUID: "1"}}}
	site.Feed("/a", l.get)
	site.Feed("/b", l.get)
	hook := map[string]any{"type": "webhook", "label": "hook", "url": site.URL("/hook")}
	var feeds []any
	for i, p := range []string{"/a", "/b"} {
		feeds = append(feeds, map[string]any{"id": fmt.Sprint("f", i), "name": fmt.Sprint("F", i), "url": site.URL(p),
			"update_interval": 300, "active": true, "webhooks": []any{hook}})
	}
	cfg, _ := config.Normalize(map[string]any{"FEEDS": feeds})
	_ = config.Save(cfg)
	cfg = config.MustLoad()
	for _, f := range cfg.Feeds {
		check(t, f, 1)
	}
	l.add(testsite.Item{Title: "New", GUID: "2"})
	var wg sync.WaitGroup
	for _, f := range cfg.Feeds {
		wg.Add(1)
		go func(f config.Feed) {
			defer wg.Done()
			_ = scheduler.CheckFeed(f, config.Alerts{})
		}(f)
	}
	wg.Wait()
	if titles(site) != "New" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestNewSourceBacklogIsNotPosted(t *testing.T) {
	site := setup(t)
	a := &list{items: []testsite.Item{{Title: "A1", GUID: "a1"}}}
	b := &list{items: []testsite.Item{{Title: "B1", GUID: "b1"}, {Title: "B2", GUID: "b2"}}}
	site.Feed("/a", a.get)
	site.Feed("/b", b.get)
	f := makeFeed(t, site, []string{"/a"}, nil)
	check(t, f, 1)
	f = makeFeed(t, site, []string{"/a", "/b"}, nil)
	check(t, f, 1)
	if titles(site) != "" {
		t.Fatalf("backlog posted: %q", titles(site))
	}
	b.add(testsite.Item{Title: "B3", GUID: "b3"})
	check(t, f, 1)
	if titles(site) != "B3" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestNewDestinationWaitsForEverySource(t *testing.T) {
	site := setup(t)
	a := &list{items: []testsite.Item{{Title: "A1", GUID: "a1"}}}
	b := []testsite.Item{{Title: "B1", GUID: "b1"}}
	var up sync.Map
	site.Feed("/a", a.get)
	site.Hook("/b", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := up.Load("b"); !ok {
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write(testsite.RSS(b))
	})
	f := makeFeed(t, site, []string{"/a", "/b"}, nil)
	check(t, f, 1)
	db, _ := storage.DB()
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM seeded").Scan(&n)
	if n != 0 {
		t.Fatal("seeded while a source was down")
	}
	up.Store("b", true)
	check(t, f, 2)
	if titles(site) != "" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestStaleSourceIsReseededNotReposted(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Undated", GUID: "u1"}}}
	site.Feed("/f", l.get)
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	db, _ := storage.DB()
	old := storage.Now() - 40*86400
	_, _ = db.Exec("UPDATE source_state SET last_parsed = ?", old)
	_, _ = db.Exec("UPDATE sent SET last_seen = ?", old)
	if err := state.PruneState(config.MustLoad()); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM sent").Scan(&n)
	if n != 0 {
		t.Fatal("memory was not pruned")
	}
	check(t, f, 2)
	if titles(site) != "" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestFullDownloadReplacesConditionalGetRegularly(t *testing.T) {
	site := setup(t)
	var mu sync.Mutex
	var seen []string
	site.Hook("/f", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("If-None-Match"))
		mu.Unlock()
		w.Header().Set("ETag", `"v1"`)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(304)
			return
		}
		w.Write(testsite.RSS([]testsite.Item{{Title: "A", GUID: "a"}}))
	})
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 2)
	if strings.Join(seen, ",") != `,"v1"` {
		t.Fatalf("requests: %q", seen)
	}
	db, _ := storage.DB()
	_, _ = db.Exec("UPDATE source_state SET last_parsed = ?", storage.Now()-6*3600-60)
	check(t, f, 1)
	if seen[len(seen)-1] != "" {
		t.Fatal("no full download after six hours")
	}
}

func TestTooManyNewArticlesAreCapped(t *testing.T) {
	site := setup(t)
	t.Setenv("PRSS_MAX_POSTS_PER_CHECK", "3")
	l := &list{}
	site.Feed("/f", l.get)
	f := makeFeed(t, site, []string{"/f"}, nil)
	check(t, f, 1)
	for i := 0; i < 6; i++ {
		l.add(testsite.Item{Title: fmt.Sprint("N", i), GUID: fmt.Sprint("n", i), Date: now.Add(time.Duration(-600+i) * time.Second)})
	}
	check(t, f, 2)
	if titles(site) != "N3|N4|N5" {
		t.Fatalf("got %q", titles(site))
	}
}

func TestDripFeedIsCutOff(t *testing.T) {
	site := setup(t)
	site.Hook("/drip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Header().Set("Content-Length", "100000")
		w.WriteHeader(200)
		for i := 0; i < 40; i++ {
			if _, err := w.Write([]byte(" ")); err != nil {
				return
			}
			w.(http.Flusher).Flush()
			time.Sleep(250 * time.Millisecond)
		}
	})
	start := time.Now()
	res := fetch.FetchFeed(site.URL("/drip"), fetch.Options{Timeout: 2 * time.Second})
	if time.Since(start) > 5*time.Second || !strings.Contains(res.Error, "Timed out") {
		t.Fatalf("took %s: %q", time.Since(start), res.Error)
	}
}

func TestOnlyPermanentRedirectsAreFlagged(t *testing.T) {
	site := setup(t)
	site.Hook("/new", func(w http.ResponseWriter, r *http.Request) {
		w.Write(testsite.RSS([]testsite.Item{{Title: "A", GUID: "a"}}))
	})
	for code, flagged := range map[int]bool{301: true, 308: true, 302: false, 307: false} {
		path := fmt.Sprint("/old", code)
		c := code
		site.Hook(path, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/new", c) })
		res := fetch.FetchFeed(site.URL(path), fetch.Options{})
		if res.Error != "" || (res.RedirectedTo == site.URL("/new")) != flagged {
			t.Fatalf("%d: %+v", code, res)
		}
	}
}

func TestDefaultUserAgentTracksTheDate(t *testing.T) {
	base := time.Date(2025, 1, 14, 0, 0, 0, 0, time.UTC)
	if ua := fetch.DefaultUserAgent(base); !strings.Contains(ua, "Chrome/132.") {
		t.Fatal(ua)
	}
	if ua := fetch.DefaultUserAgent(base.Add(365 * 24 * time.Hour)); !strings.Contains(ua, "Chrome/145.") {
		t.Fatal(ua)
	}
}

func TestOnlyOneSchedulerPerDataDir(t *testing.T) {
	setup(t)
	first := storage.SchedulerLock()
	if first == nil || storage.SchedulerLock() != nil {
		t.Fatal("lock not exclusive")
	}
	first.Close()
	again := storage.SchedulerLock()
	if again == nil {
		t.Fatal("lock not released")
	}
	again.Close()
}

func TestKeywordFilters(t *testing.T) {
	site := setup(t)
	l := &list{}
	site.Feed("/f", l.get)
	f := makeFeed(t, site, []string{"/f"}, map[string]any{"filters": map[string]any{
		"include": []any{"linux", `/kernel \d+/`}, "exclude": []any{"sponsored"}}})
	check(t, f, 1)
	l.add(testsite.Item{Title: "Linux news", GUID: "1"}, testsite.Item{Title: "Linuxbrew", GUID: "2"},
		testsite.Item{Title: "Kernel 6 out", GUID: "3"}, testsite.Item{Title: "Sponsored linux", GUID: "4"},
		testsite.Item{Title: "Other", GUID: "5"})
	check(t, f, 1)
	got := titles(site)
	if got != "Linux news|Kernel 6 out" {
		t.Fatalf("got %q", got)
	}
	f = makeFeed(t, site, []string{"/f"}, nil) // filters removed: nothing left out is posted later
	check(t, f, 1)
	if titles(site) != got {
		t.Fatalf("filtered articles were posted later: %q", titles(site))
	}
}
