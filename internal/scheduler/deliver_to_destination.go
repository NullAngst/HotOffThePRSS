package scheduler

import (
	"database/sql"
	"os"
	"strconv"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// PostDelay spaces out posts to one destination.
var PostDelay = 400 * time.Millisecond

// maxPostsPerCheck is PRSS_MAX_POSTS_PER_CHECK, per destination.
func maxPostsPerCheck() int {
	if n, err := strconv.Atoi(os.Getenv("PRSS_MAX_POSTS_PER_CHECK")); err == nil && n > 0 {
		return n
	}
	return 20
}

// step is what handling one destination came to.
type step struct {
	count   int
	failure string
	seeded  bool
	waiting bool
	pending bool // articles are left for the next check
}

// deliverToDestination posts a feed's new articles to one destination.
//
// Every article is recorded as sent before it is posted. A clean failure
// removes the record again so the next check retries it. Anything that goes
// wrong after the post (a crash, a full disk, a locked database) can then
// only lose a post, never repeat it on every check.
func deliverToDestination(f config.Feed, hook destinations.Destination, list []articles.Article, seeded, skip map[string]bool, canSeed bool) (step, error) {
	key := destinations.Key(hook)
	label := destinations.DisplayLabel(hook)
	now := storage.Now()
	lock := hookLock(key)
	lock.Lock()
	defer lock.Unlock()
	if !seeded[key] {
		if !canSeed {
			// A source failed this round. Seeding now would leave its
			// articles out of the memory and post them once it recovers.
			return step{waiting: true}, nil
		}
		return step{seeded: true}, seedDestination(f, key, label, list, now)
	}
	fresh, err := freshArticles(f, key, label, list, skip, now, maxPostsPerCheck())
	if err != nil {
		return step{}, err
	}
	db, err := storage.DB()
	if err != nil {
		return step{}, err
	}
	posted, refused := 0, ""
	for i, a := range fresh {
		if Stopping() {
			return step{count: posted, pending: true}, nil // the rest go out on the next check
		}
		if i > 0 {
			time.Sleep(PostDelay)
		}
		art := articles.Build(f.Name, a.Entry, a.Published, articles.ShortHash(key+"|"+a.AID))
		if err := storage.WithTx(func(tx *sql.Tx) error { return state.MarkSent(tx, key, a.Keys, storage.Now()) }); err != nil {
			return step{count: posted}, err
		}
		res := destinations.SendArticle(hook, art, false)
		if res.OK || res.Permanent {
			_ = state.LogDelivery(db, f.ID, f.Name, label, art.Title, art.Link, res.Message, res.OK)
			if res.OK {
				posted++
			} else {
				refused = res.Message
			}
			continue
		}
		if res.Uncertain && !destinations.Idempotent[hook.Type] {
			// The request went out but no answer came back, so the post may
			// well be up. Retrying risks a duplicate; keep it recorded.
			msg := res.Message + "; not retried, so it can not be posted twice"
			_ = state.LogDelivery(db, f.ID, f.Name, label, art.Title, art.Link, msg, false)
			return step{count: posted, failure: msg, pending: i < len(fresh)-1}, nil
		}
		if err := storage.WithTx(func(tx *sql.Tx) error { return state.UnmarkSent(tx, key, a.Keys) }); err != nil {
			return step{count: posted}, err
		}
		if Stopping() {
			return step{count: posted, pending: true}, nil // cut short by the stop, not a failure
		}
		_ = state.LogDelivery(db, f.ID, f.Name, label, art.Title, art.Link, res.Message, false)
		return step{count: posted, failure: res.Message, pending: true}, nil
	}
	if posted == 0 {
		// Every article was turned down for good. One refused article among
		// others that went through is only in the log; this is a problem
		// with the destination.
		return step{failure: refused}, nil
	}
	return step{count: posted}, nil
}
