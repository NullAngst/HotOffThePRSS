package scheduler

import (
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// finishCheck is step 6: save the result. Recorded last: a source only
// counts as read once its articles are in the memory of every destination
// that was ready for them.
func finishCheck(feedID string, fields state.Fields, parsedURLs []string, now float64, delivery outcome) error {
	db, err := storage.DB()
	if err != nil {
		return err
	}
	for _, u := range parsedURLs {
		if err := state.UpdateSourceState(db, feedID, u, state.Fields{"last_parsed": now}); err != nil {
			return err
		}
	}
	if err := state.UpdateFeedState(db, feedID, fields); err != nil {
		return err
	}
	errText, _ := fields["error"].(string)
	return state.TrackIssues(db, feedID, now, errText != "", delivery.failed())
}
