// Package container holds what the program does differently inside Docker:
// handing the data folder to PUID:PGID and dropping root.
package container

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

func envID(name string) (int, error) {
	v := os.Getenv(name)
	if v == "" {
		return 1000, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s must be a number (got %q)", name, v)
	}
	return n, nil
}

// DropRoot runs when the program starts as root with PUID set to someone
// else: it gives the data folder to PUID:PGID (only files with the wrong
// owner are touched, so this is quick after the first start), then switches
// to that user. PUID=0 keeps root. A folder that can not be handed over
// (read-only, a network share) keeps the program running as root, with a
// warning, as the Python image did.
func DropRoot(dataDir string) error {
	if os.Getuid() != 0 {
		return nil
	}
	uid, err := envID("PUID")
	if err != nil {
		return err
	}
	gid, err := envID("PGID")
	if err != nil {
		return err
	}
	if uid == 0 {
		return nil
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	failed := false
	_ = filepath.WalkDir(dataDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, err := os.Lstat(p)
		if err != nil {
			return nil
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && (int(st.Uid) != uid || int(st.Gid) != gid) {
			if os.Lchown(p, uid, gid) != nil {
				failed = true
			}
		}
		return nil
	})
	if failed {
		log.Printf("[entrypoint] could not change the owner of everything in %s", dataDir)
	}
	info, err := os.Stat(dataDir)
	if err != nil {
		return err
	}
	if st, ok := info.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != uid {
		log.Printf("[entrypoint] %s can not be given to %d:%d (read-only or network share?); running as root instead", dataDir, uid, gid)
		return nil
	}
	if err := syscall.Setgroups([]int{}); err != nil {
		return err
	}
	if err := syscall.Setgid(gid); err != nil {
		return err
	}
	if err := syscall.Setuid(uid); err != nil {
		return err
	}
	return os.Setenv("HOME", "/tmp")
}
