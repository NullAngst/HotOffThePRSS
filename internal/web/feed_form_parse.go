package web

import (
	"fmt"
	"net/url"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Reading and checking the add/edit feed form.

const (
	maxNameLen      = 120
	maxUserAgentLen = 400
)

var destFields = []string{"type", "label", "url", "target", "token", "template"}

func intervalProblem(interval int) string {
	if interval < config.MinInterval {
		return fmt.Sprintf("Check at most every %d seconds.", config.MinInterval)
	}
	if interval > config.MaxInterval {
		return "Check at least once every 30 days."
	}
	return ""
}

func alertAfterProblem(seconds int) string {
	if seconds < config.MinAlertAfter || seconds > config.MaxAlertAfter {
		return "Alert after between 10 minutes and 30 days of trouble."
	}
	return ""
}

func sourceURLs(form url.Values, errs *[]string) []string {
	var out []string
	seen := map[string]bool{}
	for _, u := range form["url"] {
		u = trimmed(u)
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		if !httpurl.IsHTTP(u) {
			*errs = append(*errs, fmt.Sprintf("Feed addresses must start with http:// or https:// (%s).", pyvalue.Cut(u, 60)))
			continue
		}
		out = append(out, u)
	}
	if len(out) == 0 && len(*errs) == 0 {
		*errs = append(*errs, "Enter the feed address.")
	}
	if len(out) > config.MaxSources {
		*errs = append(*errs, fmt.Sprintf("A feed can have at most %d sources.", config.MaxSources))
		out = out[:config.MaxSources]
	}
	return out
}

// parseDestinations reads the destination rows of a form.
func parseDestinations(form url.Values, errs, warns *[]string, requireOne bool) []destinations.Destination {
	var out []destinations.Destination
	seen := map[string]bool{}
	types := form["dest_type"]
	for i := range types {
		raw := map[string]any{}
		for _, k := range destFields {
			col := form["dest_"+k]
			if i < len(col) {
				raw[k] = col[i]
			} else {
				raw[k] = ""
			}
		}
		raw["label"] = pyvalue.Cut(trimmed(raw["label"].(string)), maxNameLen)
		d := destinations.Normalize(raw, "")
		if d == nil {
			continue // an empty row
		}
		e, w := destinations.Validate(*d)
		*errs = append(*errs, e...)
		*warns = append(*warns, w...)
		k := destinations.Key(*d)
		if len(e) > 0 || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, *d)
	}
	if requireOne && len(out) == 0 && len(*errs) == 0 {
		*errs = append(*errs, "Add at least one destination.")
	}
	return out
}

func destMaps(ds []destinations.Destination) []any {
	out := make([]any, len(ds))
	for i, d := range ds {
		out[i] = d.AsMap()
	}
	return out
}

func strsToAny(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// parseFeedForm returns the feed fields, errors and warnings. Sections
// missing from the form (a page from an earlier version) leave the feed's
// settings as they are.
func parseFeedForm(form url.Values) (map[string]any, []string, []string) {
	var errs, warns []string
	urls := sourceURLs(form, &errs)
	primary := ""
	if len(urls) > 0 {
		primary = urls[0]
	}
	interval := parseInterval(form)
	if p := intervalProblem(interval); p != "" {
		errs = append(errs, p)
	}
	hooks := parseDestinations(form, &errs, &warns, true)
	cookies := trimmed(form.Get("cookies"))
	if cookies != "" && len(config.ParseCookies(cookies)) == 0 {
		errs = append(errs, "The cookies could not be read. Paste them as name=value pairs, for example xf_user=...; xf_session=...")
	}
	name := pyvalue.Cut(trimmed(form.Get("name")), maxNameLen)
	if name == "" {
		name = httpurl.Host(primary)
	}
	extra := []string{}
	if len(urls) > 1 {
		extra = urls[1:]
	}
	fields := map[string]any{"name": name, "url": primary, "extra_urls": strsToAny(extra), "webhooks": destMaps(hooks),
		"update_interval": max(interval, config.MinInterval), "active": form.Get("active") == "true",
		"cookies": cookies, "user_agent": pyvalue.Cut(trimmed(form.Get("user_agent")), maxUserAgentLen)}
	if _, ok := form["alert_after_value"]; ok {
		after := periodSeconds(form, "alert_after")
		fields["alert_enabled"], fields["alert_after"] = form.Get("alert_enabled") == "true", after
		if p := alertAfterProblem(after); p != "" {
			errs = append(errs, p)
		}
	}
	_, inc := form["filter_include"]
	_, exc := form["filter_exclude"]
	if inc || exc {
		filters := map[string]any{}
		for _, k := range []string{"include", "exclude"} {
			terms := config.CleanTerms(form.Get("filter_" + k))
			for _, t := range terms {
				if p := articles.RuleProblem(t); p != "" {
					errs = append(errs, p)
				}
			}
			filters[k] = strsToAny(terms)
		}
		fields["filters"] = filters
	}
	if _, ok := form["mode"]; ok {
		if form.Get("mode") != "digest" {
			fields["mode"] = ""
		} else {
			every := periodSeconds(form, "digest_every")
			if every < config.MinDigestEvery || every > config.MaxDigestEvery {
				errs = append(errs, "Send a digest between every hour and every 30 days.")
			}
			tz := trimmed(form.Get("digest_tz"))
			if tz == "" || !config.ValidTimeZone(tz) {
				tz = "UTC"
			}
			fields["mode"], fields["digest_every"], fields["digest_at"], fields["digest_tz"] = "digest", every, trimmed(form.Get("digest_at")), tz
		}
	}
	return fields, errs, warns
}
