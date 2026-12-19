package config

import (
	"regexp"
	"strings"
	"time"
	_ "time/tzdata" // digest time zones work without the image's zoneinfo

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Digest intervals.
const (
	DefaultDigestEvery = 86400
	MinDigestEvery     = 3600
	MaxDigestEvery     = 30 * 86400
)

var timeOfDay = regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)$`)

// ValidTimeZone is true for an IANA zone name such as Europe/Berlin.
func ValidTimeZone(name string) bool {
	if name == "" || name == "Local" || strings.Contains(name, "..") {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

// normalizeDigest: a feed without "mode": "digest" posts each article as it
// arrives, which is how every feed worked before digests.
func normalizeDigest(f *Feed, raw map[string]any) {
	if mode, _ := raw["mode"].(string); mode != "digest" {
		return
	}
	f.Mode = "digest"
	every, ok := pyvalue.Int(raw["digest_every"])
	if !ok {
		every = DefaultDigestEvery
	}
	f.DigestEvery = max(MinDigestEvery, min(MaxDigestEvery, every))
	if at := pyvalue.Strip(pyvalue.Str(raw["digest_at"])); timeOfDay.MatchString(at) {
		f.DigestAt = at
	}
	if tz := pyvalue.Strip(pyvalue.Str(raw["digest_tz"])); tz != "" && pyvalue.Len(tz) <= 64 && ValidTimeZone(tz) {
		f.DigestTZ = tz
	}
}
