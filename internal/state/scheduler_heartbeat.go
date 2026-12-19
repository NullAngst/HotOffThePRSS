package state

import (
	"strconv"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// The scheduler writes a heartbeat every tick; the web UI and /healthz read
// it to tell whether the scheduler is running.

const staleAfter = 45

// Heartbeat records that the scheduler is alive.
func Heartbeat(q storage.Querier) error {
	return storage.SetMeta(q, "scheduler_heartbeat", storage.FormatFloat(storage.Now()))
}

// LastHeartbeat is the time of the last heartbeat, or 0.
func LastHeartbeat(q storage.Querier) float64 {
	v, _ := storage.GetMeta(q, "scheduler_heartbeat")
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f
}

// SchedulerStatus is what the masthead and /healthz show.
type SchedulerStatus struct {
	State string   `json:"state"`
	Age   *float64 `json:"age"`
	Label string   `json:"label"`
}

// StatusFrom turns a heartbeat into a status.
func StatusFrom(beat, now float64) SchedulerStatus {
	if beat == 0 {
		return SchedulerStatus{State: "down", Label: "Scheduler has not started"}
	}
	age := now - beat
	if age > staleAfter {
		return SchedulerStatus{State: "down", Age: &age, Label: "Scheduler is not running"}
	}
	return SchedulerStatus{State: "up", Age: &age, Label: "Scheduler running"}
}

// CurrentSchedulerStatus reads the heartbeat now.
func CurrentSchedulerStatus() (SchedulerStatus, error) {
	db, err := storage.DB()
	if err != nil {
		return SchedulerStatus{}, err
	}
	return StatusFrom(LastHeartbeat(db), storage.Now()), nil
}
