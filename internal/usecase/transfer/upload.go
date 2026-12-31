package transfer

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (u *usecase) FinishUpload(ctx context.Context, id uint64, source vault.Location) (vault.FileDraft, error) {
	if source == "" {
		u.vault.CancelTransfer(id)
		return vault.FileDraft{}, apperror.New(apperror.ItemFileUnreadable, "")
	}
	return u.vault.FinishUpload(ctx, id, source)
}

func (u *usecase) Cancel(id uint64) { u.vault.CancelTransfer(id) }

func (u *usecase) CloseEditor(editor uint64) { u.vault.CloseEditor(editor) }

func (u *usecase) BeginUpload(ctx context.Context, editor, slot uint64, credential *vault.ID) (vault.UploadRequest, error) {
	if err := ctx.Err(); err != nil {
		return vault.UploadRequest{}, err
	}
	return u.vault.BeginUpload(editor, slot, credential)
}

func (u *usecase) CloseSlot(editor, slot uint64) { u.vault.CloseSlot(editor, slot) }
