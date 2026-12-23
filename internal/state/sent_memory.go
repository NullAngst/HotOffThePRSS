package state

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Which articles each destination has already received, and which (feed,
// destination) pairs have been seeded. Memory is keyed by the destination's
// key, never by the feed, so two feeds sharing a destination share one
// memory.

const chunk = 500

func unique(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, i := range ids {
		if !seen[i] {
			seen[i] = true
			out = append(out, i)
		}
	}
	return out
}

// MarkSent records ids as sent, or refreshes their "last seen" time.
func MarkSent(q storage.Querier, key string, ids []string, now float64) error {
	for _, id := range unique(ids) {
		if _, err := q.Exec("INSERT INTO sent(webhook, article_id, first_sent, last_seen) VALUES (?,?,?,?) "+
			"ON CONFLICT(webhook, article_id) DO UPDATE SET last_seen = excluded.last_seen", key, id, now, now); err != nil {
			return err
		}
	}
	return nil
}

// UnmarkSent forgets ids again after a clean failure.
func UnmarkSent(q storage.Querier, key string, ids []string) error {
	for _, id := range ids {
		if _, err := q.Exec("DELETE FROM sent WHERE webhook = ? AND article_id = ?", key, id); err != nil {
			return err
		}
	}
	return nil
}

// KnownIDs is the subset of ids the destination already has.
func KnownIDs(q storage.Querier, key string, ids []string) (map[string]bool, error) {
	known := map[string]bool{}
	ids = unique(ids)
	for i := 0; i < len(ids); i += chunk {
		part := ids[i:min(i+chunk, len(ids))]
		args := make([]any, 0, len(part)+1)
		args = append(args, key)
		for _, id := range part {
			args = append(args, id)
		}
		rows, err := q.Query("SELECT article_id FROM sent WHERE webhook = ? AND article_id IN ("+
			strings.TrimSuffix(strings.Repeat("?,", len(part)), ",")+")", args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			known[id] = true
		}
		// A read that broke off would make sent articles look new.
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return known, nil
}

// SeededKeys is the destinations already seeded for a feed.
func SeededKeys(q storage.Querier, feedID string) (map[string]bool, error) {
	rows, err := q.Query("SELECT webhook FROM seeded WHERE feed_id = ?", feedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out[k] = true
	}
	return out, rows.Err()
}

// MarkSeeded records that a destination has the feed's articles in memory.
func MarkSeeded(q storage.Querier, feedID, key string, now float64) error {
	_, err := q.Exec("INSERT OR REPLACE INTO seeded(feed_id, webhook, seeded_at) VALUES (?,?,?)", feedID, key, now)
	return err
}
