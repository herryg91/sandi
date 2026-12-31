package vault_repository

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// StageFile reads without r.mu, which Lock waits for, and seals only for the session it started in.
func (r *repository) StageFile(ctx context.Context, credential vault.ID, source vault.Location) (vault.StagedFile, error) {
	r.mu.Lock()
	box := r.box
	r.mu.Unlock()
	if box == nil {
		return vault.StagedFile{}, apperror.New(apperror.VaultLocked, "")
	}
	name, data, err := r.files.ReadSource(ctx, string(source), vault.MaxFile)
	defer func() { clear(data) }()
	if err != nil {
		return vault.StagedFile{}, err
	}
	leaf := []byte(name)
	defer clear(leaf)
	if len(leaf) == 0 || len(data) == 0 || !leafName(leaf) {
		return vault.StagedFile{}, apperror.New(apperror.ItemFileUnreadable, "")
	}
	sealedName, err := box.Seal(leaf, append(credential[:], vault.SecretFilename...))
	if err != nil {
		return vault.StagedFile{}, apperror.New(apperror.VaultLocked, "")
	}
	sealedFile, err := box.Seal(data, append(credential[:], vault.SecretFile...))
	if err != nil {
		return vault.StagedFile{}, apperror.New(apperror.VaultLocked, "")
	}
	return vault.StagedFile{Name: name, Size: len(sealedFile) - memseal.Overhead, SealedName: sealedName, SealedFile: sealedFile}, nil
}
