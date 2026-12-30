package vault_repository

import (
	"crypto/rand"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Seal binds plain to its owner, the entry ID and field (research R6); an empty value stays nil.
func (r *repository) Seal(owner vault.SecretOwner, plain []byte) (vault.Secret, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return nil, apperror.New(apperror.VaultLocked, "")
	}
	if len(plain) == 0 {
		return nil, nil
	}
	return r.box.Seal(plain, append(owner.Entry[:], owner.Field...))
}

func (r *repository) Reveal(owner vault.SecretOwner, s vault.Secret) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return nil, apperror.New(apperror.VaultLocked, "")
	}
	if len(s) == 0 {
		return []byte{}, nil
	}
	return r.box.Open(s, append(owner.Entry[:], owner.Field...))
}

func (r *repository) NewEntryID() (vault.EntryID, error) {
	var id vault.EntryID
	_, err := rand.Read(id[:])
	return id, err
}

// Close zeroes the session key and the sealed master password.
func (r *repository) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box != nil {
		r.box.Destroy()
	}
	clear(r.master)
	r.box = nil
	r.master = nil
	r.loc = ""
	r.format = 0
	r.fingerprint = [32]byte{}
}
