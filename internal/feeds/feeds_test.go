package feeds_test

import (
	"strings"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/migrate"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

func setup(t *testing.T) {
	t.Helper()
	storage.CloseDB()
	storage.SetDataDir(t.TempDir())
	t.Cleanup(storage.CloseDB)
	if _, err := migrate.Initialize(); err != nil {
		t.Fatal(err)
	}
}

func addFeed(t *testing.T, id, url string, extra ...string) {
	t.Helper()
	ex := []any{}
	for _, u := range extra {
		ex = append(ex, u)
	}
	err := config.Edit(func(cfg *config.Config) error {
		f, _ := config.FeedFromMap(map[string]any{"id": id, "name": id, "url": url, "extra_urls": ex,
			"webhooks": []any{map[string]any{"type": "webhook", "url": "https://hook.test/" + id}}}, cfg.Alerts.DefaultAfter)
		cfg.Feeds = append(cfg.Feeds, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, query string, args ...any) int {
	db, _ := storage.DB()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCookieChangeReseeds(t *testing.T) {
	setup(t)
	addFeed(t, "f1", "https://a.test/feed")
	db, _ := storage.DB()
	_ = state.MarkSeeded(db, "f1", "k", 1)
	_ = state.UpdateSourceState(db, "f1", "https://a.test/feed", state.Fields{"etag": "x"})
	f := config.MustLoad().Feeds[0]
	if _, err := feeds.Edit("f1", map[string]any{"name": f.Name, "url": f.URL, "cookies": ""}); err != nil {
		t.Fatal(err)
	}
	if count(t, "SELECT COUNT(*) FROM seeded") != 1 {
		t.Fatal("an edit without a cookie change re-seeded")
	}
	if _, err := feeds.Edit("f1", map[string]any{"name": f.Name, "url": f.URL, "cookies": "a=1"}); err != nil {
		t.Fatal(err)
	}
	if count(t, "SELECT COUNT(*) FROM seeded") != 0 || count(t, "SELECT COUNT(*) FROM source_state WHERE etag IS NOT NULL") != 0 {
		t.Fatal("new cookies did not re-seed")
	}
}

func TestDeleteClearsState(t *testing.T) {
	setup(t)
	addFeed(t, "f1", "https://a.test/feed")
	db, _ := storage.DB()
	_ = state.UpdateFeedState(db, "f1", state.Fields{"error": "x"})
	_ = state.MarkSeeded(db, "f1", "k", 1)
	removed, err := feeds.Delete("f1")
	if err != nil || removed == nil || removed.ID != "f1" {
		t.Fatal(removed, err)
	}
	if count(t, "SELECT COUNT(*) FROM feed_state")+count(t, "SELECT COUNT(*) FROM seeded") != 0 {
		t.Fatal("state left behind")
	}
	if len(config.MustLoad().Feeds) != 0 {
		t.Fatal("feed still in config.json")
	}
}

func TestBulkUpdateAndReorder(t *testing.T) {
	setup(t)
	for _, id := range []string{"a", "b", "c"} {
		addFeed(t, id, "https://x.test/"+id)
	}
	paused := false
	n, err := feeds.BulkUpdate(map[string]bool{"a": true, "c": true}, 900, &paused)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if err := feeds.Reorder([]string{"c", "a"}); err != nil {
		t.Fatal(err)
	}
	cfg := config.MustLoad()
	var ids []string
	for _, f := range cfg.Feeds {
		ids = append(ids, f.ID)
	}
	if strings.Join(ids, ",") != "c,a,b" || cfg.Feeds[0].UpdateInterval != 900 || cfg.Feeds[0].Active || !cfg.Feeds[2].Active {
		t.Fatalf("%v %+v", ids, cfg.Feeds)
	}
}

func TestAdoptRedirectMovesSourceState(t *testing.T) {
	setup(t)
	addFeed(t, "f1", "https://old.test/feed", "https://other.test/feed")
	db, _ := storage.DB()
	_ = state.UpdateSourceState(db, "f1", "https://old.test/feed", state.Fields{"redirected_to": "https://new.test/feed", "last_parsed": 5})
	got, err := feeds.AdoptRedirect("f1", "https://old.test/feed")
	if err != nil || got != "https://new.test/feed" {
		t.Fatal(got, err)
	}
	f := config.MustLoad().Feeds[0]
	if f.URL != "https://new.test/feed" || len(f.ExtraURLs) != 1 {
		t.Fatalf("%+v", f)
	}
	if count(t, "SELECT COUNT(*) FROM source_state WHERE url = 'https://new.test/feed' AND last_parsed = 5") != 1 {
		t.Fatal("source state did not move, so the new address would be seeded as a new source")
	}
	if _, err := feeds.AdoptRedirect("f1", ""); err != feeds.ErrNoRedirect {
		t.Fatalf("second switch: %v", err)
	}
}

func TestOPMLRoundTripKeepsMultiSourceFeeds(t *testing.T) {
	setup(t)
	addFeed(t, "one", "https://a.test/1")
	addFeed(t, "multi", "https://b.test/1", "https://b.test/2")
	out, err := feeds.ExportOPML(config.MustLoad())
	if err != nil {
		t.Fatal(err)
	}
	found, err := feeds.ParseOPML(out)
	if err != nil || len(found) != 2 || len(found[1].URLs) != 2 || found[1].Name != "multi" {
		t.Fatalf("%+v %v", found, err)
	}
	if strings.Contains(string(out), "hook.test") {
		t.Fatal("destinations leaked into OPML")
	}
}

func TestOPMLFoldersFlattenAndBadAddressesDrop(t *testing.T) {
	found, err := feeds.ParseOPML([]byte(`<?xml version="1.0"?><opml version="1.0"><body>
<outline text="Folder"><outline text="A" xmlUrl="https://a.test/rss"/><outline text="Bad" xmlUrl="javascript:alert(1)"/></outline>
<outline title="T" text="ignored" xmlUrl="http://b.test/atom"/></body></opml>`))
	if err != nil || len(found) != 2 || found[0].Name != "A" || found[1].Name != "T" {
		t.Fatalf("%+v %v", found, err)
	}
}

func TestHostileOrWrongFilesAreRefused(t *testing.T) {
	for _, doc := range []string{
		`<!DOCTYPE x [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;&a;&a;">]><opml><body><outline xmlUrl="&b;"/></body></opml>`,
		`<html><body>not opml</body></html>`,
		`not xml at all`,
	} {
		if found, err := feeds.ParseOPML([]byte(doc)); err == nil {
			t.Errorf("accepted %q: %+v", doc[:20], found)
		}
	}
}

func TestImportSkipsKnownAddressesAndUsesDefaults(t *testing.T) {
	setup(t)
	addFeed(t, "known", "https://a.test/1")
	dest := destinations.Destination{Type: "webhook", URL: "https://hook.test/x"}
	added, skipped, err := feeds.ImportFeeds([]feeds.FoundFeed{{Name: "Dup", URLs: []string{"https://a.test/1"}},
		{Name: "New", URLs: []string{"https://c.test/1"}}}, []destinations.Destination{dest}, 600, false, true)
	if err != nil || added != 1 || skipped != 1 {
		t.Fatal(added, skipped, err)
	}
	f := config.MustLoad().Feeds[1]
	if f.Name != "New" || f.UpdateInterval != 600 || f.Active || !f.IsDigest() || len(f.Webhooks) != 1 || !f.AlertEnabled {
		t.Fatalf("%+v", f)
	}
}
