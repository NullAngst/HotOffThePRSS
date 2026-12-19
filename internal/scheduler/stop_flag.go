// Package scheduler checks feeds on their interval and posts new articles.
// check_feed.go owns the order of one check; each step is its own file.
package scheduler

import "sync/atomic"

// stopping is set when the scheduler is asked to stop. Long loops check it,
// so a docker stop finishes the current post and leaves the rest for the
// next start.
var stopping atomic.Bool

// Stopping reports whether a stop was requested.
func Stopping() bool { return stopping.Load() }

// ResetStop clears a stop request, for tests that start several schedulers.
func ResetStop() { stopping.Store(false) }
