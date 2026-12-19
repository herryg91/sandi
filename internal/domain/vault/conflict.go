package vault

import (
	"context"
	"time"
)

func (v *vault) PendingChange() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.pendingDesc
}

// ReloadTheirs drops the pending change and takes the file on disk; it returns what was dropped (research R10).
func (v *vault) ReloadTheirs(ctx context.Context) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateConflict {
		return "", errLocked
	}
	data, err := v.repo.Reload(ctx)
	if err != nil {
		return "", err
	}
	dropped := v.pendingDesc
	v.data = data
	v.pending = Vault{}
	v.pendingDesc = ""
	v.retainedEdits = false
	v.state = StateUnlocked
	v.lastActive = time.Now()
	return dropped, nil
}

// KeepMine writes the pending change over their file, which becomes the .bak.
func (v *vault) KeepMine(ctx context.Context) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateConflict {
		return errLocked
	}
	if err := v.repo.SaveOver(ctx, v.pending); err != nil {
		return err
	}
	v.data = v.pending
	v.pending = Vault{}
	v.pendingDesc = ""
	v.retainedEdits = false
	v.state = StateUnlocked
	v.lastActive = time.Now()
	return nil
}

// SaveCopy writes the pending change as a new file next to the original, which is left untouched; the copy is now open.
func (v *vault) SaveCopy(ctx context.Context) (Location, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateConflict {
		return "", errLocked
	}
	loc, err := v.repo.SaveCopy(ctx, v.pending)
	if err != nil {
		return "", err
	}
	v.loc = loc
	v.data = v.pending
	v.pending = Vault{}
	v.pendingDesc = ""
	v.retainedEdits = false
	v.state = StateUnlocked
	v.lastActive = time.Now()
	return loc, nil
}
