package vault_repository

import (
	"context"
	"crypto/sha256"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func (r *repository) Backup(ctx context.Context, op vault.BackupOperation) (vault.Location, error) {
	r.mu.Lock()
	now, open := r.session, r.box != nil
	r.mu.Unlock()
	if !open || now.loc != op.Source || !op.Authorize() {
		return "", context.Canceled
	}
	store, ok := r.store.(filestore.BackupStore)
	if !ok {
		return "", apperror.New(apperror.BackupFolderUnsupported, "")
	}
	data, err := store.ReadBackupSource(ctx, string(now.loc), cryptobox.MaxFileSize)
	if err != nil {
		return "", err
	}
	if !op.Authorize() {
		return "", context.Canceled
	}
	if sum := sha256.Sum256(data); sum != now.fingerprint && sum != now.attempt {
		return "", apperror.New(apperror.BackupSourceChanged, "")
	}
	if op.Share {
		return "", store.ShareBackup(ctx, op.Name, data, op.Authorize)
	}
	saved, err := store.SaveBackup(ctx, string(op.Folder), op.Name, data, op.Authorize)
	return vault.Location(saved), err
}
