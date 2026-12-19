package destinations

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// urlKeyed types are identified by their address alone, with the same hash
// the Discord-only versions used, so their memory still matches.
var urlKeyed = map[string]bool{"discord": true, "slack": true, "mattermost": true, "ntfy": true, "webhook": true}

// URLKey hashes an address the way every earlier version did.
func URLKey(s string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(s)))
	return hex.EncodeToString(sum[:])[:32]
}

// Key is the stable identity of a destination. Sent-article memory is stored
// under it, and it spots duplicates within one feed. It never contains a
// secret: everything is hashed. It must match the Python versions exactly,
// or every destination would be seeded again after the switch.
func Key(d Destination) string {
	switch {
	case urlKeyed[d.Type]:
		return URLKey(d.URL)
	case d.Type == "matrix":
		return URLKey("matrix|" + strings.TrimRight(d.URL, "/") + "|" + d.Target)
	case d.Type == "telegram":
		bot, _, _ := strings.Cut(d.Token, ":")
		return URLKey("telegram|" + bot + "|" + d.Target)
	case d.Type == "gotify":
		return URLKey("gotify|" + strings.TrimRight(d.URL, "/") + "|" + URLKey(d.Token))
	}
	return URLKey(d.Type + "|" + d.URL + "|" + d.Target)
}
