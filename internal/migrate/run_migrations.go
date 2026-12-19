// Package migrate checks the data folder on start and takes over data from
// the last Python release.
//
// The Go version uses the same files in the same format: config.json
// version 5, user.json with Werkzeug password hashes, and prss_state.db at
// schema 4. Data from the last Python release is used as it is, so taking
// it over needs no conversion, and it stays readable by that release for a
// rollback. Older layouts are refused with instructions: the last Python
// release upgrades them, and this program then takes over from it.
package migrate

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/NullAngst/HotOffThePRSS/internal/articles"
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// LastPythonRelease is the commit of the last Python release, the one whose
// data this version takes over.
const LastPythonRelease = "ab2a958"

// TooOldError means the data folder comes from a Python version older than
// the last release.
type TooOldError struct{ What string }

func (e *TooOldError) Error() string {
	return e.What + ". This version takes over data from the last Python release only. Start the last " +
		"Python release (commit " + LastPythonRelease + ") on this data folder once, so it upgrades the data, " +
		"then start this version again. Docker/README.md has the steps."
}

// Initialize checks and prepares the data folder. It runs on every start
// and does nothing once everything is current. Returns lines for the log.
func Initialize() ([]string, error) {
	if err := storage.EnsureDataDir(); err != nil {
		return nil, err
	}
	unlock, err := storage.FileLock("migrate")
	if err != nil {
		return nil, err
	}
	defer unlock()
	for _, legacy := range []string{"sent_articles.yaml", "feed_state.json"} {
		if _, err := os.Stat(filepath.Join(storage.DataDir, legacy)); err == nil {
			return nil, &TooOldError{legacy + " is from a version before the state database"}
		}
	}
	var report []string
	lines, err := checkConfig()
	if err != nil {
		return nil, err
	}
	report = append(report, lines...)
	lines, err = checkUsers()
	if err != nil {
		return nil, err
	}
	report = append(report, lines...)
	lines, err = checkDatabase()
	if err != nil {
		return nil, err
	}
	report = append(report, lines...)
	report = append(report, filterWarnings()...)
	for _, l := range report {
		log.Printf("[migrate] %s", l)
	}
	return report, nil
}

func checkConfig() ([]string, error) {
	unlock, err := storage.FileLock("config")
	if err != nil {
		return nil, err
	}
	defer unlock()
	b, err := os.ReadFile(storage.ConfigFile)
	if os.IsNotExist(err) {
		return nil, config.Save(&config.Config{})
	}
	if err != nil {
		return []string{fmt.Sprintf("config.json can not be read (%v); left untouched", err)}, nil
	}
	raw, err := config.Decode(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	if err != nil {
		return []string{fmt.Sprintf("config.json can not be read (%v); left untouched", err)}, nil
	}
	m, _ := raw.(map[string]any)
	version := 0
	if m != nil {
		if v, err := strconv.Atoi(fmt.Sprint(m["version"])); err == nil {
			version = v
		}
	}
	feeds, _ := m["FEEDS"].([]any)
	if version < config.Version && len(feeds) > 0 {
		return nil, &TooOldError{fmt.Sprintf("config.json is format version %d, this version needs %d", version, config.Version)}
	}
	cfg, changed := config.Normalize(raw)
	if !changed {
		return nil, nil
	}
	if _, err := storage.BackupCopy(storage.ConfigFile, "pre-go"); err != nil {
		return nil, err
	}
	if err := config.Save(cfg); err != nil {
		return nil, err
	}
	return []string{"config.json tidied (backup: config.json.pre-go.bak)"}, nil
}

func checkUsers() ([]string, error) {
	unlock, err := storage.FileLock("users")
	if err != nil {
		return nil, err
	}
	defer unlock()
	b, err := os.ReadFile(storage.UserFile)
	if os.IsNotExist(err) || (err == nil && len(bytes.TrimSpace(b)) == 0) {
		return nil, nil
	}
	if err != nil {
		return []string{fmt.Sprintf("user.json can not be read (%v); left untouched", err)}, nil
	}
	raw, err := config.Decode(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	if err != nil {
		return []string{fmt.Sprintf("user.json can not be read (%v); left untouched", err)}, nil
	}
	if _, single := raw.(map[string]any); single {
		return nil, &TooOldError{"user.json is from the single-user versions"}
	}
	list, changed := users.Normalize(raw)
	if !changed || len(list) == 0 {
		return nil, nil
	}
	if _, err := storage.BackupCopy(storage.UserFile, "pre-go"); err != nil {
		return nil, err
	}
	if err := users.Save(list); err != nil {
		return nil, err
	}
	return []string{"user.json tidied (backup: user.json.pre-go.bak)"}, nil
}

func checkDatabase() ([]string, error) {
	db, err := storage.DB()
	if err != nil {
		return nil, err
	}
	var tables int
	_ = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'feed_state'").Scan(&tables)
	existing := tables > 0
	if err := storage.CreateTables(db); err != nil {
		return nil, err
	}
	v, _ := storage.GetMeta(db, "schema_version")
	start, _ := strconv.Atoi(v)
	switch {
	case start == storage.DBSchemaVersion:
		return nil, nil
	case start > storage.DBSchemaVersion:
		return []string{fmt.Sprintf("prss_state.db is schema %d, newer than this version knows (%d); it was left as it is",
			start, storage.DBSchemaVersion)}, nil
	case start == 0 && !existing:
		return nil, storage.SetMeta(db, "schema_version", strconv.Itoa(storage.DBSchemaVersion))
	}
	return nil, &TooOldError{fmt.Sprintf("prss_state.db is schema %d, this version needs %d", start, storage.DBSchemaVersion)}
}

// filterWarnings lists keyword filters written for Python's regular
// expressions that Go's do not accept (lookarounds and backreferences).
func filterWarnings() []string {
	cfg, err := config.Load(true)
	if err != nil {
		return nil
	}
	var out []string
	for _, f := range cfg.Feeds {
		if f.Filters == nil {
			continue
		}
		for _, t := range append(append([]string{}, f.Filters.Include...), f.Filters.Exclude...) {
			if p := articles.RuleProblem(t); p != "" {
				out = append(out, fmt.Sprintf("%s: %s It is skipped until you edit the feed.", f.Name, p))
			}
		}
	}
	return out
}
