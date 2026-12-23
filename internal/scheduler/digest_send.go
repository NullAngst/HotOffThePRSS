package scheduler

import (
	"log"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

func waitingStatus(n int) string {
	return count(n, "article") + " waiting for the next digest"
}

// sendDigestIfDue is step 5b: send the digest when it is due, when Send
// digest now was pressed, or while a long digest is still catching up. A
// feed switched from digest back to instant posting sends what was waiting.
func sendDigestIfDue(f config.Feed, now float64) (state.Fields, outcome) {
	db, err := storage.DB()
	if err != nil {
		return state.Fields{}, nothingSent
	}
	st := state.FeedStateRow(db, f.ID)
	counts, _ := state.WaitingCounts(db)
	waiting := counts[f.ID]
	digest := f.IsDigest()
	if !digest && waiting == 0 {
		if st.LastDigest != nil {
			// Switched to instant posting. Forget the old schedule, or a later
			// switch back would find a digest long overdue and send it at once.
			return state.Fields{"last_digest": nil}, nothingSent
		}
		return state.Fields{}, nothingSent
	}
	last := derefF(st.LastDigest)
	if digest && last == 0 {
		return state.Fields{"last_digest": now}, nothingSent // the first window starts now
	}
	nxt := now
	if digest {
		nxt = config.NextDigestTime(f, last)
	}
	due := nxt != 0 && nxt <= now
	force := st.DigestForce != nil && *st.DigestForce != 0
	cont := st.DigestContinue != nil && *st.DigestContinue != 0
	if !(due || force || cont) {
		if waiting > 0 {
			return state.Fields{"last_post_status": waitingStatus(waiting), "last_post_ok": 1}, nothingSent
		}
		return state.Fields{}, nothingSent
	}
	fields := state.Fields{"digest_force": 0, "digest_continue": 0}
	if due && digest {
		fields["last_digest"] = config.LatestSlot(f, last, now)
	}
	var sentArticles, parts int
	var failures []string
	more := false
	for _, h := range f.Webhooks {
		r, err := sendDestinationDigest(f, h)
		if err != nil {
			r.failure = "Could not update the state database"
		}
		sentArticles += r.articles
		parts += r.parts
		more = more || r.more
		if r.failure != "" {
			failures = append(failures, destinations.DisplayLabel(h)+": "+r.failure)
		}
	}
	// Carry on at the next check only after a clean round. After a failure
	// the unsent articles stay queued for the next digest time, instead of
	// retrying a broken destination every few seconds.
	if more && len(failures) == 0 {
		fields["digest_continue"] = 1
	}
	if len(failures) > 0 {
		fields["last_post_status"], fields["last_post_ok"], fields["last_post_time"] = failures[0], 0, storage.Now()
		return fields, deliveryFailed
	}
	if sentArticles > 0 {
		log.Printf("[%s] digest sent: %d article(s) in %d message(s)", f.Name, sentArticles, parts)
		status := "Sent a digest of " + count(sentArticles, "article")
		if parts > 1 {
			status += " in " + itoa(parts) + " messages"
		}
		if more {
			status += "; more parts follow"
		}
		fields["last_post_status"], fields["last_post_ok"], fields["last_post_time"] = status, 1, storage.Now()
		return fields, deliveryOK
	}
	if due {
		fields["last_post_status"], fields["last_post_ok"] = "Digest due, nothing new to send", 1
	}
	return fields, nothingSent
}
