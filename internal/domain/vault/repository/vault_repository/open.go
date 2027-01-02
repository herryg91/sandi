package vault_repository

import (
	"context"
	"crypto/sha256"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// Open decrypts the file into locked memory, seals every secret at once and starts a session; the payload is zeroed.
// This is the one place VAULT_WRONG_PASSWORD_OR_DAMAGED comes from (contracts/errors.md).
func (r *repository) Open(_ context.Context, loc vault.Location, master []byte) (vault.Vault, error) {
	r.io.Lock()
	defer r.io.Unlock()
	file, err := r.store.Read(string(loc), cryptobox.MaxFileSize)
	if err != nil {
		return vault.Vault{}, err
	}
	h, err := cryptobox.ReadHeader(file)
	if err != nil {
		return vault.Vault{}, err
	}
	box, err := memseal.New()
	if err != nil {
		return vault.Vault{}, err
	}
	var v vault.Vault
	err = memseal.WithLocked(len(file), func(buf []byte) error {
		p, err := cryptobox.Open(file, master, buf)
		if err != nil {
			return err
		}
		v, err = decodePayload(p, box, h.Version)
		return err
	})
	var sealedMaster []byte
	if err == nil {
		sealedMaster, err = box.Seal(master, ownerMaster)
	}
	if err != nil {
		box.Destroy()
		return vault.Vault{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box != nil {
		r.box.Destroy()
	}
	r.box, r.master = box, sealedMaster
	r.session = session{loc: loc, format: vault.Format(h.Version), fingerprint: sha256.Sum256(file)}
	return v, nil
}
