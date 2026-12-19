package state

import (
	"math"

	"github.com/NullAngst/HotOffThePRSS/internal/casefold"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Slows down repeated failed sign-ins. Each failure counts against the
// address plus username, and against the address alone, which stops one
// client from trying a password against every username in turn.
const (
	FreeAttempts        = 5  // per address and username
	FreeAttemptsAddress = 20 // per address, across every username
	maxDelay            = 900
	forgetAfter         = 86400
)

// ThrottleKey is one counter and how many failures it allows for free.
type ThrottleKey struct {
	Key  string
	Free int
}

// ThrottleKeys are the counters one sign-in attempt touches.
func ThrottleKeys(address, username string) []ThrottleKey {
	if address == "" {
		address = "?"
	}
	return []ThrottleKey{{address + "|" + casefold.Fold(username), FreeAttempts}, {"ip:" + address, FreeAttemptsAddress}}
}

// SecondsToWait is how long the caller must wait before the next attempt.
func SecondsToWait(q storage.Querier, keys []ThrottleKey) int {
	wait := 0
	now := storage.Now()
	for _, k := range keys {
		var count int
		var last float64
		if q.QueryRow("SELECT count, last FROM login_failures WHERE key = ?", k.Key).Scan(&count, &last) != nil || count < k.Free {
			continue
		}
		delay := math.Min(15*math.Pow(2, math.Min(float64(count-k.Free), 10)), maxDelay)
		wait = max(wait, int(last+delay-now))
	}
	return wait
}

// RecordFailure counts one failed attempt on every key.
func RecordFailure(q storage.Querier, keys []ThrottleKey) error {
	for _, k := range keys {
		if _, err := q.Exec("INSERT INTO login_failures(key, count, last) VALUES (?, 1, ?) "+
			"ON CONFLICT(key) DO UPDATE SET count = count + 1, last = excluded.last", k.Key, storage.Now()); err != nil {
			return err
		}
	}
	return nil
}

// ClearUserKey: a successful sign-in clears the per-username count only, so
// a client spraying many usernames stays slowed down.
func ClearUserKey(q storage.Querier, keys []ThrottleKey) error {
	_, err := q.Exec("DELETE FROM login_failures WHERE key = ?", keys[0].Key)
	return err
}

// ForgetOldFailures drops counters nobody touched for a day.
func ForgetOldFailures(q storage.Querier, now float64) error {
	_, err := q.Exec("DELETE FROM login_failures WHERE last < ?", now-forgetAfter)
	return err
}
