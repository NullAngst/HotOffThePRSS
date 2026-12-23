package scheduler_test

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/scheduler"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/testsite"
)

func save(t *testing.T, site *testsite.Site, hook map[string]any, alerts map[string]any, extra map[string]any) {
	t.Helper()
	if hook == nil {
		hook = map[string]any{"type": "webhook", "label": "hook", "url": site.URL("/hook")}
	}
	f := map[string]any{"id": "f1", "name": "Test", "url": site.URL("/f"), "update_interval": 300, "webhooks": []any{hook}}
	for k, v := range extra {
		f[k] = v
	}
	raw := map[string]any{"FEEDS": []any{f}}
	if alerts != nil {
		raw["ALERTS"] = alerts
	}
	cfg, _ := config.Normalize(raw)
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
}

func checkF1(t *testing.T, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		cfg := config.MustLoad()
		if err := scheduler.CheckFeed(*cfg.FindFeed("f1"), cfg.Alerts); err != nil {
			t.Fatal(err)
		}
	}
}

func st(t *testing.T) state.FeedState {
	db, _ := storage.DB()
	return state.FeedStateRow(db, "f1")
}

func setState(t *testing.T, col string, v any) {
	db, _ := storage.DB()
	if _, err := db.Exec("UPDATE feed_state SET "+col+" = ? WHERE feed_id = 'f1'", v); err != nil {
		t.Fatal(err)
	}
}

func digestTitles(site *testsite.Site) []string {
	var out []string
	for _, p := range site.Posts("/hook") {
		items, _ := p.Body["items"].([]any)
		for _, i := range items {
			out = append(out, fmt.Sprint(i.(map[string]any)["title"]))
		}
	}
	return out
}

func TestWebhookTemplateAddsText(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	save(t, site, map[string]any{"type": "webhook", "url": site.URL("/hook"), "template": "New: {title}"}, nil, nil)
	checkF1(t, 1)
	l.add(testsite.Item{Title: "Story", GUID: "1"})
	checkF1(t, 1)
	p := site.Posts("/hook")
	if len(p) != 1 || p[0].Body["text"] != "New: Story" || p[0].Body["title"] != "Story" {
		t.Fatalf("%v", p)
	}
}

func TestDiscordTemplatePingsOnlyFromTemplate(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	save(t, site, map[string]any{"type": "discord", "url": site.URL("/discord"), "template": "<@&123> {title}"}, nil, nil)
	checkF1(t, 1)
	l.add(testsite.Item{Title: "@everyone <@&999> look", GUID: "1"})
	checkF1(t, 1)
	p := site.Posts("/discord")[0].Body
	m := p["allowed_mentions"].(map[string]any)
	if fmt.Sprint(m["parse"]) != "[]" || fmt.Sprint(m["roles"]) != "[123]" || m["users"] != nil {
		t.Fatalf("mentions %v", m)
	}
	if !strings.Contains(p["content"].(string), "@\u200beveryone") || p["embeds"] != nil {
		t.Fatalf("content %v", p)
	}
}

func TestTemplateOnlyTokensAreReplaced(t *testing.T) {
	a := destinations.Article{Title: "T {link}", Link: "https://x.test/", FeedName: "F"}
	got := destinations.RenderTemplate("{title} | {link} | {nope} | {title.__class__}", a, nil, nil)
	if got != "T {link} | https://x.test/ | {nope} | {title.__class__}" {
		t.Fatal(got)
	}
}

func TestDigestWaitsThenSendsInParts(t *testing.T) {
	site := setup(t)
	defer destinations.OverrideDigestBudget("webhook", 250)()
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	save(t, site, nil, nil, map[string]any{"mode": "digest", "digest_every": 3600})
	checkF1(t, 1)
	if st(t).LastDigest == nil {
		t.Fatal("window did not start")
	}
	for i := 0; i < 6; i++ {
		l.add(testsite.Item{Title: fmt.Sprint("Story ", i), GUID: fmt.Sprint("s", i), Date: now.Add(time.Duration(-600+i) * time.Second)})
	}
	checkF1(t, 1)
	if len(site.Posts("")) != 0 || !strings.Contains(*st(t).LastPostStatus, "6 articles waiting") {
		t.Fatalf("sent early or wrong status: %v", *st(t).LastPostStatus)
	}
	setState(t, "last_digest", storage.Now()-4000)
	checkF1(t, 1)
	parts := site.Posts("/hook")
	if len(parts) < 2 || parts[0].Body["parts"] != float64(len(parts)) ||
		!strings.HasPrefix(parts[0].Body["title"].(string), "Test: 6 new articles (part 1 of") {
		t.Fatalf("parts: %v", parts)
	}
	if strings.Join(digestTitles(site), ",") != "Story 5,Story 4,Story 3,Story 2,Story 1,Story 0" {
		t.Fatalf("order: %v", digestTitles(site))
	}
	checkF1(t, 1)
	if len(site.Posts("/hook")) != len(parts) {
		t.Fatal("sent twice")
	}
}

func TestLongDigestCarriesOnUntilCaughtUp(t *testing.T) {
	site := setup(t)
	defer destinations.OverrideDigestBudget("webhook", 120)()
	scheduler.MaxPartsPerRound = 1
	defer func() { scheduler.MaxPartsPerRound = 25 }()
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	save(t, site, nil, nil, map[string]any{"mode": "digest", "digest_every": 3600})
	checkF1(t, 1)
	for i := 0; i < 4; i++ {
		l.add(testsite.Item{Title: fmt.Sprint("Story ", i), GUID: fmt.Sprint("s", i)})
	}
	checkF1(t, 1)
	setState(t, "last_digest", storage.Now()-4000)
	checkF1(t, 1)
	if len(site.Posts("/hook")) != 1 || *st(t).DigestContinue != 1 {
		t.Fatal("did not carry on")
	}
	checkF1(t, 6)
	got := digestTitles(site)
	sort.Strings(got)
	if strings.Join(got, ",") != "Story 0,Story 1,Story 2,Story 3" || *st(t).DigestContinue != 0 {
		t.Fatalf("%v", got)
	}
}

