package vault

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (v *vault) BeginUpload(editor uint64, entry *EntryID) (UploadRequest, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return UploadRequest{}, err
	}
	switch {
	case editor == 0:
		id, err := v.repo.NewEntryID()
		if err != nil {
			return UploadRequest{}, err
		}
		if entry != nil {
			i, err := v.find(*entry)
			if err != nil {
				return UploadRequest{}, err
			}
			if v.data.Entries[i].Kind != KindFile {
				return UploadRequest{}, apperror.New(apperror.EntryKindInvalid, "")
			}
			id = *entry
		}
		v.transferID++
		v.editor = &fileEditor{id: v.transferID, entry: id, generation: v.closes.Load()}
	case v.editor == nil || v.editor.id != editor:
		return UploadRequest{}, context.Canceled
	}
	v.transferID++
	v.lastActive = time.Now()
	v.editor.selection = &pendingUpload{id: v.transferID, revision: v.revision}
	return UploadRequest{ID: v.transferID, Editor: v.editor.id}, nil
}

func (v *vault) FinishUpload(ctx context.Context, id uint64, source Location) (FileDraft, error) {
	v.mu.Lock()
	ed := v.editor
	if ed == nil || ed.selection == nil || ed.selection.id != id || ed.selection.consumed ||
		ed.selection.revision != v.revision || ed.generation != v.closes.Load() || v.state != StateUnlocked {
		v.mu.Unlock()
		return FileDraft{}, context.Canceled
	}
	sel := ed.selection
	sel.consumed = true
	v.mu.Unlock()
	staged, err := v.repo.StageFile(ctx, ed.entry, source)
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.editor != ed || ed.selection != sel || ed.generation != v.closes.Load() || ctx.Err() != nil {
		return FileDraft{}, context.Canceled
	}
	ed.selection = nil
	if err != nil {
		return FileDraft{}, err
	}
	v.transferID++
	v.lastActive = time.Now()
	ed.draft, ed.staged = FileDraft{ID: v.transferID, Name: staged.Name, Size: staged.Size}, staged
	return ed.draft, nil
}

func (v *vault) CloseEditor(editor uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.editor != nil && v.editor.id == editor {
		v.editor = nil
	}
}
