package vault

import (
	"context"
	"crypto/subtle"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/strength"
)

// Create checks data-model.md "Master password" rules, writes an empty vault and leaves it unlocked.
func (v *vault) Create(ctx context.Context, loc Location, master, confirm []byte, acknowledged bool) error {
	v.opening.Lock()
	defer v.opening.Unlock()
	if subtle.ConstantTimeCompare(master, confirm) != 1 {
		return errMismatch
	}
	if r := strength.Estimate(master); r.Level == strength.Weak {
		return apperror.New(apperror.MasterPasswordWeak, "Master password is too weak: "+r.Reason)
	}
	if !acknowledged {
		return errNotAcknowledge
	}
	data := Vault{Settings: DefaultSettings}
	v.mu.Lock()
	if err := ctx.Err(); err != nil {
		v.mu.Unlock()
		return err
	}
	closes := v.closes.Load()
	v.invalidate()
	v.mu.Unlock()
	if err := v.repo.Create(ctx, loc, master, data); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closes.Load() != closes || ctx.Err() != nil {
		// Locked while the key was derived: the file is written, but this session does not count.
		v.repo.Close()
		return errLocked
	}
	v.closes.Add(1)
	v.revision++
	v.invalidate()
	v.closeFileEditor()
	v.retainedEdits = false
	v.loc = loc
	v.data = data
	v.state = StateUnlocked
	v.lastActive = time.Now()
	return nil
}

// Inspect reads the header of loc; an open vault is locked first, and loc becomes the vault to unlock.
func (v *vault) Inspect(ctx context.Context, loc Location) (string, error) {
	// Read before v.mu is taken: a cloud folder can be slow, and the window asks for the state every second.
	name, err := v.repo.Inspect(ctx, loc)
	if err != nil {
		return "", err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err // the user has gone on to something else meanwhile
	}
	// Counted before Close, which waits for a save that is encrypting: that save then stops before it writes.
	v.closes.Add(1)
	v.repo.Close()
	v.invalidate()
	v.closeFileEditor()
	v.retainedEdits = false
	v.data = Vault{}
	v.pending = Vault{}
	v.pendingDesc = ""
	v.loc = loc
	v.state = StateLocked
	return name, nil
}

func (v *vault) Open(ctx context.Context, loc Location, master []byte) error {
	v.opening.Lock()
	defer v.opening.Unlock()
	v.mu.Lock()
	closes := v.closes.Load()
	v.invalidate()
	v.mu.Unlock()
	data, err := v.repo.Open(ctx, loc, master)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closes.Load() != closes {
		// Locked, or another file chosen, while the key was derived: this unlock does not count.
		v.repo.Close()
		return errLocked
	}
	v.closes.Add(1)
	v.revision++
	v.invalidate()
	v.closeFileEditor()
	v.retainedEdits = false
	v.loc = loc
	v.data = data
	v.state = StateUnlocked
	v.lastActive = time.Now()
	return nil
}

func (v *vault) State() State {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.state
}

func (v *vault) Location() Location {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.loc
}

func (v *vault) LastActive() time.Time {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.lastActive
}

func (v *vault) Touch() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lastActive = time.Now()
}

// Lock drops every item and the session; the location stays so the unlock screen can come back (data-model.md).
func (v *vault) Lock() {
	// Counted before anything is waited for: a save that is still encrypting then stops before it writes.
	v.closes.Add(1)
	v.mu.Lock()
	defer v.mu.Unlock()
	v.repo.Close()
	v.invalidate()
	v.closeFileEditor()
	v.retainedEdits = false
	v.data = Vault{}
	v.pending = Vault{}
	v.pendingDesc = ""
	if v.loc == "" {
		v.state = StateNoVault
		return
	}
	v.state = StateLocked
}
