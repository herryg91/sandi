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
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateConflict {
		return "", errLocked
	}
	// As in save, v.mu is free while the repository reads, so a lock does not wait for a slow folder.
	generation := v.closes.Load()
	v.state = StateSaving
	v.mu.Unlock()
	data, err := v.repo.Reload(ctx)
	v.mu.Lock()
	if v.closes.Load() != generation {
		return "", errLocked
	}
	v.state = StateConflict
	if err != nil {
		return "", err
	}
	dropped := v.pendingDesc
	v.revision++
	v.request = nil
	v.data = data
	v.pending = Vault{}
	v.pendingDesc = ""
	v.retainedEdits = false
	v.state = StateUnlocked
	v.lastActive = time.Now()
	return dropped, nil
}

// KeepMine writes the pending change over their file, which becomes the .bak.
func (v *vault) KeepMine(ctx context.Context) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateConflict {
		return SaveOutcome{}, errLocked
	}
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{action: saveKeepMine, op: SaveOperation{Vault: v.pending}, desc: v.pendingDesc, from: v.state}, "")
}

// SaveCopy writes the pending change as a new file next to the original, which is left untouched; the copy is now open.
func (v *vault) SaveCopy(ctx context.Context) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateConflict {
		return SaveOutcome{}, errLocked
	}
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{action: saveCopy, op: SaveOperation{Vault: v.pending}, desc: v.pendingDesc, from: v.state}, "")
}
