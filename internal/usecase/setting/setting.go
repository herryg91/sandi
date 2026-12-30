package setting

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (u *usecase) Settings(_ context.Context) (vault.Settings, error) {
	u.vault.Touch()
	return u.vault.Settings()
}

func (u *usecase) UpdateSettings(ctx context.Context, s vault.Settings) (vault.SaveOutcome, error) {
	return u.vault.UpdateSettings(ctx, s)
}
