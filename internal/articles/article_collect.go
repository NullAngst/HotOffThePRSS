package articles

import "github.com/NullAngst/HotOffThePRSS/internal/feedparse"

// Article is one entry found in a check: its primary id, every key it is
// remembered by (the id plus usable aliases), the entry and its date.
type Article struct {
	AID       string
	Keys      []string
	Entry     *feedparse.Entry
	Published float64
}

// Source is one downloaded and parsed address of a feed.
type Source struct {
	URL  string
	Feed *feedparse.Feed
}

// Collect merges the entries of every source into one list. An article in
// several sources appears once. idsBySource is the set of primary ids each
// source carried.
func Collect(sources []Source) ([]Article, map[string]map[string]bool) {
	type found struct {
		aid     string
		e       *feedparse.Entry
		pub     float64
		aliases []string
	}
	var all []found
	seen := map[string]bool{}
	bySource := map[string]map[string]bool{}
	for _, s := range sources {
		ids := bySource[s.URL]
		if ids == nil {
			ids = map[string]bool{}
			bySource[s.URL] = ids
		}
		for _, e := range s.Feed.Entries {
			aid := EntryID(e)
			if aid == "" {
				continue
			}
			ids[aid] = true
			if seen[aid] {
				continue
			}
			seen[aid] = true
			all = append(all, found{aid, e, e.Published, EntryAliases(e, e.Published)})
		}
	}
	// An alias that two different articles share in this very download can
	// not tell them apart, so neither uses it.
	owners := map[string]map[string]bool{}
	for _, f := range all {
		for _, a := range f.aliases {
			if owners[a] == nil {
				owners[a] = map[string]bool{}
			}
			owners[a][f.aid] = true
		}
	}
	out := make([]Article, 0, len(all))
	for _, f := range all {
		keys := []string{f.aid}
		for _, a := range f.aliases {
			if len(owners[a]) == 1 {
				keys = append(keys, a)
			}
		}
		out = append(out, Article{AID: f.aid, Keys: keys, Entry: f.e, Published: f.pub})
	}
	return out, bySource
}
