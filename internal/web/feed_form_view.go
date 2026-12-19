package web

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

// FormFeed is what the feed form shows: a saved feed, or what was typed
// when the form came back with an error.
type FormFeed struct {
	ID             string
	Name           string
	URL            string
	ExtraURLs      []string
	Webhooks       []destinations.Destination
	UpdateInterval int
	Active         bool
	Cookies        string
	UserAgent      string
	AlertEnabled   bool
	AlertAfter     int
	IsDigest       bool
	DigestEvery    int
	DigestAt       string
	DigestTZ       string
	Include        string
	Exclude        string
}

// Sources is every address, primary first.
func (f FormFeed) Sources() []string { return append([]string{f.URL}, f.ExtraURLs...) }

func formFeedOf(f config.Feed) FormFeed {
	v := FormFeed{ID: f.ID, Name: f.Name, URL: f.URL, ExtraURLs: f.ExtraURLs, Webhooks: f.Webhooks,
		UpdateInterval: f.UpdateInterval, Active: f.Active, Cookies: f.Cookies, UserAgent: f.UserAgent,
		AlertEnabled: f.AlertEnabled, AlertAfter: f.AlertAfter, IsDigest: f.IsDigest(), DigestEvery: f.DigestEvery,
		DigestAt: f.DigestAt, DigestTZ: f.DigestTZ}
	if f.Filters != nil {
		v.Include, v.Exclude = strings.Join(f.Filters.Include, "\n"), strings.Join(f.Filters.Exclude, "\n")
	}
	return v
}

// applyFields lays form fields over a feed, for showing the form again.
func (f FormFeed) applyFields(m map[string]any) FormFeed {
	str := func(k string) (string, bool) { s, ok := m[k].(string); return s, ok }
	if s, ok := str("name"); ok {
		f.Name = s
	}
	if s, ok := str("url"); ok {
		f.URL = s
	}
	if l, ok := m["extra_urls"].([]any); ok {
		f.ExtraURLs = nil
		for _, u := range l {
			f.ExtraURLs = append(f.ExtraURLs, u.(string))
		}
	}
	if l, ok := m["webhooks"].([]any); ok {
		f.Webhooks = nil
		for _, h := range l {
			if d := destinations.Normalize(h, ""); d != nil {
				f.Webhooks = append(f.Webhooks, *d)
			}
		}
	}
	if n, ok := m["update_interval"].(int); ok {
		f.UpdateInterval = n
	}
	if b, ok := m["active"].(bool); ok {
		f.Active = b
	}
	if s, ok := str("cookies"); ok {
		f.Cookies = s
	}
	if s, ok := str("user_agent"); ok {
		f.UserAgent = s
	}
	if b, ok := m["alert_enabled"].(bool); ok {
		f.AlertEnabled = b
	}
	if n, ok := m["alert_after"].(int); ok && n > 0 {
		f.AlertAfter = n
	}
	if fl, ok := m["filters"].(map[string]any); ok {
		join := func(v any) string {
			var out []string
			for _, t := range v.([]any) {
				out = append(out, t.(string))
			}
			return strings.Join(out, "\n")
		}
		f.Include, f.Exclude = join(fl["include"]), join(fl["exclude"])
	}
	if mode, ok := str("mode"); ok {
		f.IsDigest = mode == "digest"
		if n, ok := m["digest_every"].(int); ok && n > 0 {
			f.DigestEvery = n
		}
		f.DigestAt, _ = str("digest_at")
		f.DigestTZ, _ = str("digest_tz")
	}
	return f
}
