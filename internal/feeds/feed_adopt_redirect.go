package feeds

import (
	"database/sql"
	"errors"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Errors from AdoptRedirect.
var (
	ErrNoFeed     = errors.New("feed not found")
	ErrNoRedirect = errors.New("nothing to switch to")
)

// AdoptRedirect switches a source to the address it permanently redirects
// to, and returns the new address. oldURL names the source; empty means the
// first one.
func AdoptRedirect(id, oldURL string) (string, error) {
	cfg, err := config.Load(true)
	if err != nil {
		return "", err
	}
	f := cfg.FindFeed(id)
	if f == nil {
		return "", ErrNoFeed
	}
	if oldURL == "" {
		oldURL = f.URL
	}
	db, err := storage.DB()
	if err != nil {
		return "", err
	}
	newURL := state.RedirectTarget(db, id, oldURL)
	isSource := false
	for _, u := range f.URLs() {
		isSource = isSource || u == oldURL
	}
	if newURL == "" || !isSource {
		return "", ErrNoRedirect
	}
	err = config.Edit(func(cfg *config.Config) error {
		t := cfg.FindFeed(id)
		if t == nil {
			return ErrNoFeed
		}
		var urls []string
		seen := map[string]bool{}
		for _, u := range t.URLs() {
			if u == oldURL {
				u = newURL
			}
			if !seen[u] { // the new address may already be a source
				seen[u] = true
				urls = append(urls, u)
			}
		}
		t.URL, t.ExtraURLs = urls[0], urls[1:]
		return nil
	})
	if err != nil {
		return "", err
	}
	// Same articles at a new address: move the source's state so it is not
	// treated as a new source, and keep the seen-article memory.
	return newURL, storage.WithTx(func(tx *sql.Tx) error {
		var exists int
		_ = tx.QueryRow("SELECT 1 FROM source_state WHERE feed_id = ? AND url = ?", id, newURL).Scan(&exists)
		if exists == 1 {
			if _, err := tx.Exec("DELETE FROM source_state WHERE feed_id = ? AND url = ?", id, oldURL); err != nil {
				return err
			}
		} else if _, err := tx.Exec("UPDATE source_state SET url = ?, redirected_to = NULL, redirect_code = NULL, "+
			"etag = NULL, modified = NULL WHERE feed_id = ? AND url = ?", newURL, id, oldURL); err != nil {
			return err
		}
		return state.UpdateFeedState(tx, id, state.Fields{"redirected_to": nil, "redirect_code": nil})
	})
}
