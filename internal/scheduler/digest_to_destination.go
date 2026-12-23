package scheduler

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// MaxPartsPerRound is the parts sent per round. A digest longer than this carries on at the next
// check, minutes later, until it has caught up.
var MaxPartsPerRound = 25

// PartDelay spaces out the parts of a long digest.
var PartDelay = time.Second

type digestGroup struct {
	items []destinations.DigestItem
	lines []string
}

func digestGroups(hook destinations.Destination, items []destinations.DigestItem) []digestGroup {
	lineFor, budget, measure := destinations.DigestFormat(hook)
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = lineFor(it)
	}
	var out []digestGroup
	start := 0
	for _, chunk := range destinations.SplitLines(lines, budget, measure) {
		out = append(out, digestGroup{items[start : start+len(chunk)], chunk})
		start += len(chunk)
	}
	return out
}

// digestResult is what sending one destination's digest came to.
type digestResult struct {
	articles, parts int
	failure         string
	more            bool
}

// sendDestinationDigest sends one destination's waiting articles as a
// digest: a list of headlines, split into as many messages as the service
// needs. Each part's articles leave the queue as soon as that part is sent,
// so a failure halfway only resends what was not sent.
func sendDestinationDigest(f config.Feed, hook destinations.Destination) (digestResult, error) {
	key := destinations.Key(hook)
	label := destinations.DisplayLabel(hook)
	feedName := articles.FeedName(f.Name)
	lock := hookLock(key)
	lock.Lock()
	defer lock.Unlock()
	db, err := storage.DB()
	if err != nil {
		return digestResult{}, err
	}
	items, err := state.QueuedItems(db, key, f.ID)
	if err != nil || len(items) == 0 {
		return digestResult{}, err
	}
	groups := digestGroups(hook, items)
	var r digestResult
	for i, g := range groups {
		n := i + 1
		if n > MaxPartsPerRound {
			r.more = true
			break
		}
		if Stopping() {
			r.more = true
			return r, nil
		}
		if n > 1 {
			time.Sleep(PartDelay)
		}
		ids := make([]string, len(g.items))
		for j, it := range g.items {
			ids[j] = it.ArticleID
		}
		dg := destinations.Digest{Header: destinations.DigestHeader(feedName, len(items), n, len(groups)), Lines: g.lines,
			Items: g.items, FeedName: feedName, Part: n, Parts: len(groups),
			UID: articles.ShortHash(key + "|digest|" + strings.Join(ids, "|"))}
		res := destinations.SendDigestPart(hook, dg, false)
		title := "Digest: " + count(len(g.items), "article")
		if len(groups) > 1 {
			title += fmt.Sprintf(" (part %d of %d)", n, len(groups))
		}
		uncertain := res.Uncertain && !destinations.Idempotent[hook.Type]
		if res.OK || res.Permanent || uncertain {
			// Sent, refused for good, or maybe sent: either way it must not
			// be sent again.
			if err := storage.WithTx(func(tx *sql.Tx) error { return state.RemoveItems(tx, key, f.ID, ids) }); err != nil {
				return r, err
			}
			msg := res.Message
			if uncertain {
				msg += "; not retried, so it can not be posted twice"
			}
			_ = state.LogDelivery(db, f.ID, f.Name, label, title, "", msg, res.OK)
			if res.OK {
				r.articles += len(g.items)
				r.parts++
				continue
			}
			r.failure, r.more = msg, len(groups) > n
			return r, nil
		}
		r.more = true
		if Stopping() {
			return r, nil // cut short by the stop; carries on after the restart
		}
		_ = state.LogDelivery(db, f.ID, f.Name, label, title, "", res.Message, false)
		r.failure = res.Message
		return r, nil
	}
	return r, nil
}
