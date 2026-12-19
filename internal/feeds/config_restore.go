package feeds

import (
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// ExportConfig is config.json as a download.
func ExportConfig() ([]byte, error) {
	unlock, err := storage.FileLock("config")
	if err != nil {
		return nil, err
	}
	defer unlock()
	cfg, err := config.Load(true)
	if err != nil {
		return nil, err
	}
	return config.Encode(cfg)
}

// RestoreConfig replaces every feed with the ones in data and returns the
// count. Articles already seen are not posted again: memory is per
// destination, and destinations never posted to are seeded first.
func RestoreConfig(data any) (int, error) {
	m, ok := data.(map[string]any)
	list, isList := m["FEEDS"].([]any)
	if !ok || !isList {
		return 0, &users.ActionError{Msg: "That file has no FEEDS list, so it is not a Hot Off The PRSS config."}
	}
	cfg, _ := config.Normalize(data)
	if len(list) > 0 && len(cfg.Feeds) == 0 {
		return 0, &users.ActionError{Msg: "None of the feeds in that file have an address."}
	}
	unlock, err := storage.FileLock("config")
	if err != nil {
		return 0, err
	}
	defer unlock()
	if _, err := storage.BackupCopy(storage.ConfigFile, time.Now().Format("pre-restore-20060102-150405")); err != nil {
		return 0, err
	}
	return len(cfg.Feeds), config.Save(cfg)
}
