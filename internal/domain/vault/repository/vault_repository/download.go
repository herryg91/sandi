package vault_repository

import (
	"context"
	"crypto/subtle"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func (r *repository) VerifyMaster(master []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return apperror.New(apperror.VaultLocked, "")
	}
	return r.box.Use(r.master, ownerMaster, func(own []byte) error {
		if subtle.ConstantTimeCompare(own, master) != 1 {
			return apperror.New(apperror.DownloadPasswordInvalid, "")
		}
		return nil
	})
}

func (r *repository) SuggestName(c vault.Credential) (string, error) {
	name, err := r.Reveal(vault.SecretOwner{ID: c.ID, Field: vault.SecretFilename}, c.FileName)
	if err != nil {
		return "", err
	}
	defer clear(name)
	// S7: the name becomes a string for the field where the user can change it.
	if s := string(name); filestore.SafeName(s) {
		return s, nil
	}
	return "", nil
}

// Download makes the file before it opens the secret, and holds no lock while it writes.
func (r *repository) Download(ctx context.Context, op vault.DownloadOperation) error {
	r.mu.Lock()
	box, loc := r.box, r.loc
	r.mu.Unlock()
	if box == nil || !op.Authorize() {
		return context.Canceled
	}
	out, err := r.files.CreateOutput(ctx, string(op.Folder), op.Name, string(loc))
	if err != nil {
		return err
	}
	data, err := box.Open(op.Credential.File, append(op.Credential.ID[:], vault.SecretFile...))
	defer clear(data)
	if err != nil {
		// The session ended meanwhile: Put then only removes the empty file.
		return filestore.Put(out, nil, func() bool { return false })
	}
	return filestore.Put(out, data, func() bool { return ctx.Err() == nil && op.Authorize() })
}
