package config

import (
	"os"
	"sync"
	"syscall"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

// config.json is read on nearly every page load and status poll, and
// decoding plus normalizing 200 feeds took longer than rendering the page.
// The parsed result is kept until the file changes. A change is a different
// size, modification time or inode; Save writes a new file and renames it
// over the old one, so every save gets a new inode even within one clock
// tick. Callers get their own copy, since they may change it.

type fileStamp struct {
	size  int64
	mtime time.Time
	ino   uint64
}

var loadCache struct {
	sync.Mutex
	path  string
	stamp fileStamp
	cfg   *Config
}

func stampOf(path string) (fileStamp, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, false
	}
	st := fileStamp{size: info.Size(), mtime: info.ModTime()}
	if sys, ok := info.Sys().(*syscall.Stat_t); ok {
		st.ino = uint64(sys.Ino)
	}
	return st, true
}

func cachedLoad(path string) *Config {
	st, ok := stampOf(path)
	if !ok {
		return nil
	}
	loadCache.Lock()
	defer loadCache.Unlock()
	if loadCache.cfg != nil && loadCache.path == path && loadCache.stamp == st {
		return loadCache.cfg.Clone()
	}
	return nil
}

// storeLoad keeps cfg for path, if the file is still the one before was
// read from (stamp taken before reading, so a write during the read is not
// cached as the new content).
func storeLoad(path string, before fileStamp, cfg *Config) {
	if after, ok := stampOf(path); !ok || after != before {
		return
	}
	loadCache.Lock()
	loadCache.path, loadCache.stamp, loadCache.cfg = path, before, cfg.Clone()
	loadCache.Unlock()
}

// Clone is a deep copy.
func (c *Config) Clone() *Config {
	out := &Config{Extra: cloneMap(c.Extra)}
	out.Alerts = Alerts{Destinations: cloneDests(c.Alerts.Destinations), DefaultAfter: c.Alerts.DefaultAfter}
	if c.Feeds != nil {
		out.Feeds = make([]Feed, len(c.Feeds))
		for i, f := range c.Feeds {
			f.ExtraURLs = cloneStrings(f.ExtraURLs)
			f.Webhooks = cloneDests(f.Webhooks)
			if f.Filters != nil {
				f.Filters = &Filters{Include: cloneStrings(f.Filters.Include), Exclude: cloneStrings(f.Filters.Exclude)}
			}
			f.Extra = cloneMap(f.Extra)
			out.Feeds[i] = f
		}
	}
	return out
}

func cloneStrings(s []string) []string {
	if s == nil {
		return nil
	}
	return append(make([]string, 0, len(s)), s...)
}

func cloneDests(d []destinations.Destination) []destinations.Destination {
	if d == nil {
		return nil
	}
	return append(make([]destinations.Destination, 0, len(d)), d...)
}

func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return cloneMap(t)
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = cloneValue(x)
		}
		return out
	}
	return v
}
