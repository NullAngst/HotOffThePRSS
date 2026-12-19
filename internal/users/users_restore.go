package users

import (
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Restore replaces every account with the ones in an uploaded backup.
// Returns the count.
func Restore(data any) (int, error) {
	raw, ok := data.([]any)
	if m, isMap := data.(map[string]any); isMap {
		raw, ok = []any{m}, true
	}
	if !ok || len(raw) == 0 {
		return 0, fail("That file does not contain any users.")
	}
	if len(raw) > 1 {
		hasOwner := false
		for _, r := range raw {
			if m, ok := r.(map[string]any); ok && m["role"] == RoleOwner {
				hasOwner = true
			}
		}
		if !hasOwner {
			return 0, fail("That file has no owner account; restoring it would lock everyone out.")
		}
	}
	list, _ := Normalize(raw)
	if len(list) == 0 {
		return 0, fail("None of the users in that file have a username and password.")
	}
	unlock, err := storage.FileLock("users")
	if err != nil {
		return 0, err
	}
	defer unlock()
	if _, err := storage.BackupCopy(storage.UserFile, time.Now().Format("pre-restore-20060102-150405")); err != nil {
		return 0, err
	}
	return len(list), Save(list)
}
