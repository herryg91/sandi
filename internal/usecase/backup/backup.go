package backup

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (u *usecase) BeginLocal(ctx context.Context, draftChanged bool) (vault.BackupRequest, error) {
	return u.vault.BeginBackup(ctx, draftChanged, false)
}

func (u *usecase) SaveLocal(ctx context.Context, id uint64, folder vault.Location) (vault.Location, error) {
	if folder == "" {
		u.vault.CancelBackup(id)
		return "", apperror.New(apperror.BackupFolderUnsupported, "")
	}
	return u.vault.FinishBackup(ctx, id, folder)
}

func (u *usecase) Cancel(id uint64) { u.vault.CancelBackup(id) }

func (u *usecase) Share(ctx context.Context, draftChanged bool) error {
	req, err := u.vault.BeginBackup(ctx, draftChanged, true)
	if err != nil {
		return err
	}
	_, err = u.vault.FinishBackup(ctx, req.ID, "")
	return err
}
