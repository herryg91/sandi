package transfer

import (
	"context"
	"errors"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (u *usecase) BeginDownload(ctx context.Context, id vault.EntryID, master []byte) (vault.DownloadRequest, error) {
	defer clear(master)
	return u.vault.BeginDownload(ctx, id, master)
}

func (u *usecase) FinishDownload(ctx context.Context, id uint64, folder vault.Location, name string) (DownloadOutcome, error) {
	if folder == "" || name == "" {
		u.vault.CancelTransfer(id)
		return DownloadStopped, apperror.New(apperror.DownloadTargetInvalid, "")
	}
	err := u.vault.FinishDownload(ctx, id, folder, name)
	switch {
	case err == nil:
		return DownloadCompleted, nil
	case errors.Is(err, context.Canceled):
		return DownloadStopped, nil
	case apperror.Is(err, apperror.DownloadUncertain):
		return DownloadUncertain, nil
	}
	return DownloadStopped, err
}
