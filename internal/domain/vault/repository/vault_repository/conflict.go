package vault_repository

import (
	"context"
	"crypto/sha256"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// SaveCopy writes v as "<name> (conflict YYYY-MM-DD HHMM)<ext>" next to the original, never over an existing
// file, and the copy becomes the session's file (research R10).
func (r *repository) SaveCopy(_ context.Context, v vault.Vault) (vault.Location, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return "", apperror.New(apperror.VaultLocked, "")
	}
	var file []byte
	err := encodePayload(v, r.box, func(p []byte) error {
		return r.box.Use(r.master, ownerMaster, func(master []byte) error {
			var err error
			file, err = cryptobox.Seal(p, master)
			return err
		})
	})
	if err != nil {
		return "", err
	}
	orig := r.store.Name(string(r.loc))
	ext := filepath.Ext(orig)
	base := strings.TrimSuffix(orig, ext)
	stamp := time.Now().Format("2006-01-02 1504")
	for n := 1; n <= 100; n++ {
		name := base + " (conflict " + stamp + ")" + ext
		if n > 1 {
			name = base + " (conflict " + stamp + " " + strconv.Itoa(n) + ")" + ext
		}
		loc := r.store.Sibling(string(r.loc), name)
		err := r.store.WriteNew(loc, file)
		if apperror.Is(err, apperror.VaultExists) {
			continue
		}
		if err != nil {
			return "", err
		}
		r.loc = vault.Location(loc)
		r.fingerprint = sha256.Sum256(file)
		return r.loc, nil
	}
	return "", apperror.New(apperror.VaultExists, "")
}

// Reload is "Reload theirs": decrypt the file on disk with the sealed master password, under the same session key.
func (r *repository) Reload(_ context.Context) (vault.Vault, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return vault.Vault{}, apperror.New(apperror.VaultLocked, "")
	}
	file, err := r.store.Read(string(r.loc))
	if err != nil {
		return vault.Vault{}, err
	}
	var v vault.Vault
	err = r.box.Use(r.master, ownerMaster, func(master []byte) error {
		return memseal.WithLocked(len(file), func(buf []byte) error {
			p, err := cryptobox.Open(file, master, buf)
			if err != nil {
				return err
			}
			v, err = decodePayload(p, r.box)
			return err
		})
	})
	if err != nil {
		return vault.Vault{}, err
	}
	r.fingerprint = sha256.Sum256(file)
	return v, nil
}
