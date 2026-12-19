package filestore

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func publishBackup(dir *os.File, from, to string) error {
	source, err := windows.UTF16PtrFromString(filepath.Join(dir.Name(), from))
	if err != nil {
		return err
	}
	target, err := windows.UTF16PtrFromString(filepath.Join(dir.Name(), to))
	if err != nil {
		return err
	}
	err = windows.MoveFileEx(source, target, windows.MOVEFILE_WRITE_THROUGH)
	if errors.Is(err, windows.ERROR_NOT_SUPPORTED) || errors.Is(err, windows.ERROR_INVALID_FUNCTION) {
		return errNoExclusiveMove
	}
	return err
}

func syncBackupDirectory(*os.File) error { return nil }
