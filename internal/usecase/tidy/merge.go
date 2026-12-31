package tidy

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (u *usecase) PlanMerge(ctx context.Context, keep vault.ID, ids []vault.ID) (vault.MergePlan, error) {
	if err := ctx.Err(); err != nil {
		return vault.MergePlan{}, err
	}
	u.vault.Touch()
	return u.vault.PlanMerge(keep, ids)
}

func (u *usecase) MergeItems(ctx context.Context, keep vault.ID, ids []vault.ID) (vault.SaveOutcome, error) {
	return u.vault.MergeItems(ctx, keep, ids)
}
