package state

import "github.com/NullAngst/HotOffThePRSS/internal/storage"

// When each feed's current problem started. A fetch problem and a delivery
// problem are tracked apart; either one counts toward an alert.

// TrackIssues records the outcome of a check. delivery is nil when nothing
// was posted, which leaves the delivery problem as it was.
func TrackIssues(q storage.Querier, feedID string, now float64, fetchFailed bool, deliveryFailed *bool) error {
	if _, err := q.Exec("UPDATE feed_state SET error_since = CASE WHEN ? THEN COALESCE(error_since, ?) ELSE NULL END "+
		"WHERE feed_id = ?", boolInt(fetchFailed), now, feedID); err != nil {
		return err
	}
	if deliveryFailed != nil {
		_, err := q.Exec("UPDATE feed_state SET delivery_error_since = CASE WHEN ? THEN COALESCE(delivery_error_since, ?) "+
			"ELSE NULL END WHERE feed_id = ?", boolInt(*deliveryFailed), now, feedID)
		return err
	}
	return nil
}

// IssueSince is the start of the oldest open problem, or 0.
func IssueSince(st FeedState) float64 {
	var out float64
	for _, t := range []*float64{st.ErrorSince, st.DeliveryErrorSince} {
		if t != nil && *t != 0 && (out == 0 || *t < out) {
			out = *t
		}
	}
	return out
}
