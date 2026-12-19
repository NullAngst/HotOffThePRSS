package scheduler

import (
	"database/sql"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// maxQueuePerCheck: digests are for busy feeds, so far more new articles
// per check are normal.
const maxQueuePerCheck = 1000

// queueToDestination puts a digest feed's new articles in a destination's
// queue instead of posting them. They are recorded as sent in the same
// transaction, so an article is queued once and only ever sent with a
// digest.
func queueToDestination(f config.Feed, hook destinations.Destination, list []articles.Article, seeded, skip map[string]bool, canSeed bool) (step, error) {
	key := destinations.Key(hook)
	label := destinations.DisplayLabel(hook)
	now := storage.Now()
	lock := hookLock(key)
	lock.Lock()
	defer lock.Unlock()
	if !seeded[key] {
		if !canSeed {
			return step{waiting: true}, nil
		}
		return step{seeded: true}, seedDestination(f, key, label, list, now)
	}
	fresh, err := freshArticles(f, key, label, list, skip, now, maxQueuePerCheck)
	if err != nil || len(fresh) == 0 {
		return step{}, err
	}
	items := make([]destinations.DigestItem, 0, len(fresh))
	for _, a := range fresh {
		art := articles.Build(f.Name, a.Entry, a.Published, "")
		items = append(items, destinations.DigestItem{ArticleID: a.AID, Title: art.Title, Link: art.Link, Published: a.Published})
	}
	err = storage.WithTx(func(tx *sql.Tx) error {
		if err := state.MarkSent(tx, key, allKeys(fresh), now); err != nil {
			return err
		}
		return state.QueueArticles(tx, key, f.ID, items, now)
	})
	return step{count: len(items)}, err
}
