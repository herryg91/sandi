package safekeeping

import (
	"context"

	"github.com/herryg91/onepass/internal/pkg/apperror"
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
		return ConflictResult{}, u.vault.KeepMine(ctx)
	case ConflictSaveCopy:
		loc, err := u.vault.SaveCopy(ctx)
		if err != nil {
			return ConflictResult{}, err
		}
		if err := u.pref.SetLastVault(string(loc)); err != nil {
			return ConflictResult{}, err
		}
		return ConflictResult{Copy: &loc}, nil
	}
	return ConflictResult{}, apperror.New(apperror.VaultChangedOnDisk, "")
}
