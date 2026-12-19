// Package state is what prss_state.db remembers: seen articles, feed and
// source health, the delivery and alert logs, digest queues, the scheduler
// heartbeat and sign-in throttling. Column names and meanings are exactly
// those of the Python release, so the database moves over as it is.
package state

import (
	"sort"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// FeedState is one feed's row: health, last delivery, digest and alert
// bookkeeping. Nil means NULL.
type FeedState struct {
	FeedID             string
	StatusCode         *int64
	Error              *string
	RedirectedTo       *string
	RedirectCode       *int64
	LastChecked        *float64
	LastSuccess        *float64
	Failures           int64
	LastPostStatus     *string
	LastPostTime       *float64
	LastPostOK         *int64
	Etag               *string
	Modified           *string
	ForceRequested     *float64
	CheckingSince      *float64
	ErrorSince         *float64
	DeliveryErrorSince *float64
	AlertSentAt        *float64
	LastDigest         *float64
	DigestForce        *int64
	DigestContinue     *int64
}

const feedStateCols = "feed_id, status_code, error, redirected_to, redirect_code, last_checked, last_success, " +
	"failures, last_post_status, last_post_time, last_post_ok, etag, modified, force_requested, checking_since, " +
	"error_since, delivery_error_since, alert_sent_at, last_digest, digest_force, digest_continue"

type scanner interface{ Scan(dest ...any) error }

func scanFeedState(r scanner) (FeedState, error) {
	var s FeedState
	var failures *int64
	err := r.Scan(&s.FeedID, &s.StatusCode, &s.Error, &s.RedirectedTo, &s.RedirectCode, &s.LastChecked, &s.LastSuccess,
		&failures, &s.LastPostStatus, &s.LastPostTime, &s.LastPostOK, &s.Etag, &s.Modified, &s.ForceRequested,
		&s.CheckingSince, &s.ErrorSince, &s.DeliveryErrorSince, &s.AlertSentAt, &s.LastDigest, &s.DigestForce,
		&s.DigestContinue)
	if failures != nil {
		s.Failures = *failures
	}
	return s, err
}

// FeedStates is every feed's row by feed id.
func FeedStates(q storage.Querier) (map[string]FeedState, error) {
	rows, err := q.Query("SELECT " + feedStateCols + " FROM feed_state")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]FeedState{}
	for rows.Next() {
		s, err := scanFeedState(rows)
		if err != nil {
			return nil, err
		}
		out[s.FeedID] = s
	}
	return out, rows.Err()
}

// FeedStateRow is one feed's row; a zero FeedState when there is none.
func FeedStateRow(q storage.Querier, feedID string) FeedState {
	s, err := scanFeedState(q.QueryRow("SELECT "+feedStateCols+" FROM feed_state WHERE feed_id = ?", feedID))
	if err != nil {
		return FeedState{FeedID: feedID}
	}
	return s
}

// Fields are column updates. Names come from code, never from a request.
// A nil value writes NULL.
type Fields map[string]any

// upsert writes fields into table for the row identified by keys.
func upsert(q storage.Querier, table string, keyCols []string, keyVals []any, f Fields) error {
	if len(f) == 0 {
		return nil
	}
	cols := make([]string, 0, len(f))
	for c := range f {
		cols = append(cols, c)
	}
	sort.Strings(cols)
	args := append([]any{}, keyVals...)
	marks := make([]string, 0, len(keyCols)+len(cols))
	updates := make([]string, 0, len(cols))
	for range keyCols {
		marks = append(marks, "?")
	}
	for _, c := range cols {
		args = append(args, f[c])
		marks = append(marks, "?")
		updates = append(updates, c+" = excluded."+c)
	}
	_, err := q.Exec("INSERT INTO "+table+"("+strings.Join(append(append([]string{}, keyCols...), cols...), ", ")+
		") VALUES ("+strings.Join(marks, ", ")+") ON CONFLICT("+strings.Join(keyCols, ", ")+") DO UPDATE SET "+
		strings.Join(updates, ", "), args...)
	return err
}

// UpdateFeedState upserts columns of one feed's row.
func UpdateFeedState(q storage.Querier, feedID string, f Fields) error {
	return upsert(q, "feed_state", []string{"feed_id"}, []any{feedID}, f)
}

// RequestForceCheck queues a check for the scheduler's next tick.
func RequestForceCheck(feedID string) error {
	db, err := storage.DB()
	if err != nil {
		return err
	}
	return UpdateFeedState(db, feedID, Fields{"force_requested": storage.Now()})
}

// ClearCheckingFlags: no check is running when the scheduler starts or stops.
func ClearCheckingFlags(q storage.Querier) error {
	_, err := q.Exec("UPDATE feed_state SET checking_since = NULL")
	return err
}
