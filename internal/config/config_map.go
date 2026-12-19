package config

import (
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

// ToMap is the feed as the map the Python code worked on. Edits are applied
// to it and normalized again, which keeps the rules in one place.
func (f Feed) ToMap() map[string]any {
	m := map[string]any{}
	for k, v := range f.Extra {
		m[k] = v
	}
	m["id"] = f.ID
	m["name"] = f.Name
	m["url"] = f.URL
	if len(f.ExtraURLs) > 0 {
		m["extra_urls"] = toAnyStrings(f.ExtraURLs)
	}
	m["update_interval"] = f.UpdateInterval
	m["active"] = f.Active
	m["webhooks"] = destinationMaps(f.Webhooks)
	if f.Cookies != "" {
		m["cookies"] = f.Cookies
	}
	if f.UserAgent != "" {
		m["user_agent"] = f.UserAgent
	}
	m["alert_enabled"] = f.AlertEnabled
	m["alert_after"] = f.AlertAfter
	if f.Mode == "digest" {
		m["mode"] = "digest"
		m["digest_every"] = f.DigestEvery
		if f.DigestAt != "" {
			m["digest_at"] = f.DigestAt
		}
		if f.DigestTZ != "" {
			m["digest_tz"] = f.DigestTZ
		}
	}
	if f.Filters != nil {
		fm := map[string]any{}
		if len(f.Filters.Include) > 0 {
			fm["include"] = toAnyStrings(f.Filters.Include)
		}
		if len(f.Filters.Exclude) > 0 {
			fm["exclude"] = toAnyStrings(f.Filters.Exclude)
		}
		m["filters"] = fm
	}
	return m
}

// ToMap is the whole config as maps.
func (c *Config) ToMap() map[string]any {
	m := map[string]any{}
	for k, v := range c.Extra {
		m[k] = v
	}
	feeds := make([]any, 0, len(c.Feeds))
	for _, f := range c.Feeds {
		feeds = append(feeds, f.ToMap())
	}
	m["FEEDS"] = feeds
	m["ALERTS"] = map[string]any{"destinations": destinationMaps(c.Alerts.Destinations), "default_after": c.Alerts.DefaultAfter}
	m["version"] = Version
	return m
}

func destinationMaps(ds []destinations.Destination) []any {
	out := make([]any, 0, len(ds))
	for _, d := range ds {
		out = append(out, d.AsMap())
	}
	return out
}

func toAnyStrings(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}
