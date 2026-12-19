package scheduler

import (
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/fetch"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// fullFetchEvery: a source is downloaded in full (no If-None-Match or
// If-Modified-Since) at least this often. A source that only ever answers
// 304 would otherwise never refresh its articles' "last seen" time, and its
// memory would be pruned.
const fullFetchEvery = 6 * 3600

type sourceResult struct {
	url string
	sst state.SourceState
	res fetch.Result
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefF(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

// fetchSources is step 2: download every source. Returns nil when the
// scheduler is stopping. No conditional download while a destination still
// needs seeding: a 304 would leave that source's articles out of the seed
// and post them later.
func fetchSources(f config.Feed, rows map[string]state.SourceState, allSeeded bool) []sourceResult {
	started := storage.Now()
	var out []sourceResult
	for _, u := range f.URLs() {
		if Stopping() {
			return nil
		}
		sst := rows[u]
		o := fetch.Options{Cookies: f.Cookies, UserAgent: f.UserAgent}
		if allSeeded && started-derefF(sst.LastParsed) < fullFetchEvery {
			o.Etag, o.Modified = deref(sst.Etag), deref(sst.Modified)
		}
		out = append(out, sourceResult{u, sst, fetch.FetchFeed(u, o)})
	}
	return out
}
