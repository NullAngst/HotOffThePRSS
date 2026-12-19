package scheduler

import (
	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// CheckFeed checks one feed end to end. This file owns the order of the
// steps; each step lives in its own file.
//
//  1. check_start             mark it as checking, read its state
//  2. source_fetch            download every source
//  3. source_results          record each source, sum up for the feed
//  4. seed_plan               which articles only go into the memory
//     4b. articles.FilteredOut    which articles the keyword filters leave out
//  5. feed_delivery           post to every destination, or queue for the digest
//     5b. digest_send             send the digest when it is due
//  6. check_finish            save the result and when problems started
//  7. alert_check             raise or clear an alert
func CheckFeed(f config.Feed, alerts config.Alerts) error {
	seeded, rows, allSeeded, err := startCheck(f)
	if err != nil {
		return err
	}
	results := fetchSources(f, rows, allSeeded)
	if results == nil {
		return nil // stopping; the flag is cleared at shutdown
	}
	now := storage.Now()
	fields, err := recordSourceResults(f, results, now)
	if err != nil {
		return err
	}
	delivery := nothingSent
	var parsed []sourceResult
	var sources []articles.Source
	var parsedURLs []string
	for _, r := range results {
		if r.res.Error == "" && r.res.Parsed != nil {
			parsed = append(parsed, r) // sources that answered 304 have nothing to parse
			sources = append(sources, articles.Source{URL: r.url, Feed: r.res.Parsed})
			parsedURLs = append(parsedURLs, r.url)
		}
	}
	if len(parsed) > 0 {
		list, idsBySource := articles.Collect(sources)
		skip := seedOnlyIDs(f, parsed, idsBySource, allSeeded, now)
		if out := articles.FilteredOut(f, list); len(out) > 0 {
			logf("[%s] %d article(s) left out by keyword filters", f.Name, len(out))
			for id := range out {
				skip[id] = true
			}
		}
		more, d := deliverFeed(f, list, seeded, skip, len(parsed) == len(results))
		for k, v := range more {
			fields[k] = v
		}
		delivery = d
	}
	more, d := sendDigestIfDue(f, now)
	for k, v := range more {
		fields[k] = v
	}
	delivery = combine(delivery, d)
	if err := finishCheck(f.ID, fields, parsedURLs, now, delivery); err != nil {
		return err
	}
	checkAlerts(f, now, alerts)
	return nil
}
