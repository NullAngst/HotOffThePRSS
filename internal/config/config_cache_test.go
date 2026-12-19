package config_test

import (
	"os"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

func TestLoadCacheSeesEverySaveAndHandsOutCopies(t *testing.T) {
	storage.SetDataDir(t.TempDir())
	err := config.Edit(func(cfg *config.Config) error {
		f, _ := config.FeedFromMap(map[string]any{"url": "https://a.test/", "name": "A",
			"webhooks": []any{map[string]any{"type": "webhook", "url": "https://h.test/"}}}, 86400)
		cfg.Feeds = append(cfg.Feeds, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	first := config.MustLoad()
	first.Feeds[0].Name = "changed by a caller"
	first.Feeds[0].Webhooks[0].URL = "https://changed.test/"
	if again := config.MustLoad(); again.Feeds[0].Name != "A" || again.Feeds[0].Webhooks[0].URL != "https://h.test/" {
		t.Fatalf("a caller's change leaked into the cache: %+v", again.Feeds[0])
	}
	// Several saves in a row, faster than any clock tick, must each be seen.
	for _, name := range []string{"B", "C", "D"} {
		if err := config.Edit(func(cfg *config.Config) error { cfg.Feeds[0].Name = name; return nil }); err != nil {
			t.Fatal(err)
		}
		if got := config.MustLoad().Feeds[0].Name; got != name {
			t.Fatalf("after saving %s, Load returned %s", name, got)
		}
	}
	// A hand edit in place, same size, is seen too.
	b, _ := os.ReadFile(storage.ConfigFile)
	f, _ := os.OpenFile(storage.ConfigFile, os.O_WRONLY|os.O_TRUNC, 0)
	f.Write(bytesReplace(b, `"name": "D"`, `"name": "E"`))
	f.Close()
	if got := config.MustLoad().Feeds[0].Name; got != "E" {
		t.Fatalf("hand edit not seen: %s", got)
	}
}

func bytesReplace(b []byte, old, new string) []byte {
	s := string(b)
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return []byte(s[:i] + new + s[i+len(old):])
		}
	}
	panic("not found: " + old)
}
