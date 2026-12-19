//go:build !android && !darwin && !linux && !windows

package filestore

import "os"

func publishBackup(*os.File, string, string) error { return errNoExclusiveMove }

func syncBackupDirectory(*os.File) error { return nil }
