package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (u *usecase) DecideUpgrade(ctx context.Context, id uint64, approve bool) (vault.SaveOutcome, error) {
	out, err := u.vault.DecideUpgrade(ctx, id, approve)
	if err != nil || out.Moved == "" {
		return out, err
	}
	return out, u.pref.SetLastVault(string(out.Moved))
}

func (u *usecase) SaveAsCopy(ctx context.Context, id uint64, to vault.Location) (vault.SaveOutcome, error) {
	out, err := u.vault.SaveAsCopy(ctx, id, to)
	if err != nil || out.Moved == "" {
		return out, err
	}
	return out, u.pref.SetLastVault(string(out.Moved))
}
