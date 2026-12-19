package state

import (
	"sort"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Problem is one feed with an open problem, for the Alerts page.
type Problem struct {
	ID           string
	Name         string
	Active       bool
	Since        float64
	Error        string
	Delivery     string
	AlertEnabled bool
	Raised       float64 // alert already raised for this problem, or 0
	AlertAt      float64
}

// AlertsOverview is the Alerts page's data.
type AlertsOverview struct {
	Now      float64
	Problems []Problem
	History  []AlertEntry
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Overview gathers current problems and the alert history.
func Overview(cfg *config.Config) (*AlertsOverview, error) {
	db, err := storage.DB()
	if err != nil {
		return nil, err
	}
	states, err := FeedStates(db)
	if err != nil {
		return nil, err
	}
	history, err := RecentAlerts(db, 100)
	if err != nil {
		return nil, err
	}
	out := &AlertsOverview{Now: storage.Now(), History: history}
	for _, f := range cfg.Feeds {
		st := states[f.ID]
		since := IssueSince(st)
		if since == 0 {
			continue
		}
		p := Problem{ID: f.ID, Name: f.Name, Active: f.Active, Since: since, AlertEnabled: f.AlertEnabled,
			AlertAt: since + float64(f.AlertAfter)}
		if st.ErrorSince != nil {
			p.Error = deref(st.Error)
		}
		if st.DeliveryErrorSince != nil {
			p.Delivery = deref(st.LastPostStatus)
		}
		if st.AlertSentAt != nil && *st.AlertSentAt >= since {
			p.Raised = *st.AlertSentAt
		}
		out.Problems = append(out.Problems, p)
	}
	sort.SliceStable(out.Problems, func(i, j int) bool { return out.Problems[i].Since < out.Problems[j].Since })
	return out, nil
}

// CurrentAlertCount is the number shown on the Alerts tab.
func CurrentAlertCount() int {
	db, err := storage.DB()
	if err != nil {
		return 0
	}
	return ActiveAlertCount(db)
}
