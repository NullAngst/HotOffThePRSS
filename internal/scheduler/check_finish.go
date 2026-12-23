package scheduler

import (
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// finishCheck is step 6: save the result. Recorded last: a source only
// counts as read once its articles are in the memory of every destination
// that was ready for them.
//
// pending means articles are left for the next check. The cache headers are
// dropped then, so that check downloads the feed again. With them the site
// would answer "not modified", and the articles would sit there until the
// feed changed.
func finishCheck(feedID string, fields state.Fields, parsed []sourceResult, now float64, delivery outcome, pending bool) error {
	db, err := storage.DB()
	if err != nil {
		return err
	}
	for _, r := range parsed {
		upd := state.Fields{"last_parsed": now, "etag": nil, "modified": nil}
		if !pending {
			upd["etag"], upd["modified"] = nilIfEmpty(r.res.Etag), nilIfEmpty(r.res.Modified)
		}
		if err := state.UpdateSourceState(db, feedID, r.url, upd); err != nil {
			return err
		}
	}
	if err := state.UpdateFeedState(db, feedID, fields); err != nil {
		return err
	}
	errText, _ := fields["error"].(string)
	return state.TrackIssues(db, feedID, now, errText != "", delivery.failed())
}
