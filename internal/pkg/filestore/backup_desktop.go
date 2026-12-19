//go:build !android

package filestore

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

var errNoExclusiveMove = errors.New("exclusive move unavailable")

func (Desktop) ReadBackupSource(ctx context.Context, loc string, max int) ([]byte, error) {
	source, err := path(loc)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(source)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, apperror.New(apperror.VaultNotFound, "")
	case err != nil || !info.Mode().IsRegular() || info.Size() > int64(max):
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	f, err := os.Open(source)
	if err != nil {
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	defer func() { _ = f.Close() }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if err != nil || len(data) > max {
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	return data, nil
}

func (Desktop) SaveBackup(ctx context.Context, folder, name string, data []byte, authorize func() bool) (string, error) {
	dir, err := path(folder)
	if err != nil || !backupName.MatchString(name) || !filepath.IsAbs(dir) {
		return "", apperror.New(apperror.BackupFolderUnsupported, "")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	defer func() { _ = root.Close() }()
	dirFile, err := root.Open(".")
	if err != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	defer func() { _ = dirFile.Close() }()
	tmp := ".sandi-backup-" + randomBackupID() + ".tmp"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	stagedInfo, statErr := f.Stat()
	published := false
	defer func() {
		if !published && statErr == nil {
			if current, err := root.Lstat(tmp); err == nil && os.SameFile(stagedInfo, current) {
				_ = root.Remove(tmp)
			}
		}
	}()
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if statErr != nil || writeErr != nil || syncErr != nil || closeErr != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	target, err := publishBackupCandidates(ctx, name, authorize, func(target string) error {
		return publishBackup(dirFile, tmp, target)
	})
	if err != nil {
		return "", err
	}
	published = true
	if err := syncBackupDirectory(dirFile); err != nil {
		return "", apperror.New(apperror.BackupUnconfirmed, "")
	}
	return FileURI(filepath.Join(dir, target)), nil
}

func publishBackupCandidates(ctx context.Context, name string, authorize func() bool, publish func(string) error) (string, error) {
	for attempt := range backupCandidates {
		if !authorize() || ctx.Err() != nil {
			return "", context.Canceled
		}
		target := backupCandidate(name, attempt)
		switch err := publish(target); {
		case errors.Is(err, fs.ErrExist):
			continue
		case errors.Is(err, errNoExclusiveMove):
			return "", apperror.New(apperror.BackupFolderUnsupported, "")
		case err != nil:
			return "", apperror.New(apperror.BackupUnconfirmed, "")
		}
		return target, nil
	}
	return "", apperror.New(apperror.BackupSaveFailed, "")
}

func (Desktop) ShareBackup(context.Context, string, []byte, func() bool) error {
	return apperror.New(apperror.BackupShareUnavailable, "")
}
