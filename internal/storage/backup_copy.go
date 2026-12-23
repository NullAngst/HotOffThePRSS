package storage

import "os"

// BackupCopy copies path to path.<tag>.bak unless that copy already exists.
// Used before a restore rewrites a data file. The copy appears in one step:
// half a copy, left by a full disk, would count as the backup from then on.
func BackupCopy(path, tag string) (string, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	dest := path + "." + tag + ".bak"
	if _, err := os.Stat(dest); err == nil {
		return dest, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return dest, AtomicWrite(dest, data, info.Mode().Perm())
}
