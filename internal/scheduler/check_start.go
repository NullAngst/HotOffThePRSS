package scheduler

import (
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// startCheck is step 1: mark the feed as being checked and read what the
// check needs. allSeeded is true when every destination of the feed has
// already been seeded.
func startCheck(f config.Feed) (seeded map[string]bool, sources map[string]state.SourceState, allSeeded bool, err error) {
	db, err := storage.DB()
	if err != nil {
		return nil, nil, false, err
	}
	if err = state.UpdateFeedState(db, f.ID, state.Fields{"checking_since": storage.Now(), "force_requested": nil}); err != nil {
		return
	}
	if seeded, err = state.SeededKeys(db, f.ID); err != nil {
		return
	}
	if sources, err = state.SourceStates(db, f.ID); err != nil {
		return
	}
	allSeeded = len(f.Webhooks) > 0
	for _, h := range f.Webhooks {
		if !seeded[destinations.Key(h)] {
			allSeeded = false
		}
	}
	return
}
