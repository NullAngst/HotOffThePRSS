package storage

import (
	"os"
	"path/filepath"
)

// AtomicWrite replaces path with data in one step, so a crash mid-write
// never leaves half a file.
func AtomicWrite(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp_")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			os.Remove(tmp)
		}
	}()
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmp, mode)
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	ok = true
	return nil
}
