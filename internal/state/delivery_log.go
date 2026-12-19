package state

import "github.com/NullAngst/HotOffThePRSS/internal/storage"

// The Recent deliveries panel: what was posted where, and what failed.

const keepDeliveries = 500

// Delivery is one line of the panel.
type Delivery struct {
	ID           int64   `json:"id"`
	TS           float64 `json:"ts"`
	FeedID       *string `json:"-"`
	FeedName     *string `json:"feed_name"`
	WebhookLabel *string `json:"webhook_label"`
	Title        *string `json:"title"`
	Link         *string `json:"link"`
	Status       *string `json:"status"`
	OK           int64   `json:"ok"`
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// LogDelivery adds a line. An empty link is stored as NULL.
func LogDelivery(q storage.Querier, feedID, feedName, label, title, link, status string, ok bool) error {
	_, err := q.Exec("INSERT INTO deliveries(ts, feed_id, feed_name, webhook_label, title, link, status, ok) "+
		"VALUES (?,?,?,?,?,?,?,?)", storage.Now(), feedID, feedName, label, title, nullIfEmpty(link), status, boolInt(ok))
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// RecentDeliveries is newest first. after leaves out rows the page already shows.
func RecentDeliveries(q storage.Querier, limit int, after int64) ([]Delivery, error) {
	rows, err := q.Query("SELECT id, ts, feed_id, feed_name, webhook_label, title, link, status, ok FROM deliveries "+
		"WHERE id > ? ORDER BY id DESC LIMIT ?", after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Delivery{}
	for rows.Next() {
		var d Delivery
		if err := rows.Scan(&d.ID, &d.TS, &d.FeedID, &d.FeedName, &d.WebhookLabel, &d.Title, &d.Link, &d.Status, &d.OK); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// TrimDeliveries keeps the newest lines only.
func TrimDeliveries(q storage.Querier) error {
	_, err := q.Exec("DELETE FROM deliveries WHERE id <= (SELECT MAX(id) FROM deliveries) - ?", keepDeliveries)
	return err
}
