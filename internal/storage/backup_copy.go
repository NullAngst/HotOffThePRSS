package storage

import (
	"io"
	"os"
)

// BackupCopy copies path to path.<tag>.bak unless that copy already exists.
// Used before a restore rewrites a data file.
func BackupCopy(path, tag string) (string, error) {
	src, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer src.Close()
	dest := path + "." + tag + ".bak"
	if _, err := os.Stat(dest); err == nil {
		return dest, nil
	}
	info, err := src.Stat()
	if err != nil {
		return "", err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, src); err != nil {
		out.Close()
		return "", err
	}
	return dest, out.Close()
}
