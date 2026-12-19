package state

import (
	"database/sql"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// SentRetention: sent-article memory is pruned by the last time the article
// was in the feed, not by when it was sent. Anything still in a feed is never
// pruned, which stops undated or long-lived items from being posted again.
const SentRetention = 30 * 86400

// orphanGrace keeps the memory of a destination removed from every feed for
// a day, in case of an accidental delete followed by a re-add or restore.
const orphanGrace = 86400

func pairs2(q storage.Querier, query string) ([][2]string, error) {
	rows, err := q.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var p [2]string
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func singles(q storage.Querier, query string) ([]string, error) {
	rows, err := q.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// PruneState drops state for feeds, sources and destinations that no longer
// exist, and trims the logs. The scheduler runs it every few minutes.
func PruneState(cfg *config.Config) error {
	now := storage.Now()
	feedIDs := map[string]bool{}
	live := map[[2]string]bool{}
	sources := map[[2]string]bool{}
	hooks := map[string]bool{}
	for _, f := range cfg.Feeds {
		feedIDs[f.ID] = true
		for _, h := range f.Webhooks {
			k := destinations.Key(h)
			live[[2]string{f.ID, k}] = true
			hooks[k] = true
		}
		for _, u := range f.URLs() {
			sources[[2]string{f.ID, u}] = true
		}
	}
	return storage.WithTx(func(tx *sql.Tx) error {
		ids, err := singles(tx, "SELECT feed_id FROM feed_state")
		if err != nil {
			return err
		}
		for _, id := range ids {
			if !feedIDs[id] {
				if _, err := tx.Exec("DELETE FROM feed_state WHERE feed_id = ?", id); err != nil {
					return err
				}
			}
		}
		srcs, err := pairs2(tx, "SELECT feed_id, url FROM source_state")
		if err != nil {
			return err
		}
		for _, p := range srcs {
			if !sources[p] {
				if _, err := tx.Exec("DELETE FROM source_state WHERE feed_id = ? AND url = ?", p[0], p[1]); err != nil {
					return err
				}
			}
		}
		seeded, err := pairs2(tx, "SELECT feed_id, webhook FROM seeded")
		if err != nil {
			return err
		}
		for _, p := range seeded {
			if !live[p] {
				if _, err := tx.Exec("DELETE FROM seeded WHERE feed_id = ? AND webhook = ?", p[0], p[1]); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec("DELETE FROM sent WHERE last_seen < ?", now-SentRetention); err != nil {
			return err
		}
		sentHooks, err := singles(tx, "SELECT DISTINCT webhook FROM sent")
		if err != nil {
			return err
		}
		for _, h := range sentHooks {
			if !hooks[h] {
				if _, err := tx.Exec("DELETE FROM sent WHERE webhook = ? AND last_seen < ?", h, now-orphanGrace); err != nil {
					return err
				}
			}
		}
		if err := DropOrphans(tx, live); err != nil {
			return err
		}
		if err := TrimDeliveries(tx); err != nil {
			return err
		}
		if err := TrimAlerts(tx); err != nil {
			return err
		}
		return ForgetOldFailures(tx, now)
	})
}
