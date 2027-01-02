package vault_repository

import (
	"context"
	"crypto/sha256"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/filestore"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// Create writes a new vault file in version 3, which must not exist yet, then starts a session for it.
func (r *repository) Create(_ context.Context, loc vault.Location, master []byte, v vault.Vault) error {
	r.io.Lock()
	defer r.io.Unlock()
	box, err := memseal.New()
	if err != nil {
		return err
	}
	var file []byte
	err = encodePayload(v, box, cryptobox.VersionItems, func(p []byte) error {
		file, err = cryptobox.Seal(p, master, cryptobox.VersionItems)
		return err
	})
	if err == nil {
		if initial, ok := r.store.(filestore.InitialWriter); ok {
			err = initial.WriteInitial(string(loc), file, vault.DefaultHomeChild)
		} else {
			err = r.store.WriteNew(string(loc), file)
		}
	}
	var sealedMaster []byte
	if err == nil {
		sealedMaster, err = box.Seal(master, ownerMaster)
	}
	if err != nil {
		box.Destroy()
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box != nil {
		r.box.Destroy()
	}
	r.box, r.master = box, sealedMaster
	r.session = session{loc: loc, format: vault.FormatItems, fingerprint: sha256.Sum256(file)}
	return nil
}
