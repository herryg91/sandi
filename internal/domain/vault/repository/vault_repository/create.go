package vault_repository

import (
	"context"
	"crypto/sha256"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// Create writes a new vault file in the typed format, which must not exist yet, then starts a session for it.
func (r *repository) Create(_ context.Context, loc vault.Location, master []byte, v vault.Vault) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	box, err := memseal.New()
	if err != nil {
		return err
	}
	var file []byte
	err = encodePayload(v, box, cryptobox.VersionTyped, func(p []byte) error {
		file, err = cryptobox.Seal(p, master, cryptobox.VersionTyped)
		return err
	})
	if err == nil {
		err = r.store.WriteNew(string(loc), file)
	}
	var sealedMaster []byte
	if err == nil {
		sealedMaster, err = box.Seal(master, ownerMaster)
	}
	if err != nil {
		box.Destroy()
		return err
	}
	if r.box != nil {
		r.box.Destroy()
	}
	r.loc, r.format, r.box, r.master, r.fingerprint = loc, vault.FormatTyped, box, sealedMaster, sha256.Sum256(file)
	return nil
}
