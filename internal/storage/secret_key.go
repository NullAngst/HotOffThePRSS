package storage

import (
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	keyBytes    = 32
	minKeyBytes = 16
)

func readKey() []byte {
	b, err := os.ReadFile(SecretKeyFile)
	if err != nil {
		return nil
	}
	return b
}

// createKey creates the key only if no file exists. os.Link fails when the
// target exists, so when two processes start at once exactly one wins.
func createKey() {
	f, err := os.CreateTemp(DataDir, ".tmp_key_")
	if err != nil {
		return
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	key := make([]byte, keyBytes)
	_, _ = rand.Read(key)
	_, err = f.Write(key)
	if err == nil {
		err = f.Sync()
	}
	f.Close()
	if err != nil {
		return
	}
	_ = os.Chmod(tmp, 0o600)
	_ = os.Link(tmp, SecretKeyFile)
}

// replaceShortKey replaces a key file cut short by a full disk or a crash,
// under a lock and only if it is still short once the lock is held.
func replaceShortKey() {
	unlock, err := FileLock("secret")
	if err != nil {
		return
	}
	defer unlock()
	if k := readKey(); len(k) < minKeyBytes {
		log.Print("[secret] secret.key was empty or too short; created a new one. Everyone has to sign in again.")
		key := make([]byte, keyBytes)
		_, _ = rand.Read(key)
		_ = AtomicWrite(SecretKeyFile, key, 0o600)
	}
}

// SecretKey returns the key that signs session cookies, created once and
// kept in the data folder so sessions survive restarts and upgrades.
func SecretKey() ([]byte, error) {
	if err := EnsureDataDir(); err != nil {
		return nil, err
	}
	for i := 0; i < 50; i++ {
		k := readKey()
		if len(k) >= minKeyBytes {
			return k, nil
		}
		if k == nil {
			if _, err := os.Stat(SecretKeyFile); os.IsNotExist(err) {
				createKey()
				continue
			}
		}
		replaceShortKey()
		time.Sleep(20 * time.Millisecond)
	}
	return nil, fmt.Errorf("could not create or read %s", filepath.Base(SecretKeyFile))
}
