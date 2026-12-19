package storage

import (
	"os"
	"path/filepath"
	"syscall"
)

// SchedulerLock makes sure only one scheduler runs per data folder. Two of
// them would each decide the same article is new and both post it. Returns
// nil when another scheduler (this program or a Python version) holds the
// lock. Keep the file open for as long as the scheduler runs.
func SchedulerLock() *os.File {
	if EnsureDataDir() != nil {
		return nil
	}
	f, err := os.OpenFile(filepath.Join(DataDir, ".scheduler.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil
	}
	return f
}
