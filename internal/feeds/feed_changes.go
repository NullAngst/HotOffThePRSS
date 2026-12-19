// Package feeds holds the changes to feeds that the web UI asks for: add,
// edit, delete, pause, reorder, Edit all, switching to a moved address,
// backups and OPML. Each change reads and writes config.json under its lock.
package feeds

import (
	"database/sql"
	"sort"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Add appends a feed made of form fields. Its first check marks existing
// articles as seen.
func Add(fields map[string]any) error {
	return config.Edit(func(cfg *config.Config) error {
		m := map[string]any{"id": users.NewUUID()}
		for k, v := range fields {
			m[k] = v
		}
		if f, ok := config.FeedFromMap(m, cfg.Alerts.DefaultAfter); ok {
			cfg.Feeds = append(cfg.Feeds, f)
		}
		return nil
	})
}

// Edit saves form fields onto a feed. Returns false if the feed was deleted
// meanwhile. New or changed source addresses need nothing here: a source's
// first load marks its articles as seen by itself. Different cookies change
// what every source shows (a signed-in view has threads a guest never saw),
// so the whole feed is seeded again.
func Edit(id string, fields map[string]any) (bool, error) {
	found, reseed := false, false
	err := config.Edit(func(cfg *config.Config) error {
		for i, f := range cfg.Feeds {
			if f.ID != id {
				continue
			}
			found = true
			newCookies, _ := fields["cookies"].(string)
			reseed = f.Cookies != newCookies
			m := f.ToMap()
			delete(m, "extra_urls")
			for k, v := range fields {
				m[k] = v
			}
			if nf, ok := config.FeedFromMap(m, cfg.Alerts.DefaultAfter); ok {
				cfg.Feeds[i] = nf
			}
		}
		return nil
	})
	if err != nil || !found {
		return found, err
	}
	if reseed {
		err = storage.WithTx(func(tx *sql.Tx) error {
			if _, err := tx.Exec("DELETE FROM seeded WHERE feed_id = ?", id); err != nil {
				return err
			}
			if _, err := tx.Exec("UPDATE source_state SET etag = NULL, modified = NULL WHERE feed_id = ?", id); err != nil {
				return err
			}
			return state.UpdateFeedState(tx, id, state.Fields{"redirected_to": nil, "redirect_code": nil})
		})
	}
	return true, err
}

// Delete removes a feed and returns it, or nil. Its destinations' memory is
// kept for a day in case the feed is restored.
func Delete(id string) (*config.Feed, error) {
	var removed *config.Feed
	err := config.Edit(func(cfg *config.Config) error {
		kept := cfg.Feeds[:0]
		for _, f := range cfg.Feeds {
			if f.ID == id {
				f := f
				removed = &f
				continue
			}
			kept = append(kept, f)
		}
		cfg.Feeds = kept
		return nil
	})
	if err != nil || removed == nil {
		return removed, err
	}
	return removed, storage.WithTx(func(tx *sql.Tx) error {
		for _, t := range []string{"feed_state", "source_state", "seeded"} {
			if _, err := tx.Exec("DELETE FROM "+t+" WHERE feed_id = ?", id); err != nil {
				return err
			}
		}
		return nil
	})
}

// TogglePause pauses or resumes a feed; returns it after the change, or nil.
func TogglePause(id string) (*config.Feed, error) {
	var out *config.Feed
	err := config.Edit(func(cfg *config.Config) error {
		if f := cfg.FindFeed(id); f != nil {
			f.Active = !f.Active
			c := *f
			out = &c
		}
		return nil
	})
	return out, err
}

// Reorder saves the dashboard's order for everyone. Feeds missing from order
// keep their relative order at the end.
func Reorder(order []string) error {
	pos := map[string]int{}
	for i, id := range order {
		if _, ok := pos[id]; !ok {
			pos[id] = i
		}
	}
	return config.Edit(func(cfg *config.Config) error {
		sort.SliceStable(cfg.Feeds, func(i, j int) bool {
			pi, ok := pos[cfg.Feeds[i].ID]
			if !ok {
				pi = len(pos)
			}
			pj, ok := pos[cfg.Feeds[j].ID]
			if !ok {
				pj = len(pos)
			}
			return pi < pj
		})
		return nil
	})
}

// BulkUpdate is Edit all: the interval and active state of many feeds at
// once. interval 0 and active nil leave that setting as it is. Returns how
// many feeds actually changed.
func BulkUpdate(ids map[string]bool, interval int, active *bool) (int, error) {
	changed := 0
	err := config.Edit(func(cfg *config.Config) error {
		for i := range cfg.Feeds {
			f := &cfg.Feeds[i]
			if !ids[f.ID] {
				continue
			}
			before := [2]any{f.UpdateInterval, f.Active}
			if interval != 0 {
				f.UpdateInterval = interval
			}
			if active != nil {
				f.Active = *active
			}
			if before != [2]any{f.UpdateInterval, f.Active} {
				changed++
			}
		}
		return nil
	})
	return changed, err
}

// RequestDigestNow makes the scheduler send what is waiting at its next tick.
func RequestDigestNow(id string) error {
	db, err := storage.DB()
	if err != nil {
		return err
	}
	return state.UpdateFeedState(db, id, state.Fields{"digest_force": 1, "force_requested": storage.Now()})
}

// SaveAlertSettings saves where alerts go and the alert time for new feeds.
func SaveAlertSettings(alerts config.Alerts) error {
	return config.Edit(func(cfg *config.Config) error {
		cfg.Alerts = alerts
		return nil
	})
}
