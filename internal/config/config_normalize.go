package config

import (
	"crypto/sha1"
	"fmt"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Limits shared by normalization and the forms.
const (
	MaxSources      = 20
	MinInterval     = 30
	MaxInterval     = 86400 * 30
	DefaultInterval = 300
)

func asInterval(v any) int {
	n, ok := pyvalue.Int(v)
	if !ok {
		return DefaultInterval
	}
	return max(MinInterval, min(MaxInterval, n))
}

// legacyWebhooks gathers destinations from every shape a feed has carried:
// "webhooks" (maps or plain addresses), "webhook_urls" and "webhook_url".
// Kept so feed backups from any version still restore.
func legacyWebhooks(feed map[string]any) []any {
	var out []any
	if hooks, ok := feed["webhooks"].([]any); ok {
		for _, h := range hooks {
			switch x := h.(type) {
			case map[string]any:
				out = append(out, x)
			case string:
				out = append(out, map[string]any{"url": x, "label": ""})
			}
		}
	}
	if urls, ok := feed["webhook_urls"].([]any); ok {
		for _, u := range urls {
			if s, ok := u.(string); ok {
				out = append(out, map[string]any{"url": s, "label": ""})
			}
		}
	}
	if s, ok := feed["webhook_url"].(string); ok {
		out = append(out, map[string]any{"url": s, "label": pyvalue.Str(feed["name"])})
	}
	return out
}

// uuid5URL is Python's uuid.uuid5(uuid.NAMESPACE_URL, name).
func uuid5URL(name string) string {
	ns := []byte{0x6b, 0xa7, 0xb8, 0x11, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
	return uuid5(ns, name)
}

func uuid5(ns []byte, name string) string {
	h := sha1.New()
	h.Write(ns)
	h.Write([]byte(name))
	s := h.Sum(nil)[:16]
	s[6] = (s[6] & 0x0f) | 0x50
	s[8] = (s[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", s[0:4], s[4:6], s[6:8], s[8:10], s[10:16])
}

// feedID keeps a feed's id, or derives one from its address and position, so
// a normalization that was never written back gives the same id next time.
func feedID(feed map[string]any, u string, idx int, seen map[string]bool) string {
	fid := pyvalue.Strip(pyvalue.Str(feed["id"]))
	if fid != "" && !seen[fid] {
		return fid
	}
	fid = uuid5URL(fmt.Sprintf("%s#%d", u, idx))
	for n := 1; seen[fid]; n++ {
		fid = uuid5URL(fmt.Sprintf("%s#%d#%d", u, idx, n))
	}
	return fid
}

// NormalizeDestinations cleans and de-duplicates a list of destinations.
func NormalizeDestinations(raw []any, dropTemplate bool) []destinations.Destination {
	out := []destinations.Destination{}
	seen := map[string]bool{}
	for _, r := range raw {
		d := destinations.Normalize(r, "")
		if d == nil {
			continue
		}
		if dropTemplate {
			d.Template = ""
		}
		k := destinations.Key(*d)
		if !seen[k] {
			seen[k] = true
			out = append(out, *d)
		}
	}
	return out
}

// extraURLs: "url" stays the first source, so a feed with one source looks
// exactly as it did before multi-source feeds.
func extraURLs(raw any, primary string) []string {
	var list []any
	switch x := raw.(type) {
	case string:
		list = []any{x}
	case []any:
		list = x
	}
	var out []string
	seen := map[string]bool{primary: true}
	for _, v := range list {
		u := pyvalue.Strip(pyvalue.Str(v))
		if u != "" && !seen[u] && httpurl.IsHTTP(u) {
			seen[u] = true
			out = append(out, u)
		}
	}
	if len(out) > MaxSources-1 {
		out = out[:MaxSources-1]
	}
	return out
}

// optionalText is a cookies or user_agent value: text and numbers are
// kept as Python's str() wrote them, anything else is dropped.
func optionalText(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case bool:
		if x {
			return "True"
		}
		return "False"
	case nil, map[string]any, []any:
		return ""
	}
	s := pyvalue.Str(v)
	if s == "" {
		s = "0"
	}
	return strings.TrimSpace(s)
}

var knownFeedKeys = map[string]bool{"id": true, "name": true, "url": true, "extra_urls": true,
	"update_interval": true, "active": true, "webhooks": true, "webhook_urls": true, "webhook_url": true,
	"cookies": true, "user_agent": true, "alert_enabled": true, "alert_after": true, "mode": true,
	"digest_every": true, "digest_at": true, "digest_tz": true, "filters": true}

func normalizeFeed(feed map[string]any, u string, idx int, seen map[string]bool, defaultAfter int) Feed {
	f := Feed{Extra: map[string]any{}}
	for k, v := range feed {
		if !knownFeedKeys[k] {
			f.Extra[k] = v
		}
	}
	f.ID = feedID(feed, u, idx, seen)
	f.URL = u
	f.Name = pyvalue.Strip(pyvalue.Str(feed["name"]))
	if f.Name == "" {
		f.Name = u
	}
	f.UpdateInterval = asInterval(feed["update_interval"])
	f.Active = pyvalue.Bool(feed["active"], true)
	f.Webhooks = NormalizeDestinations(legacyWebhooks(feed), false)
	f.ExtraURLs = extraURLs(feed["extra_urls"], u)
	f.Cookies = optionalText(feed["cookies"])
	f.UserAgent = optionalText(feed["user_agent"])
	f.AlertEnabled = pyvalue.Bool(feed["alert_enabled"], true)
	f.AlertAfter = alertSeconds(feed["alert_after"], defaultAfter)
	normalizeDigest(&f, feed)
	f.Filters = normalizeFilters(feed["filters"])
	return f
}

// Normalize brings config.json from any earlier version to the current
// shape. Idempotent. changed says whether the result differs from data.
func Normalize(data any) (*Config, bool) {
	original := canonical(data)
	m, _ := data.(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	feedsIn, _ := m["FEEDS"].([]any)
	cfg := &Config{Extra: map[string]any{}, Feeds: []Feed{}}
	for k, v := range m {
		if k != "FEEDS" && k != "ALERTS" && k != "version" {
			cfg.Extra[k] = v
		}
	}
	cfg.Alerts = normalizeAlertsSection(m["ALERTS"])
	seen := map[string]bool{}
	for idx, raw := range feedsIn {
		feed, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		u := pyvalue.Strip(pyvalue.Str(feed["url"]))
		if u == "" {
			continue
		}
		f := normalizeFeed(feed, u, idx, seen, cfg.Alerts.DefaultAfter)
		seen[f.ID] = true
		cfg.Feeds = append(cfg.Feeds, f)
	}
	return cfg, canonical(cfg.ToMap()) != original
}

// Renormalize runs a typed config through the rules again, after an edit.
func Renormalize(c *Config) *Config {
	out, _ := Normalize(c.ToMap())
	return out
}

// FeedFromMap normalizes one feed given as a map, keeping its id. ok is
// false when it has no address.
func FeedFromMap(m map[string]any, defaultAfter int) (Feed, bool) {
	u := pyvalue.Strip(pyvalue.Str(m["url"]))
	if u == "" {
		return Feed{}, false
	}
	return normalizeFeed(m, u, 0, map[string]bool{}, defaultAfter), true
}
