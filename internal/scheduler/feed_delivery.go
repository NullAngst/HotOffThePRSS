package scheduler

import (
	"fmt"
	"log"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// deliverFeed is step 5: post to every destination, or queue for the
// digest, and sum up. complete is false when a source failed.
func deliverFeed(f config.Feed, list []articles.Article, seeded, skip map[string]bool, complete bool) (state.Fields, outcome) {
	if len(f.Webhooks) == 0 {
		return state.Fields{"last_post_status": "No destinations configured", "last_post_ok": 0,
			"last_post_time": storage.Now()}, nothingSent
	}
	handle := deliverToDestination
	verb := "posted"
	if f.IsDigest() {
		handle, verb = queueToDestination, "queued"
	}
	total, seededAny, waiting := 0, false, false
	var failures []string
	for _, h := range f.Webhooks {
		if Stopping() {
			break
		}
		s, err := handle(f, h, list, seeded, skip, complete)
		if err != nil {
			log.Printf("[%s] %s: database error: %v", f.Name, destinations.DisplayLabel(h), err)
			s.failure = "Could not update the state database"
		}
		total += s.count
		seededAny = seededAny || s.seeded
		waiting = waiting || s.waiting
		if s.failure != "" {
			failures = append(failures, destinations.DisplayLabel(h)+": "+s.failure)
		}
	}
	if total > 0 {
		log.Printf("[%s] %s %d", f.Name, verb, total)
	}
	now := storage.Now()
	switch {
	case len(failures) > 0:
		extra := ""
		if len(failures) > 1 {
			extra = fmt.Sprintf(" (+%d more)", len(failures)-1)
		}
		return state.Fields{"last_post_status": failures[0] + extra, "last_post_ok": 0, "last_post_time": now}, deliveryFailed
	case total > 0 && f.IsDigest():
		return state.Fields{}, nothingSent // the digest step reports what is waiting
	case total > 0:
		return state.Fields{"last_post_status": "Posted " + count(total, "article"), "last_post_ok": 1, "last_post_time": now}, deliveryOK
	case seededAny:
		return state.Fields{"last_post_status": "New destination ready; existing articles marked as seen",
			"last_post_ok": 1, "last_post_time": now}, nothingSent
	case waiting:
		return state.Fields{"last_post_status": "New destination waits until every source loads",
			"last_post_ok": nil, "last_post_time": now}, nothingSent
	}
	return state.Fields{}, nothingSent
}
