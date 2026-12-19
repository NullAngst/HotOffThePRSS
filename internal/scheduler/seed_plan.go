package scheduler

import (
	"log"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
)

// staleSourceAfter is kept below the retention period, so a source is
// re-seeded before its memory can have been pruned.
const staleSourceAfter = state.SentRetention - 2*86400

// seedOnlyIDs is step 4: which articles only go into the memory. Sources
// read for the first time, or for the first time in so long that their
// memory may have been pruned, contribute only to the memory. An article an
// established source also carries is treated normally.
func seedOnlyIDs(f config.Feed, parsed []sourceResult, idsBySource map[string]map[string]bool, allSeeded bool, now float64) map[string]bool {
	established, firstLoad := map[string]bool{}, map[string]bool{}
	for _, r := range parsed {
		last := derefF(r.sst.LastParsed)
		isNew := last == 0 || now-last > staleSourceAfter
		target := established
		if isNew {
			target = firstLoad
		}
		for id := range idsBySource[r.url] {
			target[id] = true
		}
		if isNew && allSeeded {
			why := "new source"
			if last != 0 {
				why = "not read for " + itoa(int((now-last)/86400)) + " days"
			}
			log.Printf("[%s] %s: %s; existing articles marked as seen", f.Name, sourceName(r.url), why)
		}
	}
	out := map[string]bool{}
	for id := range firstLoad {
		if !established[id] {
			out[id] = true
		}
	}
	return out
}
