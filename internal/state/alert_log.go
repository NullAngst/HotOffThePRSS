package state

import "github.com/NullAngst/HotOffThePRSS/internal/storage"

// The Alerts page's history: every problem and recovery notice.

const keepAlerts = 500

// AlertEntry is one line of the history.
type AlertEntry struct {
	ID       int64
	TS       float64
	FeedID   *string
	FeedName *string
	Kind     string
	Message  *string
	Status   *string
	OK       int64
}

// LogAlert adds a line; kind is "problem" or "recovered".
func LogAlert(q storage.Querier, feedID, feedName, kind, message, status string, ok bool) error {
	_, err := q.Exec("INSERT INTO alerts(ts, feed_id, feed_name, kind, message, status, ok) VALUES (?,?,?,?,?,?,?)",
		storage.Now(), feedID, feedName, kind, message, status, boolInt(ok))
	return err
}

// RecentAlerts is newest first.
func RecentAlerts(q storage.Querier, limit int) ([]AlertEntry, error) {
	rows, err := q.Query("SELECT id, ts, feed_id, feed_name, kind, message, status, ok FROM alerts ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AlertEntry
	for rows.Next() {
		var a AlertEntry
		if err := rows.Scan(&a.ID, &a.TS, &a.FeedID, &a.FeedName, &a.Kind, &a.Message, &a.Status, &a.OK); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// TrimAlerts keeps the newest lines only.
func TrimAlerts(q storage.Querier) error {
	_, err := q.Exec("DELETE FROM alerts WHERE id <= (SELECT MAX(id) FROM alerts) - ?", keepAlerts)
	return err
}

// ActiveAlertCount is how many feeds have an open alert.
func ActiveAlertCount(q storage.Querier) int {
	var n int
	_ = q.QueryRow("SELECT COUNT(*) FROM feed_state WHERE alert_sent_at IS NOT NULL").Scan(&n)
	return n
}
