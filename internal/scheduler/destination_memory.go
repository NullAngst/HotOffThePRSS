package scheduler

import (
	"database/sql"
	"fmt"
	"log"
	"sort"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// recentWindow: dated articles older than this are never posted.
const recentWindow = 24 * 3600

func allKeys(list []articles.Article) []string {
	var out []string
	for _, a := range list {
		out = append(out, a.Keys...)
	}
	return out
}

// seedDestination: the first time this feed goes to this destination,
// remember every article currently in the feed without sending any.
func seedDestination(f config.Feed, key, label string, list []articles.Article, now float64) error {
	err := storage.WithTx(func(tx *sql.Tx) error {
		if err := state.MarkSent(tx, key, allKeys(list), now); err != nil {
			return err
		}
		return state.MarkSeeded(tx, f.ID, key, now)
	})
	if err == nil {
		log.Printf("[%s] seeded %d article(s) for %s", f.Name, len(list), label)
	}
	return err
}

// freshArticles refreshes the memory and returns the articles to send,
// oldest first. skip ids are remembered as seen and never sent (new sources,
// keyword filters). Beyond limit the oldest are skipped and logged, which
// guards against a feed that suddenly changes every article's id.
func freshArticles(f config.Feed, key, label string, list []articles.Article, skip map[string]bool, now float64, limit int) ([]articles.Article, error) {
	db, err := storage.DB()
	if err != nil {
		return nil, err
	}
	known, err := state.KnownIDs(db, key, allKeys(list))
	if err != nil {
		return nil, err
	}
	var old, fresh, skipped []articles.Article
	cutoff := now - recentWindow
	for _, a := range list {
		isKnown := false
		for _, k := range a.Keys {
			if known[k] {
				isKnown = true
				break
			}
		}
		switch {
		case isKnown:
			old = append(old, a)
		case skip[a.AID]:
			skipped = append(skipped, a)
		case a.Published == 0 || a.Published >= cutoff:
			// Undated entries are eligible; the seeded memory keeps them from repeating.
			fresh = append(fresh, a)
		}
	}
	// Refresh "last seen" and record every key of a known article, so it is
	// still recognized if the feed later changes one of them.
	if err := storage.WithTx(func(tx *sql.Tx) error {
		if err := state.MarkSent(tx, key, allKeys(old), now); err != nil {
			return err
		}
		return state.MarkSent(tx, key, allKeys(skipped), now)
	}); err != nil {
		return nil, err
	}
	sort.SliceStable(fresh, func(i, j int) bool { return fresh[i].Published < fresh[j].Published })
	if len(fresh) > limit {
		over := fresh[:len(fresh)-limit]
		fresh = fresh[len(fresh)-limit:]
		if err := storage.WithTx(func(tx *sql.Tx) error {
			if err := state.MarkSent(tx, key, allKeys(over), now); err != nil {
				return err
			}
			return state.LogDelivery(tx, f.ID, f.Name, label, fmt.Sprintf("%d older article(s) not posted", len(over)), "",
				fmt.Sprintf("Skipped: more than %d new articles in one check", limit), false)
		}); err != nil {
			return nil, err
		}
	}
	return fresh, nil
}
