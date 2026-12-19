package storage

import (
	"database/sql"
	"strconv"
)

// GetMeta reads a small key/value setting (schema version, heartbeat).
func GetMeta(q Querier, key string) (string, bool) {
	var v sql.NullString
	if err := q.QueryRow("SELECT value FROM meta WHERE key = ?", key).Scan(&v); err != nil {
		return "", false
	}
	return v.String, v.Valid
}

// SetMeta writes one setting.
func SetMeta(q Querier, key, value string) error {
	_, err := q.Exec("INSERT INTO meta(key, value) VALUES (?, ?) "+
		"ON CONFLICT(key) DO UPDATE SET value = excluded.value", key, value)
	return err
}

// FormatFloat writes a timestamp the way Python's str(float) did, so the
// heartbeat stays readable by either version.
func FormatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