func TestFailedDigestKeepsArticlesForNextTime(t *testing.T) {
	site := setup(t)
	var up atomic.Bool
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	site.Hook("/hook", func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			w.WriteHeader(500)
			return
		}
		site.Record(r)
		w.WriteHeader(204)
	})
	save(t, site, nil, nil, map[string]any{"mode": "digest", "digest_every": 3600})
	checkF1(t, 1)
	l.add(testsite.Item{Title: "Story", GUID: "1"})
	checkF1(t, 1)
	setState(t, "last_digest", storage.Now()-4000)
	checkF1(t, 1)
	s := st(t)
	if *s.LastPostOK != 0 || *s.DigestContinue != 0 || s.DeliveryErrorSince == nil {
		t.Fatalf("%+v", s)
	}
	up.Store(true)
	setState(t, "last_digest", storage.Now()-4000)
	checkF1(t, 1)
	if strings.Join(digestTitles(site), ",") != "Story" || st(t).DeliveryErrorSince != nil {
		t.Fatal(digestTitles(site))
	}
}

func TestSwitchingBackToInstantSendsWhatWaited(t *testing.T) {
	site := setup(t)
	l := &list{items: []testsite.Item{{Title: "Seed", GUID: "0"}}}
	site.Feed("/f", l.get)
	save(t, site, nil, nil, map[string]any{"mode": "digest", "digest_every": 86400})
	checkF1(t, 1)
	l.add(testsite.Item{Title: "Story", GUID: "1"})
	checkF1(t, 1)
	save(t, site, nil, nil, nil)
	checkF1(t, 1)
	if strings.Join(digestTitles(site), ",") != "Story" {
		t.Fatal(digestTitles(site))
	}
}

func TestDigestTimeOfDayFollowsTheClock(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	f := config.Feed{DigestEvery: 86400, DigestAt: "08:00", DigestTZ: "America/New_York"}
	before := float64(time.Date(2026, 3, 7, 8, 0, 0, 0, ny).Unix())
	after := time.Unix(int64(config.NextDigestTime(f, before)), 0).In(ny)
	if after.Day() != 8 || after.Hour() != 8 || after.Minute() != 0 {
		t.Fatalf("across daylight saving: %v", after)
	}
	six := config.Feed{DigestEvery: 6 * 3600, DigestAt: "08:00", DigestTZ: "UTC"}
	start := float64(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC).Unix())
	if h := time.Unix(int64(config.NextDigestTime(six, start)), 0).UTC().Hour(); h != 14 {
		t.Fatalf("next slot at %d:00", h)
	}
	if config.LatestSlot(six, start, start+3*86400) <= start+3*86400-6*3600 {
		t.Fatal("missed slots were not skipped")
	}
}

func TestAlertOnceThenRecovery(t *testing.T) {
	site := setup(t)
	var broken atomic.Bool
	broken.Store(true)
	site.Hook("/f", func(w http.ResponseWriter, r *http.Request) {
		if broken.Load() {
			w.WriteHeader(500)
			return
		}
		w.Write(testsite.RSS(nil))
	})
	save(t, site, nil, map[string]any{"destinations": []any{map[string]any{"type": "webhook", "label": "ops", "url": site.URL("/alerts")}}},
		map[string]any{"alert_after": 600})
	checkF1(t, 1)
	if st(t).ErrorSince == nil || len(site.Posts("")) != 0 {
		t.Fatal("alerted at once")
	}
	setState(t, "error_since", storage.Now()-700)
	checkF1(t, 3)
	a := site.Posts("/alerts")
	if len(a) != 1 || a[0].Body["title"] != "Feed problem: Test" || !strings.Contains(a[0].Body["summary"].(string), "HTTP 500") {
		t.Fatalf("%v", a)
	}
	broken.Store(false)
	checkF1(t, 2)
	if strings.Join(site.Titles("/alerts"), "|") != "Feed problem: Test|Feed working again: Test" {
		t.Fatal(site.Titles("/alerts"))
	}
	db, _ := storage.DB()
	h, _ := state.RecentAlerts(db, 10)
	if len(h) != 2 || h[0].Kind != "recovered" || h[1].Kind != "problem" {
		t.Fatalf("%+v", h)
	}
}

func TestAlertWithoutDestinationIsListedNotSent(t *testing.T) {
	site := setup(t)
	site.Hook("/f", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) })
	save(t, site, nil, nil, map[string]any{"alert_after": 600})
	checkF1(t, 1)
	setState(t, "error_since", storage.Now()-700)
	checkF1(t, 1)
	db, _ := storage.DB()
	h, _ := state.RecentAlerts(db, 10)
	if len(h) != 1 || h[0].Kind != "problem" || h[0].OK != 0 || !strings.Contains(*h[0].Status, "no alert destination") {
		t.Fatalf("%+v", h)
	}
}

func TestAlertsOffForAFeed(t *testing.T) {
	site := setup(t)
	site.Hook("/f", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) })
	save(t, site, nil, map[string]any{"destinations": []any{map[string]any{"type": "webhook", "url": site.URL("/alerts")}}},
		map[string]any{"alert_enabled": false, "alert_after": 600})
	checkF1(t, 1)
	setState(t, "error_since", storage.Now()-7*86400)
	checkF1(t, 1)
	if len(site.Posts("")) != 0 || st(t).AlertSentAt != nil {
		t.Fatal("alerted for a feed with alerts off")
	}
}
