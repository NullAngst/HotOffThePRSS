package state

import (
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Articles waiting for a feed's next digest, per destination.

func nullFloat(f float64) any {
	if f == 0 {
		return nil
	}
	return f
}

// QueueArticles adds items to a destination's queue for a feed.
func QueueArticles(q storage.Querier, key, feedID string, items []destinations.DigestItem, now float64) error {
	for _, i := range items {
		if _, err := q.Exec("INSERT OR IGNORE INTO digest_queue(webhook, feed_id, article_id, title, link, published, queued_at) "+
			"VALUES (?,?,?,?,?,?,?)", key, feedID, i.ArticleID, i.Title, nullIfEmpty(i.Link), nullFloat(i.Published), now); err != nil {
			return err
		}
	}
	return nil
}

// QueuedItems is newest first, the order a digest lists them in.
func QueuedItems(q storage.Querier, key, feedID string) ([]destinations.DigestItem, error) {
	rows, err := q.Query("SELECT article_id, title, link, published FROM digest_queue WHERE webhook = ? AND feed_id = ? "+
		"ORDER BY COALESCE(published, queued_at) DESC, article_id", key, feedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []destinations.DigestItem
	for rows.Next() {
		var it destinations.DigestItem
		var link *string
		var pub *float64
		if err := rows.Scan(&it.ArticleID, &it.Title, &link, &pub); err != nil {
			return nil, err
		}
		if link != nil {
			it.Link = *link
		}
		if pub != nil {
			it.Published = *pub
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// RemoveItems takes sent articles out of the queue.
func RemoveItems(q storage.Querier, key, feedID string, ids []string) error {
	for _, a := range ids {
		if _, err := q.Exec("DELETE FROM digest_queue WHERE webhook = ? AND feed_id = ? AND article_id = ?", key, feedID, a); err != nil {
			return err
		}
	}
	return nil
}

// WaitingCounts is articles waiting per feed, counting an article once even
// when it waits for several destinations.
func WaitingCounts(q storage.Querier) (map[string]int, error) {
	rows, err := q.Query("SELECT feed_id, COUNT(DISTINCT article_id) FROM digest_queue GROUP BY feed_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// DropOrphans removes rows for a feed or destination that no longer exists.
func DropOrphans(q storage.Querier, live map[[2]string]bool) error {
	rows, err := q.Query("SELECT DISTINCT feed_id, webhook FROM digest_queue")
	if err != nil {
		return err
	}
	var gone [][2]string
	for rows.Next() {
		var p [2]string
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			rows.Close()
			return err
		}
		if !live[p] {
			gone = append(gone, p)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, p := range gone {
		if _, err := q.Exec("DELETE FROM digest_queue WHERE feed_id = ? AND webhook = ?", p[0], p[1]); err != nil {
			return err
		}
	}
	return nil
}
