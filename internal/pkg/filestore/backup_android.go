//go:build android

package filestore

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/herryg91/sandi/internal/pkg/androidx"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

const downloadFolder = "Download/Sandi/"

func (Android) ReadBackupSource(ctx context.Context, loc string, max int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if drive, ok := vaultFolder(loc).(driveFolder); ok {
		docs, err := driveReader{drive}.List()
		if err != nil {
			return nil, apperror.New(apperror.VaultUnreadable, "")
		}
		if len(docs) == 0 || docs[0].Name != drive.name {
			return nil, apperror.New(apperror.VaultNotFound, "")
		}
		data, err := drive.Read(docs[0], max)
		if err != nil || len(data) > max {
			return nil, apperror.New(apperror.VaultUnreadable, "")
		}
		return data, nil
	}
	f, err := saf.OpenBackupSource(loc)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, apperror.New(apperror.VaultNotFound, "")
		}
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if err != nil || len(data) > max {
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	return data, nil
}

func (Android) SaveBackup(ctx context.Context, folder, name string, data []byte, authorize func() bool) (string, error) {
	place, ok := saf.Parse(folder)
	if !ok || place.Authority != saf.LocalAuthority || place.Tree != "primary:Download/Sandi" ||
		place.Doc != "" || !backupName.MatchString(name) {
		return "", apperror.New(apperror.BackupFolderUnsupported, "")
	}
	store := pendingDownloadStore{
		create: androidx.CreatePendingDownload,
		open: func(row, mode string) (downloadFile, error) {
			return androidx.OpenContentFile(row, mode)
		},
		remove:  androidx.DeletePendingDownload,
		publish: androidx.PublishPendingDownload,
	}
	actualName, err := savePendingDownload(ctx, store, downloadFolder, name, data, authorize)
	if err != nil {
		return "", err
	}
	place.Doc = "primary:" + downloadFolder + actualName
	return place.String(), nil
}
