// Package storage holds what every other part shares on disk: where the data
// files live, atomic writes, locks, the SQLite state database and its
// schema, and the session signing key.
package storage

import (
	"os"
	"path/filepath"
)

// Where every data file lives.
//
//	config.json      feeds and their destinations
//	user.json        accounts (hashed passwords)
//	secret.key       session signing key
//	prss_state.db    SQLite: seen-article memory, feed health, delivery log,
//	                 scheduler heartbeat, login throttling
//
// PRSS_DATA_DIR picks the folder; without it the data lives in the working
// directory, which is where systemd units from the Python versions pointed.
var (
	DataDir       string
	ConfigFile    string
	UserFile      string
	SecretKeyFile string
	DBFile        string
)

// SetDataDir points every data file at dir. Runs once at start; tests call
// it again to work in a throwaway folder.
func SetDataDir(dir string) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	DataDir = abs
	ConfigFile = filepath.Join(abs, "config.json")
	UserFile = filepath.Join(abs, "user.json")
	SecretKeyFile = filepath.Join(abs, "secret.key")
	DBFile = filepath.Join(abs, "prss_state.db")
}

// EnsureDataDir creates the data folder if it is missing.
func EnsureDataDir() error {
	return os.MkdirAll(DataDir, 0o755)
}

func init() {
	dir := os.Getenv("PRSS_DATA_DIR")
	if dir == "" {
		dir, _ = os.Getwd()
	}
	SetDataDir(dir)
}
