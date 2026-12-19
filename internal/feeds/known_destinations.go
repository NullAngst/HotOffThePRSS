package feeds

import (
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

// KnownDestination is a destination already used by a feed.
type KnownDestination struct {
	Key  string
	Dest destinations.Destination
}

// KnownDestinations lists every distinct destination in use, in the order
// they first appear, so imports can pick one without the secrets ever
// travelling through the browser.
func KnownDestinations(cfg *config.Config) []KnownDestination {
	var out []KnownDestination
	seen := map[string]bool{}
	for _, f := range cfg.Feeds {
		for _, h := range f.Webhooks {
			k := destinations.Key(h)
			if !seen[k] {
				seen[k] = true
				out = append(out, KnownDestination{k, h})
			}
		}
	}
	return out
}
