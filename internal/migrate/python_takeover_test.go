package migrate_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/migrate"
	"github.com/NullAngst/HotOffThePRSS/internal/scheduler"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/testsite"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// The fixture in testdata/python_release was written by the last Python
// release (make_fixture.py). These tests take it over and check that
// nothing is posted twice, nothing is lost, and every account still signs
// in.

const fixture = "testdata/python_release"

type fixtureItem struct {
	Stage   int     `json:"stage"`
	GUID    string  `json:"guid"`
	Title   string  `json:"title"`
	Link    string  `json:"link"`
	Age     float64 `json:"age"`
	Summary string  `json:"summary"`
}

type meta struct {
	Base       string  `json:"base"`
	Made       float64 `json:"made"`
	TOTPSecret string  `json:"totp_secret"`
}

// takeover copies the fixture into a fresh data folder, points its
// addresses at site and moves its times to now, as if the Python release
// had stopped a minute ago.
func takeover(t *testing.T, site *testsite.Site) (meta, map[string][]fixtureItem) {
	t.Helper()
	dir := t.TempDir()
	storage.CloseDB()
	storage.SetDataDir(dir)
	t.Cleanup(storage.CloseDB)
	var m meta
	b, _ := os.ReadFile(filepath.Join(fixture, "meta.json"))
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.json", "user.json", "secret.key"} {
		b, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "config.json" {
			b = bytes.ReplaceAll(b, []byte(m.Base), []byte(site.Server.URL))
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	db, err := storage.DB()
	if err != nil {
		t.Fatal(err)
	}
	dump, _ := os.ReadFile(filepath.Join(fixture, "prss_state.sql"))
	if _, err := db.Exec(string(dump)); err != nil {
		t.Fatal(err)
	}
	// Destination keys are hashes of their addresses: move them along.
	for _, path := range []string{"/hook", "/discord", "/hook2", "/alerts"} {
		old, cur := destinations.URLKey(m.Base+path), destinations.URLKey(site.Server.URL+path)
		for _, table := range []string{"sent", "seeded", "digest_queue"} {
			if _, err := db.Exec("UPDATE "+table+" SET webhook = ? WHERE webhook = ?", cur, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec("UPDATE source_state SET url = replace(url, ?, ?)", m.Base, site.Server.URL); err != nil {
		t.Fatal(err)
	}
	shift := storage.Now() - m.Made - 60
	for table, cols := range map[string][]string{
		"sent": {"first_sent", "last_seen"}, "seeded": {"seeded_at"}, "deliveries": {"ts"},
		"digest_queue": {"queued_at", "published"},
		"source_state": {"last_checked", "last_success", "last_parsed"},
		"feed_state":   {"last_checked", "last_success", "last_post_time", "last_digest"},
	} {
		for _, c := range cols {
			if _, err := db.Exec("UPDATE "+table+" SET "+c+" = "+c+" + ? WHERE "+c+" IS NOT NULL", shift); err != nil {
				t.Fatal(err)
			}
		}
	}
	var items map[string][]fixtureItem
	b, _ = os.ReadFile(filepath.Join(fixture, "items.json"))
	if err := json.Unmarshal(b, &items); err != nil {
		t.Fatal(err)
	}
	return m, items
}

func serveStage(site *testsite.Site, items map[string][]fixtureItem, stage *int) {
	now := time.Now()
	pick := func(name string) []testsite.Item {
		var out []testsite.Item
		for _, it := range items[name] {
			if it.Stage <= *stage {
				out = append(out, testsite.Item{GUID: it.GUID, Title: it.Title, Link: it.Link, Summary: it.Summary,
					Date: now.Add(time.Duration(it.Age) * time.Second)})
			}
		}
		return out
	}
	site.Feed("/a", func() []testsite.Item { return pick("a") })
	site.Feed("/d", func() []testsite.Item { return pick("d") })
	site.Raw("/b", "application/atom+xml", func() []byte { return testsite.Atom(pick("b")) })
}

func checkAll(t *testing.T) {
	t.Helper()
	cfg, err := config.Load(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range cfg.Feeds {
		if f.Active {
			if err := scheduler.CheckFeed(f, cfg.Alerts); err != nil {
				t.Fatalf("%s: %v", f.Name, err)
			}
		}
	}
}

func TestTakeoverChangesNoFiles(t *testing.T) {
	site := testsite.New()
	defer site.Close()
	takeover(t, site)
	before, _ := os.ReadFile(storage.ConfigFile)
	usersBefore, _ := os.ReadFile(storage.UserFile)
	report, err := migrate.Initialize()
	if err != nil {
		t.Fatal(err)
	}
	if len(report) != 0 {
		t.Fatalf("expected a silent takeover, got %v", report)
	}
	after, _ := os.ReadFile(storage.ConfigFile)
	usersAfter, _ := os.ReadFile(storage.UserFile)
	if !bytes.Equal(before, after) || !bytes.Equal(usersBefore, usersAfter) {
		t.Fatal("taking over rewrote config.json or user.json")
	}
	db, _ := storage.DB()
	if v, _ := storage.GetMeta(db, "schema_version"); v != "4" {
		t.Fatalf("schema_version %q", v)
	}
}

func TestTakeoverPostsNothingTwice(t *testing.T) {
	scheduler.PostDelay, scheduler.PartDelay = 0, 0
	site := testsite.New()
	defer site.Close()
	_, items := takeover(t, site)
	if _, err := migrate.Initialize(); err != nil {
		t.Fatal(err)
	}
	stage := 1
	serveStage(site, items, &stage)
	checkAll(t)
	checkAll(t)
	if posts := site.Posts(""); len(posts) != 0 {
		t.Fatalf("articles the Python release already handled were posted again: %v", posts)
	}

	stage = 2
	checkAll(t)
	for _, path := range []string{"/hook", "/discord"} {
		got := strings.Join(site.Titles(path), "|")
		if got != "New A5|New B3" && got != "New B3|New A5" {
			t.Fatalf("%s received %q", path, got)
		}
	}
	db, _ := storage.DB()
	waiting, _ := state.WaitingCounts(db)
	if waiting["feed-digest"] != 3 {
		t.Fatalf("digest queue holds %d, want the 2 queued by Python plus 1 new", waiting["feed-digest"])
	}
	if err := feeds.RequestDigestNow("feed-digest"); err != nil {
		t.Fatal(err)
	}
	checkAll(t)
	digests := site.Posts("/hook2")
	if len(digests) != 1 || len(digests[0].Body["items"].([]any)) != 3 {
		t.Fatalf("digest: %v", digests)
	}
	if got := len(site.Posts("")); got != 5 {
		t.Fatalf("%d posts in total, want 5", got)
	}
}

func TestTakeoverAccountsStillSignIn(t *testing.T) {
	site := testsite.New()
	defer site.Close()
	m, _ := takeover(t, site)
	if _, err := migrate.Initialize(); err != nil {
		t.Fatal(err)
	}
	list, err := users.Load(true)
	if err != nil {
		t.Fatal(err)
	}
	u, err := users.SignIn(list, "owner", "owner-password", "198.51.100.1")
	if err != nil || u == nil || u.Role != users.RoleOwner {
		t.Fatalf("owner sign-in: %v %v", u, err)
	}
	if u, _ := users.SignIn(list, "owner", "wrong", "198.51.100.1"); u != nil {
		t.Fatal("a wrong password was accepted")
	}
	helper, _ := users.SignIn(list, "helper", "helper-password", "198.51.100.2")
	if helper == nil || helper.TOTPSecret != m.TOTPSecret || len(helper.RecoveryCodes) != 10 {
		t.Fatalf("helper lost two-factor sign-in: %+v", helper)
	}
	code, _ := totp.GenerateCodeCustom(m.TOTPSecret, time.Now(), totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if kind, _, err := users.CheckSecondFactor(helper.ID, code, "198.51.100.2"); err != nil || kind != "code" {
		t.Fatalf("second factor: %q %v", kind, err)
	}
	if _, _, err := users.CheckSecondFactor(helper.ID, code, "198.51.100.2"); err == nil {
		t.Fatal("a code was accepted twice")
	}
}
