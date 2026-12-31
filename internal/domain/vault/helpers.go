package vault

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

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

// find returns the index of item id; the caller holds v.mu.
func (v *vault) find(id ID) (int, error) {
	for i, item := range v.data.Items {
		if item.ID == id {
			return i, nil
		}
	}
	return -1, errItemNotFound
}

// findCredential returns the indices of the item and its credential id; the caller holds v.mu.
func (v *vault) findCredential(id ID) (item, credential int, err error) {
	for i, item := range v.data.Items {
		for j, c := range item.Credentials {
			if c.ID == id {
				return i, j, nil
			}
		}
	}
	return -1, -1, apperror.New(apperror.CredentialNotFound, "")
}

// invalidate drops what a change to the vault or the end of the session makes stale; the caller holds v.mu.
func (v *vault) invalidate() {
	v.backup, v.request = nil, nil
	if v.editor != nil {
		for _, slot := range v.editor.slots {
			if slot.selection != nil {
				slot.selection.cancel()
				slot.selection = nil
			}
		}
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
	out := SaveOutcome{Item: req.item, Credential: req.credential, Folder: req.folder}
	v.mu.Unlock()
	var err error
	op := req.op
	var removed []RemovedURL
	op.Vault, removed = req.op.Vault.CleanURLs()
	if !approved {
		req.op.Check, err = v.repo.CheckSave(ctx, op.Vault, req.action == saveKeepMine)
	}
	op.Check = req.op.Check
	from := op.Check.Session
	keep := req.action != saveCopy && req.action != saveElsewhere && !op.Check.Missing && op.Check.Source < op.Check.Target
	if keep && op.Check.Source < from {
		from = op.Check.Source
	}
	if approved {
		from = req.From
	}
	older := from > 0 && from < op.Check.Target
	if !older {
		op.Vault = req.op.Vault
		removed = nil
	}
	upgrade := err == nil && !approved && older
	if err == nil && !upgrade {
		switch req.action {
		case saveCopy:
			out.Moved, err = v.repo.SaveCopy(ctx, op)
		case saveElsewhere:
			out.Moved, err = to, v.repo.SaveAsCopy(ctx, op, to)
		default:
			out.Kept, err = v.repo.Save(ctx, op)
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
		req.UpgradeRequest = UpgradeRequest{
			ID: v.requestID, Reason: ReasonFormat, From: from, To: op.Check.Target,
			KeepsCopy: keep && !blocked, RemovedURLs: removed,
		}
		if blocked {
			req.Reason = ReasonStorage
		}
		req.generation, req.revision = generation, v.revision
		v.request = &req
		return SaveOutcome{Upgrade: &req.UpgradeRequest}, nil
	case err == nil:
		v.data = op.Vault
		if older && out.Item.Title != "" {
			for _, item := range op.Vault.Items {
				if item.ID == out.Item.ID {
					out.Item.URL = item.URL
					break
				}
			}
		}
		v.pending, v.pendingDesc = Vault{}, ""
		v.retainedEdits = false
		v.state = StateUnlocked
		if req.consumesFiles {
			v.editor = nil // invalidate has stopped its reads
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
		if req.consumesFiles {
			v.editor = nil // invalidate has stopped its reads
		}
		return SaveOutcome{Item: req.item, Credential: req.credential, Folder: req.folder, Retained: true}, err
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

// fillCredential validates in and seals it for c, which is new without an ID; a saved one keeps the secrets
// that in leaves empty. The caller holds v.mu.
func (v *vault) fillCredential(c Credential, in CredentialInput) (Credential, error) {
	if err := in.validate(); err != nil {
		return Credential{}, err
	}
	saved := c.ID != ID{}
	switch {
	case in.Kind != c.Kind:
		return Credential{}, apperror.New(apperror.ItemKindInvalid, "")
	case !saved && (c.Kind == KindText && len(in.Text) == 0 || c.Kind == KindFile && in.FileDraft == 0):
		return Credential{}, apperror.New(apperror.ItemSecretRequired, "")
	}
	var err error
	if in.FileDraft != 0 {
		var chosen *fileSlot
		if v.editor != nil {
			for _, slot := range v.editor.slots {
				if slot.draft.ID == in.FileDraft {
					chosen = slot
				}
			}
		}
		if chosen == nil || saved && chosen.credential != c.ID {
			return Credential{}, apperror.New(apperror.ItemFileUnreadable, "")
		}
		c.ID = chosen.credential
		c.FileName, c.File, c.FileSize = chosen.staged.SealedName, chosen.staged.SealedFile, chosen.staged.Size
	} else if !saved {
		if c.ID, err = v.repo.NewID(); err != nil {
			return Credential{}, err
		}
	}
	c.Name = strings.TrimSpace(in.Name)
	if c.Name == DefaultCredentialName(c.Kind) {
		c.Name = ""
	}
	c.Username = in.Username
	if in.PasswordChanged || len(in.Password) > 0 {
		c.Password, err = v.repo.Seal(SecretOwner{ID: c.ID, Field: SecretPassword}, in.Password)
		if err != nil {
			return Credential{}, err
		}
	}
	if len(in.Text) > 0 {
		c.Text, err = v.repo.Seal(SecretOwner{ID: c.ID, Field: SecretText}, in.Text)
		if err != nil {
			return Credential{}, err
		}
		c.Short = ShortText(in.Text)
	}
	return c, nil
}

// chooseFolder returns the folder of choice, which it adds to next when it is a new one; the caller holds v.mu.
func (v *vault) chooseFolder(next *Vault, choice FolderChoice) (ID, error) {
	if choice.Name == "" {
		known := func(f Folder) bool { return f.ID == choice.ID }
		if choice.ID != (ID{}) && !slices.ContainsFunc(next.Folders, known) {
			return ID{}, apperror.New(apperror.FolderNotFound, "")
		}
		return choice.ID, nil
	}
	used := make([]string, 0, len(next.Folders))
	for _, f := range next.Folders {
		used = append(used, f.Name)
	}
	name, err := NormalizeFolderName(choice.Name, used)
	if err != nil {
		return ID{}, err
	}
	if len(next.Folders) >= MaxFolders {
		return ID{}, apperror.New(apperror.FolderLimit, "")
	}
	id, err := v.repo.NewID()
	if err != nil {
		return ID{}, err
	}
	next.Folders = append(slices.Clone(next.Folders), Folder{ID: id, Name: name})
	return id, nil
}

// planMerge works out the plan, the merged item without its notes, and the items in merge order; the caller holds v.mu.
func (v *vault) planMerge(keep ID, ids []ID) (MergePlan, Item, []Item, error) {
	selected := make(map[ID]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	if !selected[keep] || len(selected) < 2 || len(selected) != len(ids) {
		return MergePlan{}, Item{}, nil, apperror.New(apperror.MergeSelectionInvalid, "")
	}
	var kept Item
	others := make([]Item, 0, len(ids)-1)
	for _, item := range v.data.Items {
		if item.ID == keep {
			kept = item
		} else if selected[item.ID] {
			others = append(others, item)
		}
	}
	if len(others)+1 != len(ids) || kept.Title == "" {
		return MergePlan{}, Item{}, nil, errItemNotFound
	}
	slices.SortStableFunc(others, func(a, b Item) int {
		return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	inOrder := append([]Item{kept}, others...)
	plan := MergePlan{Keep: kept.ID, Title: kept.Title, Folder: kept.Folder}
	merged := kept
	merged.Credentials = nil
	seenURLs := map[string]bool{}
	noteCount := 0
	for _, item := range inOrder {
		if len(item.Notes) != 0 {
			noteCount++
		}
		url, err := NormalizeURL(item.URL, true)
		switch {
		case err != nil:
			plan.MovedURLs = append(plan.MovedURLs, item.URL)
		case url == "" || seenURLs[url]:
		case plan.URL == "":
			plan.URL = url
		default:
			plan.MovedURLs = append(plan.MovedURLs, url)
		}
		seenURLs[url] = true
		if len(merged.Credentials)+len(item.Credentials) > MaxCredentials {
			return MergePlan{}, Item{}, nil, apperror.New(apperror.ItemCredentialsFull, "")
		}
		for _, c := range item.Credentials {
			if item.ID != keep && len(item.Credentials) == 1 && c.Name == "" {
				c.Name = item.Title
			}
			merged.Credentials = append(merged.Credentials, c)
			plan.Credentials = append(plan.Credentials, c.Summary())
		}
	}
	merged.URL = plan.URL
	plan.JoinNotes = noteCount > 1 || noteCount > 0 && len(plan.MovedURLs) > 0
	return plan, merged, inOrder, nil
}

// later is the time of a change, never before the item was made even if the clock was set back.
func later(now, created time.Time) time.Time {
	if now.Before(created) {
		return created
	}
	return now
}

// countItems names a number of items for the description of a change.
func countItems(n int) string {
	if n == 1 {
		return "1 item"
	}
	return strconv.Itoa(n) + " items"
}

// clearSelection stops the picker or the read of a slot; its accepted file stays. The caller holds v.mu.
func (s *fileSlot) clearSelection() {
	if s.selection != nil {
		s.selection.cancel()
		s.selection = nil
	}
}

// closeFileEditor drops everything a form has chosen; the caller holds v.mu.
func (v *vault) closeFileEditor() {
	if v.editor != nil {
		for _, slot := range v.editor.slots {
			if slot.selection != nil {
				slot.selection.cancel()
				slot.selection = nil
			}
		}
		v.editor = nil
	}
}
