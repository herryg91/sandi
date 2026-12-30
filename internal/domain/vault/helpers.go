package vault

import (
	"context"
	"strings"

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

// invalidate drops what a change to the vault or the end of the session makes stale; the caller holds v.mu.
func (v *vault) invalidate() {
	v.backup, v.request = nil, nil
	if v.editor != nil {
		v.editor.selection = nil
	}
	if v.download != nil {
		v.download.cancel()
		v.download = nil
	}
}

// save checks req and writes it, or holds it in v.request when the user must decide; the caller holds v.saving
// and v.mu, which is released while the repository works (spec 003 data-model.md "State transitions").
func (v *vault) save(ctx context.Context, req pendingSave, to Location) (SaveOutcome, error) {
	approved := req.ID != 0
	v.revision++
	v.invalidate()
	v.state = StateSaving
	generation := v.closes.Load()
	req.op.Authorize = func() bool { return v.closes.Load() == generation && ctx.Err() == nil }
	out := SaveOutcome{Entry: req.entry}
	v.mu.Unlock()
	var err error
	if !approved {
		req.op.Check, err = v.repo.CheckSave(ctx, req.op.Vault, req.action == saveKeepMine)
	}
	upgrade := err == nil && !approved && req.action != saveCopy && req.op.Check.Target > req.op.Check.Source
	if err == nil && !upgrade {
		switch req.action {
		case saveCopy:
			out.Moved, err = v.repo.SaveCopy(ctx, req.op)
		case saveElsewhere:
			out.Moved, err = to, v.repo.SaveAsCopy(ctx, req.op, to)
		default:
			out.Kept, err = v.repo.Save(ctx, req.op)
		}
	}
	v.mu.Lock()
	if v.closes.Load() != generation {
		// Locked meanwhile: the file holds the old or the new version, and this session is gone.
		return SaveOutcome{}, errLocked
	}
	v.state = req.from
	blocked := apperror.Is(err, apperror.VaultUnsafeStorage) || apperror.Is(err, apperror.VaultUpgradeBackupFailed)
	switch {
	case upgrade, blocked && req.action != saveElsewhere:
		v.requestID++
		req.UpgradeRequest = UpgradeRequest{ID: v.requestID, Reason: ReasonFormat, From: req.op.Check.Source, To: req.op.Check.Target}
		if blocked {
			req.Reason = ReasonStorage
		}
		req.generation, req.revision = generation, v.revision
		v.request = &req
		return SaveOutcome{Upgrade: &req.UpgradeRequest}, nil
	case err == nil:
		v.data = req.op.Vault
		v.pending, v.pendingDesc = Vault{}, ""
		v.retainedEdits = false
		v.state = StateUnlocked
		if req.entry.Kind == KindFile {
			v.editor = nil
		}
		if out.Moved != "" {
			v.loc = out.Moved
		}
		return out, nil
	case apperror.Is(err, apperror.VaultChangedOnDisk):
		v.pending, v.pendingDesc = req.op.Vault, req.desc
		v.state = StateConflict
	case req.action == saveChange && (apperror.Is(err, apperror.VaultSaveFailed) || apperror.Is(err, apperror.VaultNoWritePermission)):
		// The write failed: the change stays in memory until the vault locks (FR-024).
		v.retainedEdits = true
		v.data = req.op.Vault
		if req.entry.Kind == KindFile {
			v.editor = nil
		}
		return SaveOutcome{Entry: req.entry, Retained: true}, err
	}
	// Any other error wrote nothing: the change is dropped, so trying again does not apply it twice.
	return SaveOutcome{}, err
}

// take consumes the waiting request if id, reason and the session still match; the caller holds v.mu.
func (v *vault) take(id uint64, reason UpgradeReason) (pendingSave, error) {
	req := v.request
	if req == nil || req.ID != id || req.Reason != reason || req.generation != v.closes.Load() || req.revision != v.revision {
		return pendingSave{}, context.Canceled
	}
	v.request = nil
	return *req, nil
}

// fill puts the validated input into e, sealing each secret under its own field; the caller holds v.mu.
func (v *vault) fill(e Entry, in EntryInput) (Entry, error) {
	if in.FileDraft != 0 {
		if v.editor == nil || v.editor.draft.ID != in.FileDraft || v.editor.entry != e.ID {
			return Entry{}, apperror.New(apperror.EntryFileUnreadable, "")
		}
		e.FileName, e.File, e.FileSize = v.editor.staged.SealedName, v.editor.staged.SealedFile, v.editor.staged.Size
	}
	e.Title = strings.TrimSpace(in.Title)
	e.URL, e.Username = in.URL, in.Username
	for _, f := range []struct {
		field   SecretField
		plain   []byte
		replace bool
		dst     *Secret
	}{
		{SecretNotes, in.Notes, true, &e.Notes},
		{SecretPassword, in.Password, in.PasswordChanged || e.Password == nil, &e.Password},
		{SecretText, in.Text, len(in.Text) > 0, &e.Text},
	} {
		if !f.replace {
			continue
		}
		s, err := v.repo.Seal(SecretOwner{Entry: e.ID, Field: f.field}, f.plain)
		if err != nil {
			return Entry{}, err
		}
		*f.dst = s
	}
	return e, nil
}
