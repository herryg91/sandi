package vault_repository

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/cryptobox"
)

// Save checks the file is the one last read or written (research R9), then writes v with a fresh salt and nonce
// atomically, keeping the previous file as .bak (research R5, R8).
func (r *repository) Save(_ context.Context, v vault.Vault) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return apperror.New(apperror.VaultLocked, "")
	}
	old, err := r.store.Read(string(r.loc))
	if apperror.Is(err, apperror.VaultNotFound) {
		return apperror.New(apperror.VaultChangedOnDisk, "")
	}
	if err != nil {
		return err
	}
	sum := sha256.Sum256(old)
	if subtle.ConstantTimeCompare(sum[:], r.fingerprint[:]) != 1 {
		return apperror.New(apperror.VaultChangedOnDisk, "")
	}
	var file []byte
	err = encodePayload(v, r.box, func(p []byte) error {
		return r.box.Use(r.master, ownerMaster, func(master []byte) error {
			file, err = cryptobox.Seal(p, master)
			return err
		})
	})
	if err != nil {
		return err
	}
	if err := r.store.WriteAtomic(string(r.loc), file, old); err != nil {
		return err
	}
	r.fingerprint = sha256.Sum256(file)
	return nil
}

// SaveOver is "Keep mine": their file, whatever it holds now, becomes the .bak and ours replaces it.
func (r *repository) SaveOver(_ context.Context, v vault.Vault) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return apperror.New(apperror.VaultLocked, "")
	}
	theirs, err := r.store.Read(string(r.loc))
	if err != nil && !apperror.Is(err, apperror.VaultNotFound) {
		return err
	}
	var file []byte
	err = encodePayload(v, r.box, func(p []byte) error {
		return r.box.Use(r.master, ownerMaster, func(master []byte) error {
			file, err = cryptobox.Seal(p, master)
			return err
		})
	})
	if err != nil {
		return err
	}
	if err := r.store.WriteAtomic(string(r.loc), file, theirs); err != nil {
		return err
	}
	r.fingerprint = sha256.Sum256(file)
	return nil
}
