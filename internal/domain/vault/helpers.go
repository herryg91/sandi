package vault

import (
	"context"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// ready reports whether the vault can take a change; the caller holds v.mu.
func (v *vault) ready() error {
	switch v.state {
	case StateUnlocked:
		return nil
	case StateConflict:
		return apperror.New(apperror.VaultChangedOnDisk, "")
	}
	return errLocked
}

// find returns the index of entry id; the caller holds v.mu.
func (v *vault) find(id EntryID) (int, error) {
	for i, e := range v.data.Entries {
		if e.ID == id {
			return i, nil
		}
	}
	return -1, errEntryNotFound
}

// save writes next through the repository and moves the state on; the caller holds v.mu (data-model.md "Session states").
func (v *vault) save(ctx context.Context, next Vault, desc string) error {
	v.revision++
	v.backup = nil
	v.state = StateSaving
	err := v.repo.Save(ctx, next)
	switch {
	case err == nil:
		v.retainedEdits = false
		v.data = next
		v.state = StateUnlocked
	case apperror.Is(err, apperror.VaultChangedOnDisk):
		v.pending = next
		v.pendingDesc = desc
		v.state = StateConflict
	case apperror.Is(err, apperror.VaultSaveFailed), apperror.Is(err, apperror.VaultNoWritePermission):
		v.retainedEdits = true
		// The write failed: the change stays in memory until the vault locks (FR-024).
		v.data = next
		v.state = StateUnlocked
	default:
		// Nothing was written, such as a file that could not be read first: the change is dropped,
		// so trying again does not apply it twice.
		v.state = StateUnlocked
	}
	return err
}
