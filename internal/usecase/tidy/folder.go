package tidy

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (u *usecase) AddFolder(ctx context.Context, name string) (vault.SaveOutcome, error) {
	return u.vault.AddFolder(ctx, name)
}

func (u *usecase) RenameFolder(ctx context.Context, id vault.ID, name string) (vault.SaveOutcome, error) {
	return u.vault.RenameFolder(ctx, id, name)
}

func (u *usecase) DeleteFolder(ctx context.Context, id vault.ID, withItems bool) (vault.SaveOutcome, error) {
	return u.vault.DeleteFolder(ctx, id, withItems)
}

func (u *usecase) MoveItems(ctx context.Context, ids []vault.ID, folder vault.FolderChoice) (vault.SaveOutcome, error) {
	return u.vault.MoveItems(ctx, ids, folder)
}
