package backup

import (
	"context"
	"errors"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

type backupVault struct {
	vault.IVault
	req       vault.BackupRequest
	share     bool
	next      uint64
	finishErr error
	finishes  int
}

func (v *backupVault) BeginBackup(ctx context.Context, draft, share bool) (vault.BackupRequest, error) {
	if err := ctx.Err(); err != nil {
		return vault.BackupRequest{}, err
	}
	if draft {
		return vault.BackupRequest{}, apperror.New(apperror.BackupUnsaved, "")
	}
	if v.req.ID != 0 {
		return vault.BackupRequest{}, context.Canceled
	}
	v.share = share
	v.next++
	v.req = vault.BackupRequest{ID: v.next, Name: "Sandi-2026-12-19-1504.sandi"}
	return v.req, nil
}

func (v *backupVault) FinishBackup(_ context.Context, id uint64, folder vault.Location) (vault.Location, error) {
	if v.req.ID != id || id == 0 || v.share != (folder == "") {
		return "", context.Canceled
	}
	v.req = vault.BackupRequest{}
	v.finishes++
	if v.finishErr != nil {
		return "", v.finishErr
	}
	if v.share {
		return "", nil
	}
	return folder + "/saved.sandi", nil
}

func (v *backupVault) CancelBackup(id uint64) {
	if v.req.ID == id {
		v.req = vault.BackupRequest{}
	}
}

func TestBackupUsecase(t *testing.T) {
	ctx := context.Background()
	v := &backupVault{}
	actions := New(v)
	req, err := actions.BeginLocal(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	actions.Cancel(req.ID)
	newer, err := actions.BeginLocal(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.SaveLocal(ctx, req.ID, "folder"); !errors.Is(err, context.Canceled) {
		t.Fatalf("stale confirmation: %v", err)
	}
	actions.Cancel(req.ID)
	req = newer
	result, err := actions.SaveLocal(ctx, req.ID, "folder")
	if err != nil || result != "folder/saved.sandi" {
		t.Fatalf("local save: %q %v", result, err)
	}
	if err := actions.Share(ctx, false); err != nil || !v.share {
		t.Fatalf("share: %v", err)
	}
}

func TestBackupUsecasePreservesPendingSelection(t *testing.T) {
	ctx := context.Background()
	v := &backupVault{}
	actions := New(v)
	if _, err := actions.BeginLocal(ctx, true); !apperror.Is(err, apperror.BackupUnsaved) {
		t.Fatalf("draft saved: %v", err)
	}
	if err := actions.Share(ctx, true); !apperror.Is(err, apperror.BackupUnsaved) {
		t.Fatalf("draft shared: %v", err)
	}
	req, err := actions.BeginLocal(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.BeginLocal(ctx, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("repeat request %v", err)
	}
	if err := actions.Share(ctx, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("wrong route %v", err)
	}
	if v.req != req || v.finishes != 0 {
		t.Fatal("begin did not preserve the pending picker")
	}
	if _, err := actions.SaveLocal(ctx, req.ID, ""); !apperror.Is(err, apperror.BackupFolderUnsupported) {
		t.Fatalf("picker error %v", err)
	}
	if v.req.ID != 0 || v.finishes != 0 {
		t.Fatal("picker failure reached a terminal store action")
	}
}

func TestBackupUsecaseAdapterFailures(t *testing.T) {
	codes := []apperror.Code{apperror.VaultLocked, apperror.BackupUnsaved, apperror.BackupConflict,
		apperror.BackupSourceChanged, apperror.VaultNotFound, apperror.VaultUnreadable, apperror.VaultFolderNotLocal,
		apperror.BackupFolderUnsupported, apperror.BackupSaveFailed, apperror.BackupUnconfirmed, apperror.BackupShareUnavailable}
	for _, code := range codes {
		t.Run(string(code), func(t *testing.T) {
			ctx := context.Background()
			v := &backupVault{finishErr: apperror.New(code, "")}
			actions := New(v)
			req, err := actions.BeginLocal(ctx, false)
			if err != nil {
				t.Fatal(err)
			}
			if path, err := actions.SaveLocal(ctx, req.ID, "folder"); path != "" || !apperror.Is(err, code) {
				t.Fatalf("local failure %q: %v", path, err)
			}
			if err := actions.Share(ctx, false); !apperror.Is(err, code) {
				t.Fatalf("share failure: %v", err)
			}
			if v.req.ID != 0 || v.finishes != 2 {
				t.Fatal("terminal failure left a pending request")
			}
		})
	}
}
