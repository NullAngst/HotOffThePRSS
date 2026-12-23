package destinations

import "time"

// Stopping reports whether the program is shutting down. The scheduler sets
// it, so waiting out a rate limit does not hold up a stop.
var Stopping = func() bool { return false }

const waitStep = 200 * time.Millisecond

// wait sleeps for d. It returns false if a shutdown cut it short.
func wait(d time.Duration) bool {
	for until := time.Now().Add(d); ; {
		if Stopping() {
			return false
		}
		left := time.Until(until)
		if left <= 0 {
			return true
		}
		time.Sleep(min(left, waitStep))
	}
}
