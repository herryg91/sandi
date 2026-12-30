package transfer

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (u *usecase) BeginUpload(ctx context.Context, editor uint64, entry *vault.EntryID) (vault.UploadRequest, error) {
	if err := ctx.Err(); err != nil {
		return vault.UploadRequest{}, err
	}
	return u.vault.BeginUpload(editor, entry)
}

func (u *usecase) FinishUpload(ctx context.Context, id uint64, source vault.Location) (vault.FileDraft, error) {
	if source == "" {
		u.vault.CancelTransfer(id)
		return vault.FileDraft{}, apperror.New(apperror.EntryFileUnreadable, "")
	}
	return u.vault.FinishUpload(ctx, id, source)
}

func (u *usecase) Cancel(id uint64) { u.vault.CancelTransfer(id) }

func (u *usecase) CloseEditor(editor uint64) { u.vault.CloseEditor(editor) }
