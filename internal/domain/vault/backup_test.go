package vault_test

import (
	"context"
	"errors"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestBackupRequest(t *testing.T) {
	ctx := context.Background()
	v, repo := unlocked(t)
	first, err := v.BeginBackup(ctx, false, false)
	if err != nil || first.Name == "" {
		t.Fatalf("begin: %v %v", first, err)
	}
	v.CancelBackup(first.ID)
	second, err := v.BeginBackup(ctx, false, false)
	if err != nil || second.ID == first.ID {
		t.Fatalf("new request: %v %v", second, err)
	}
	if _, err := v.FinishBackup(ctx, first.ID, "picked"); !errors.Is(err, context.Canceled) {
		t.Fatalf("stale request: %v", err)
	}
	v.CancelBackup(first.ID)
	repo.backup = func(req vault.BackupOperation) (vault.Location, error) {
		if req.Folder != "picked" || req.Name != second.Name || !req.Authorize() {
			t.Fatalf("operation: %+v", req)
		}
		v.Lock()
		if req.Authorize() {
			t.Fatal("retry authorized after lock")
		}
		return "", context.Canceled
	}
	_, err = v.FinishBackup(ctx, second.ID, "picked")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("finish: %v", err)
	}
}

func TestBackupUnsaved(t *testing.T) {
	ctx := context.Background()
	v, repo := unlocked(t)
	if _, err := v.BeginBackup(ctx, true, false); !apperror.Is(err, apperror.BackupUnsaved) {
		t.Fatalf("draft: %v", err)
	}
	repo.saveErr = apperror.New(apperror.VaultSaveFailed, "")
	if _, err := v.UpdateSettings(ctx, vault.DefaultSettings); err == nil {
		t.Fatal("expected failed save")
	}
	if _, err := v.BeginBackup(ctx, false, false); !apperror.Is(err, apperror.BackupUnsaved) {
		t.Fatalf("retained edit: %v", err)
	}
	repo.saveErr = nil
	if _, err := v.UpdateSettings(ctx, vault.DefaultSettings); err != nil {
		t.Fatal(err)
	}
	if _, err := v.BeginBackup(ctx, false, false); err != nil {
		t.Fatal(err)
	}
}

func TestBackupStaleAcrossUnlock(t *testing.T) {
	ctx := context.Background()
	v, _ := unlocked(t)
	previous, err := v.BeginBackup(ctx, false, false)
	if err != nil {
		t.Fatal(err)
	}
	location := v.Location()
	v.Lock()
	if err := v.Open(ctx, location, []byte("test-only-master-password")); err != nil {
		t.Fatal(err)
	}
	current, err := v.BeginBackup(ctx, false, false)
	if err != nil || current.ID == previous.ID {
		t.Fatalf("new generation: %+v %v", current, err)
	}
	if _, err := v.FinishBackup(ctx, previous.ID, "picked"); !errors.Is(err, context.Canceled) {
		t.Fatalf("old generation: %v", err)
	}
}

func TestBackupConflictedAndLocked(t *testing.T) {
	ctx := context.Background()
	v, repo := unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	if _, err := v.UpdateSettings(ctx, vault.DefaultSettings); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Fatalf("conflict fixture: %v", err)
	}
	if _, err := v.BeginBackup(ctx, false, true); !apperror.Is(err, apperror.BackupConflict) {
		t.Fatalf("conflicted request: %v", err)
	}
	v.Lock()
	if _, err := v.BeginBackup(ctx, false, false); !apperror.Is(err, apperror.VaultLocked) {
		t.Fatalf("locked request: %v", err)
	}
}
