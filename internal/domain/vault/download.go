package vault

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (v *vault) BeginDownload(ctx context.Context, id ID, master []byte) (DownloadRequest, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	switch {
	case ctx.Err() != nil:
		return DownloadRequest{}, ctx.Err()
	case v.state == StateConflict:
		return DownloadRequest{}, apperror.New(apperror.VaultChangedOnDisk, "")
	case v.state != StateUnlocked:
		return DownloadRequest{}, errLocked
	case v.request != nil || v.retainedEdits:
		// Only what is in the vault file can be downloaded.
		return DownloadRequest{}, apperror.New(apperror.BackupUnsaved, "")
	case v.download != nil && v.download.consumed:
		return DownloadRequest{}, context.Canceled
	}
	i, j, err := v.findCredential(id)
	if err != nil {
		return DownloadRequest{}, err
	}
	c := v.data.Items[i].Credentials[j]
	if c.Kind != KindFile {
		return DownloadRequest{}, apperror.New(apperror.ItemKindInvalid, "")
	}
	if err := v.repo.VerifyMaster(master); err != nil {
		return DownloadRequest{}, err
	}
	name, err := v.repo.SuggestName(c)
	if err != nil {
		return DownloadRequest{}, err
	}
	if v.download != nil {
		v.download.cancel()
	}
	v.transferID++
	v.lastActive = time.Now()
	v.download = &pendingDownload{id: v.transferID, credential: c.ID, generation: v.closes.Load(), revision: v.revision}
	v.download.ctx, v.download.cancel = context.WithCancel(ctx)
	return DownloadRequest{ID: v.transferID, Name: name}, nil
}

func (v *vault) FinishDownload(ctx context.Context, id uint64, folder Location, name string) error {
	v.mu.Lock()
	req := v.download
	if req == nil || req.id != id || req.consumed || req.revision != v.revision || v.state != StateUnlocked {
		v.mu.Unlock()
		return context.Canceled
	}
	req.consumed = true
	i, j, err := v.findCredential(req.credential)
	if err != nil {
		req.cancel()
		v.download = nil
		v.mu.Unlock()
		return err
	}
	credential := v.data.Items[i].Credentials[j]
	v.lastActive = time.Now()
	v.mu.Unlock()
	defer v.CancelTransfer(id)
	return v.repo.Download(req.ctx, DownloadOperation{
		Credential: credential, Folder: folder, Name: name,
		// Lock counts closes before it waits for v.mu, so it stops the next part without waiting for this one.
		Authorize: func() bool {
			return v.closes.Load() == req.generation && req.ctx.Err() == nil && ctx.Err() == nil
		},
	})
}

func (v *vault) CancelTransfer(id uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.editor != nil {
		for _, slot := range v.editor.slots {
			if slot.selection != nil && slot.selection.id == id {
				slot.clearSelection()
				break
			}
		}
	}
	if v.download != nil && v.download.id == id {
		v.download.cancel()
		v.download = nil
	}
}
