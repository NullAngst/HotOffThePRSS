package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Error means config.json exists but can not be read.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

// Decode parses JSON the way every config reader here does: numbers kept
// exactly as written.
func Decode(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	if d.More() {
		return nil, fmt.Errorf("extra data after the JSON value")
	}
	return v, nil
}

// Load reads and normalizes config.json. A missing file is an empty config.
// A damaged one returns *Error with strict, so callers that change or prune
// things can tell "no feeds" from "could not read the feeds".
func Load(strict bool) (*Config, error) {
	path := storage.ConfigFile
	if cfg := cachedLoad(path); cfg != nil {
		return cfg, nil
	}
	before, stamped := stampOf(path)
	b, err := os.ReadFile(path)
	var raw any = map[string]any{"FEEDS": []any{}}
	if err == nil {
		raw, err = Decode(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	} else if os.IsNotExist(err) {
		err = nil
	}
	if err != nil {
		if strict {
			return nil, &Error{err.Error()}
		}
		log.Printf("Warning: config.json unreadable (%v); using empty config.", err)
		raw = map[string]any{"FEEDS": []any{}}
	}
	cfg, _ := Normalize(raw)
	if stamped && err == nil {
		storeLoad(path, before, cfg)
	}
	return cfg, nil
}

// MustLoad is Load without strict: never fails.
func MustLoad() *Config {
	cfg, _ := Load(false)
	return cfg
}

// Save writes config.json. Callers hold the "config" lock.
func Save(cfg *Config) error {
	cfg = Renormalize(cfg)
	b, err := Encode(cfg)
	if err != nil {
		return err
	}
	return storage.AtomicWrite(storage.ConfigFile, b, 0o600)
}

// Edit reads, changes and writes config.json under the lock. fn's changes
// are saved when it returns nil. A damaged file returns *Error before
// anything is written, so one edit never overwrites it.
func Edit(fn func(cfg *Config) error) error {
	unlock, err := storage.FileLock("config")
	if err != nil {
		return err
	}
	defer unlock()
	cfg, err := Load(true)
	if err != nil {
		return err
	}
	if err := fn(cfg); err != nil {
		return err
	}
	return Save(cfg)
}
