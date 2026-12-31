package vault

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (v *vault) BeginUpload(editor, slot uint64, saved *ID) (UploadRequest, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return UploadRequest{}, err
	}
	if editor != 0 && (v.editor == nil || v.editor.id != editor) || editor == 0 && slot != 0 {
		return UploadRequest{}, context.Canceled
	}
	if slot == 0 {
		var id ID
		if saved == nil {
			var err error
			id, err = v.repo.NewID()
			if err != nil {
				return UploadRequest{}, err
			}
		} else {
			i, j, err := v.findCredential(*saved)
			if err != nil {
				return UploadRequest{}, err
			}
			if v.data.Items[i].Credentials[j].Kind != KindFile {
				return UploadRequest{}, apperror.New(apperror.ItemKindInvalid, "")
			}
			id = *saved
		}
		if editor == 0 {
			v.closeFileEditor()
			v.transferID++
			v.editor = &fileEditor{id: v.transferID, generation: v.closes.Load(), slots: make(map[uint64]*fileSlot)}
		}
		if len(v.editor.slots) == MaxCredentials {
			return UploadRequest{}, apperror.New(apperror.ItemCredentialsFull, "")
		}
		v.transferID++
		slot = v.transferID
		v.editor.slots[slot] = &fileSlot{credential: id}
	}
	s := v.editor.slots[slot]
	if s == nil {
		return UploadRequest{}, context.Canceled
	}
	s.clearSelection()
	v.transferID++
	v.lastActive = time.Now()
	s.selection = &pendingUpload{id: v.transferID, revision: v.revision, cancel: func() {}}
	return UploadRequest{ID: v.transferID, Editor: v.editor.id, Slot: slot}, nil
}

func (v *vault) FinishUpload(ctx context.Context, id uint64, source Location) (FileDraft, error) {
	v.mu.Lock()
	ed := v.editor
	var slot *fileSlot
	var slotID uint64
	if ed != nil {
		for key, candidate := range ed.slots {
			if candidate.selection != nil && candidate.selection.id == id {
				slot, slotID = candidate, key
				break
			}
		}
	}
	if slot == nil || slot.selection.consumed || slot.selection.revision != v.revision ||
		ed.generation != v.closes.Load() || v.state != StateUnlocked {
		v.mu.Unlock()
		return FileDraft{}, context.Canceled
	}
	sel := slot.selection
	readCtx, cancel := context.WithCancel(ctx)
	sel.consumed, sel.cancel = true, cancel
	v.mu.Unlock()
	staged, err := v.repo.StageFile(readCtx, slot.credential, source)
	v.mu.Lock()
	defer v.mu.Unlock()
	defer cancel()
	if v.editor != ed || ed.slots[slotID] != slot || slot.selection != sel ||
		ed.generation != v.closes.Load() || readCtx.Err() != nil {
		return FileDraft{}, context.Canceled
	}
	slot.clearSelection()
	if err != nil {
		return FileDraft{}, err
	}
	v.transferID++
	v.lastActive = time.Now()
	slot.draft, slot.staged = FileDraft{ID: v.transferID, Name: staged.Name, Size: staged.Size}, staged
	return slot.draft, nil
}

func (v *vault) CloseSlot(editor, slot uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.editor != nil && v.editor.id == editor {
		if s := v.editor.slots[slot]; s != nil {
			s.clearSelection()
			delete(v.editor.slots, slot)
		}
	}
}

func (v *vault) CloseEditor(editor uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.editor != nil && v.editor.id == editor {
		v.closeFileEditor()
	}
}
