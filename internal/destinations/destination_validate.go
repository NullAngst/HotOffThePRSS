package destinations

import (
	"net/url"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
)

var discordHosts = map[string]bool{"discord.com": true, "discordapp.com": true, "canary.discord.com": true, "ptb.discord.com": true}

// Validate checks a destination before it is saved or tested. Returns
// errors (it can not be saved) and warnings (it can, but looks wrong).
func Validate(d Destination) (errs, warns []string) {
	name := DisplayLabel(d)
	info := Types[d.Type]
	for _, f := range FieldOrder {
		spec, ok := info.Fields[f]
		if ok && spec.Required && d.Field(f) == "" {
			errs = append(errs, name+": "+spec.Label+" is required.")
		}
	}
	if _, ok := info.Fields["url"]; ok && d.URL != "" && !httpurl.IsHTTP(d.URL) {
		errs = append(errs, name+": the address must start with https:// or http://.")
	}
	if len(errs) > 0 {
		return errs, warns
	}
	var host, path string
	if u, err := url.Parse(d.URL); err == nil {
		host, path = strings.ToLower(u.Hostname()), u.Path
	}
	switch d.Type {
	case "discord":
		if !(discordHosts[host] && strings.Contains(d.URL, "/api/webhooks/")) {
			warns = append(warns, name+" does not look like a Discord webhook address.")
		}
	case "slack":
		if host != "hooks.slack.com" {
			warns = append(warns, name+" does not look like a Slack webhook address.")
		}
	case "mattermost":
		if !strings.Contains(d.URL, "/hooks/") {
			warns = append(warns, name+" does not look like a Mattermost webhook address.")
		}
	case "matrix":
		if !strings.HasPrefix(d.Target, "!") && !strings.HasPrefix(d.Target, "#") {
			errs = append(errs, name+": the room must start with ! (room ID) or # (alias).")
		}
	case "telegram":
		if !strings.Contains(d.Token, ":") {
			errs = append(errs, name+": the bot token should look like 123456789:AA... from @BotFather.")
		}
	case "ntfy":
		n := 0
		for _, p := range strings.Split(path, "/") {
			if p != "" {
				n++
			}
		}
		if n != 1 {
			errs = append(errs, name+": use the full topic address, like https://ntfy.sh/your-topic.")
		}
	}
	return errs, warns
}
