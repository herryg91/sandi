package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (u *usecase) PendingChange() string {
	return u.vault.PendingChange()
}

// ResolveConflict applies the user's choice after VAULT_CHANGED_ON_DISK (Story 6, research R10).
func (u *usecase) ResolveConflict(ctx context.Context, choice ConflictChoice) (ConflictResult, error) {
	switch choice {
	case ConflictReloadTheirs:
		dropped, err := u.vault.ReloadTheirs(ctx)
		if err != nil {
			return ConflictResult{}, err
		}
		return ConflictResult{Dropped: dropped}, nil
	case ConflictKeepMine:
		out, err := u.vault.KeepMine(ctx)
		return ConflictResult{SaveOutcome: out}, err
	case ConflictSaveCopy:
		out, err := u.vault.SaveCopy(ctx)
		if err != nil || out.Upgrade != nil {
			return ConflictResult{SaveOutcome: out}, err
		}
		if err := u.pref.SetLastVault(string(out.Moved)); err != nil {
			return ConflictResult{}, err
		}
		return ConflictResult{SaveOutcome: out}, nil
	}
	return ConflictResult{}, apperror.New(apperror.VaultChangedOnDisk, "")
}
