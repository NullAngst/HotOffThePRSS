package state

import "github.com/NullAngst/HotOffThePRSS/internal/storage"

// LogRows is how many deliveries the dashboard shows.
const LogRows = 40

// Snapshot is everything the dashboard reads from the state database.
type Snapshot struct {
	Now        float64
	Feeds      map[string]FeedState
	Sources    map[string]map[string]SourceState
	Deliveries []Delivery
	Scheduler  SchedulerStatus
	Waiting    map[string]int
}

// DashboardSnapshot reads the dashboard's data. withSources is only needed
// by the full page; deliveriesAfter leaves out log lines the page has.
func DashboardSnapshot(withSources bool, deliveriesAfter int64) (*Snapshot, error) {
	db, err := storage.DB()
	if err != nil {
		return nil, err
	}
	s := &Snapshot{Now: storage.Now(), Sources: map[string]map[string]SourceState{}}
	if s.Feeds, err = FeedStates(db); err != nil {
		return nil, err
	}
	if withSources {
		if s.Sources, err = AllSourceStates(db); err != nil {
			return nil, err
		}
	}
	if s.Deliveries, err = RecentDeliveries(db, LogRows, deliveriesAfter); err != nil {
		return nil, err
	}
	s.Scheduler = StatusFrom(LastHeartbeat(db), s.Now)
	if s.Waiting, err = WaitingCounts(db); err != nil {
		return nil, err
	}
	return s, nil
}
