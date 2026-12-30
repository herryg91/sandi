package vault

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

type BackupRequest struct {
	ID   uint64
	Name string
}

type BackupOperation struct {
	Source    Location
	Folder    Location
	Name      string
	Share     bool
	Authorize func() bool
}

type pendingBackup struct {
	BackupRequest
	generation uint64
	revision   uint64
	share      bool
	consumed   bool
	ctx        context.Context
}

func (v *vault) BeginBackup(ctx context.Context, draftChanged, share bool) (BackupRequest, error) {
	if !v.opening.TryLock() {
		return BackupRequest{}, errLocked
	}
	defer v.opening.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	switch {
	case ctx.Err() != nil:
		return BackupRequest{}, ctx.Err()
	case v.state == StateConflict:
		return BackupRequest{}, apperror.New(apperror.BackupConflict, "")
	case v.state != StateUnlocked:
		return BackupRequest{}, errLocked
	case draftChanged || v.retainedEdits:
		return BackupRequest{}, apperror.New(apperror.BackupUnsaved, "")
	case v.backup != nil && v.backup.ctx.Err() == nil:
		return BackupRequest{}, context.Canceled
	}
	v.backupID++
	now := time.Now()
	v.lastActive = now
	req := BackupRequest{ID: v.backupID, Name: "Sandi-" + now.Format("2006-01-02-1504") + ".sandi"}
	v.backup = &pendingBackup{BackupRequest: req, generation: v.closes.Load(), revision: v.revision, share: share, ctx: ctx}
	return req, nil
}

func (v *vault) CancelBackup(id uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.backup != nil && v.backup.ID == id {
		v.backup = nil
	}
}

func (v *vault) FinishBackup(ctx context.Context, id uint64, folder Location) (Location, error) {
	v.mu.Lock()
	req := v.backup
	if req == nil || req.ID != id || req.consumed || req.share != (folder == "") || v.state != StateUnlocked {
		v.mu.Unlock()
		return "", context.Canceled
	}
	req.consumed = true
	loc := v.loc
	v.mu.Unlock()
	defer v.CancelBackup(id)
	return v.repo.Backup(ctx, BackupOperation{
		Source: loc, Folder: folder, Name: req.Name, Share: req.share,
		Authorize: func() bool {
			v.mu.Lock()
			defer v.mu.Unlock()
			return v.backup == req && v.closes.Load() == req.generation && v.revision == req.revision &&
				v.state == StateUnlocked && req.ctx.Err() == nil && ctx.Err() == nil
		},
	})
}
