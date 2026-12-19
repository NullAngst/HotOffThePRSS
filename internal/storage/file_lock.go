package storage

import (
	"os"
	"path/filepath"
	"syscall"
)

// FileLock takes the advisory lock called name and returns its release
// function. The same lock files as the Python versions (.config.lock,
// .users.lock, ...) are used, so nothing changes for anyone reading the
// data folder.
//
// Each lock is a dedicated file that is never replaced. Locking the data file
// itself does not work, because AtomicWrite swaps in a new inode and the lock
// would stay on the old one. flock locks belong to the open file, so two
// goroutines of this process exclude each other too.
func FileLock(name string) (func(), error) {
	if err := EnsureDataDir(); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(DataDir, "."+name+".lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}
