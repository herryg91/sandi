//go:build !android

package filestore

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func publishBackup(dir *os.File, from, to string) error {
	err := unix.Renameat2(int(dir.Fd()), from, int(dir.Fd()), to, unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOSYS) {
		return errNoExclusiveMove
	}
	return err
}

func syncBackupDirectory(dir *os.File) error {
	err := dir.Sync()
	if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EINVAL) {
		return nil
	}
	return err
}
