package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (u *usecase) ListItems(_ context.Context, query string, folder *vault.ID) (vault.Listing, error) {
	u.vault.Touch()
	return u.vault.ListItems(query, folder)
}

func (u *usecase) Item(_ context.Context, id vault.ID) (vault.ItemView, error) {
	u.vault.Touch()
	item, err := u.vault.Item(id)
	if err != nil {
		return vault.ItemView{}, err
	}
	return u.itemView(item)
}

func (u *usecase) AddItem(ctx context.Context, in vault.ItemInput) (vault.SaveOutcome, error) {
	return u.vault.AddItem(ctx, in)
}

func (u *usecase) UpdateItem(ctx context.Context, id vault.ID, in vault.ItemEdit) (vault.SaveOutcome, error) {
	return u.vault.UpdateItem(ctx, id, in)
}

func (u *usecase) DeleteItem(ctx context.Context, id vault.ID) (vault.SaveOutcome, error) {
	return u.vault.DeleteItem(ctx, id)
}
