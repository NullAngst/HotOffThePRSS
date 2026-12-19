package state

import "github.com/NullAngst/HotOffThePRSS/internal/storage"

// SourceState is the health and cache headers of one address of a feed.
type SourceState struct {
	FeedID       string
	URL          string
	StatusCode   *int64
	Error        *string
	RedirectedTo *string
	RedirectCode *int64
	LastChecked  *float64
	LastSuccess  *float64
	Failures     int64
	Etag         *string
	Modified     *string
	LastParsed   *float64
}

const sourceCols = "feed_id, url, status_code, error, redirected_to, redirect_code, last_checked, last_success, " +
	"failures, etag, modified, last_parsed"

func scanSource(r scanner) (SourceState, error) {
	var s SourceState
	var failures *int64
	err := r.Scan(&s.FeedID, &s.URL, &s.StatusCode, &s.Error, &s.RedirectedTo, &s.RedirectCode, &s.LastChecked,
		&s.LastSuccess, &failures, &s.Etag, &s.Modified, &s.LastParsed)
	if failures != nil {
		s.Failures = *failures
	}
	return s, err
}

// UpdateSourceState upserts columns of one source's row.
func UpdateSourceState(q storage.Querier, feedID, url string, f Fields) error {
	return upsert(q, "source_state", []string{"feed_id", "url"}, []any{feedID, url}, f)
}

// SourceStates is one feed's sources by address.
func SourceStates(q storage.Querier, feedID string) (map[string]SourceState, error) {
	rows, err := q.Query("SELECT "+sourceCols+" FROM source_state WHERE feed_id = ?", feedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]SourceState{}
	for rows.Next() {
		s, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		out[s.URL] = s
	}
	return out, rows.Err()
}

// AllSourceStates is every source, by feed id and address.
func AllSourceStates(q storage.Querier) (map[string]map[string]SourceState, error) {
	rows, err := q.Query("SELECT " + sourceCols + " FROM source_state")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]SourceState{}
	for rows.Next() {
		s, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		if out[s.FeedID] == nil {
			out[s.FeedID] = map[string]SourceState{}
		}
		out[s.FeedID][s.URL] = s
	}
	return out, rows.Err()
}

// RedirectTarget is where a source permanently moved, or "".
func RedirectTarget(q storage.Querier, feedID, url string) string {
	var s *string
	if q.QueryRow("SELECT redirected_to FROM source_state WHERE feed_id = ? AND url = ?", feedID, url).Scan(&s) != nil || s == nil {
		return ""
	}
	return *s
}
