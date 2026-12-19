package scheduler

import (
	"log"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/durationtext"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

const alertFeedName = "Hot Off The PRSS alerts"

func problemText(st state.FeedState) string {
	var parts []string
	if st.ErrorSince != nil && deref(st.Error) != "" {
		parts = append(parts, "Checking the feed fails: "+*st.Error)
	}
	if st.DeliveryErrorSince != nil && deref(st.LastPostStatus) != "" {
		parts = append(parts, "Posting fails: "+*st.LastPostStatus)
	}
	if len(parts) == 0 {
		return "The feed has a problem"
	}
	return strings.Join(parts, ". ")
}

// sendAlert returns the status text and whether every destination took it.
func sendAlert(dests []destinations.Destination, title, summary string) (string, bool) {
	if len(dests) == 0 {
		return "Not sent: no alert destination is set", false
	}
	a := destinations.Article{Title: title, Summary: summary, Published: storage.Now(), FeedName: alertFeedName}
	var parts []string
	ok := true
	for _, d := range dests {
		r := destinations.SendArticle(d, a, false)
		ok = ok && r.OK
		parts = append(parts, destinations.DisplayLabel(d)+": "+r.Message)
	}
	return strings.Join(parts, "; "), ok
}

// checkAlerts is step 7: raise an alert when a feed's problem has lasted
// longer than its alert time, and send a recovery notice once it is fixed.
// One alert per problem, never one per check. With no alert destination the
// alert is still listed on the Alerts page; nothing is sent, nothing fails.
func checkAlerts(f config.Feed, now float64, alerts config.Alerts) {
	db, err := storage.DB()
	if err != nil {
		return
	}
	st := state.FeedStateRow(db, f.ID)
	since := state.IssueSince(st)
	raised := derefF(st.AlertSentAt)
	if since == 0 {
		if raised != 0 {
			// Fixed. Only a feed that had an alert gets a recovery notice.
			summary := "Back to normal after " + durationtext.Text(now-raised) + " since the alert."
			status, ok := sendAlert(alerts.Destinations, "Feed working again: "+f.Name, summary)
			_ = state.UpdateFeedState(db, f.ID, state.Fields{"alert_sent_at": nil})
			_ = state.LogAlert(db, f.ID, f.Name, "recovered", summary, status, ok)
			log.Printf("[%s] recovered; %s", f.Name, status)
		}
		return
	}
	if raised != 0 && raised >= since {
		return // already alerted for this problem
	}
	if !f.AlertEnabled || now-since < float64(f.AlertAfter) {
		return
	}
	summary := problemText(st) + ". Going on for " + durationtext.Text(now-since) + "."
	status, ok := sendAlert(alerts.Destinations, "Feed problem: "+f.Name, summary)
	_ = state.UpdateFeedState(db, f.ID, state.Fields{"alert_sent_at": now})
	_ = state.LogAlert(db, f.ID, f.Name, "problem", summary, status, ok)
	log.Printf("[%s] alert raised; %s", f.Name, status)
}
