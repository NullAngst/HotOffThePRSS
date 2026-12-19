package scheduler

import (
	"fmt"
	"log"
	"net/url"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

const sourcePathLimit = 40

// sourceName is a short name for one address in messages.
func sourceName(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return raw
	}
	path := u.Path
	if pyvalue.Len(path) > sourcePathLimit {
		path = pyvalue.Cut(path, sourcePathLimit-1) + "…"
	}
	return u.Hostname() + path
}

type failure struct {
	url, err string
	n        int64
}

func failureSummary(failed []failure, sources int) string {
	f := failed[0]
	if sources == 1 {
		return f.err
	}
	s := sourceName(f.url) + ": " + f.err
	if len(failed) > 1 {
		plural := ""
		if len(failed) > 2 {
			plural = "s"
		}
		s += fmt.Sprintf(" (+%d more source%s failing)", len(failed)-1, plural)
	}
	return s
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nilIfZero(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

// recordSourceResults is step 3: save each source's result and sum them up
// for the feed. Returns the feed-level fields to save at the end.
func recordSourceResults(f config.Feed, results []sourceResult, now float64) (state.Fields, error) {
	db, err := storage.DB()
	if err != nil {
		return nil, err
	}
	var failed []failure
	redirected, redirectCode := "", 0
	for _, r := range results {
		var status any
		if r.res.Status != nil {
			status = *r.res.Status
		}
		upd := state.Fields{"last_checked": now, "status_code": status,
			"redirected_to": nilIfEmpty(r.res.RedirectedTo), "redirect_code": nilIfZero(r.res.RedirectCode)}
		if r.res.Error != "" {
			n := r.sst.Failures + 1
			upd["error"], upd["failures"] = r.res.Error, n
			failed = append(failed, failure{r.url, r.res.Error, n})
		} else {
			upd["error"], upd["failures"], upd["last_success"] = nil, 0, now
			if !r.res.NotModified {
				upd["etag"], upd["modified"] = nilIfEmpty(r.res.Etag), nilIfEmpty(r.res.Modified)
			}
		}
		if r.res.RedirectedTo != "" && redirected == "" {
			redirected, redirectCode = r.res.RedirectedTo, r.res.RedirectCode
		}
		if err := state.UpdateSourceState(db, f.ID, r.url, upd); err != nil {
			return nil, err
		}
	}
	var status any
	if len(results) == 1 && results[0].res.Status != nil {
		status = *results[0].res.Status
	}
	fields := state.Fields{"last_checked": now, "checking_since": nil, "status_code": status,
		"redirected_to": nilIfEmpty(redirected), "redirect_code": nilIfZero(redirectCode), "error": nil, "failures": 0}
	if len(failed) > 0 {
		summary := failureSummary(failed, len(results))
		var most int64
		for _, x := range failed {
			most = max(most, x.n)
		}
		fields["error"], fields["failures"] = summary, most
		log.Printf("[%s] %s", f.Name, summary)
	}
	if len(failed) < len(results) {
		fields["last_success"] = now
	}
	return fields, nil
}
