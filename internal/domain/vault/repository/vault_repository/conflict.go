package vault_repository

import (
	"context"
	"crypto/sha256"
	"path/filepath"
	"strings"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// SaveCopy writes "<name> (conflict YYYY-MM-DD HHMM)<ext>" next to the original, never over an existing
// file, and the copy becomes the session's file (research R10).
func (r *repository) SaveCopy(_ context.Context, op vault.SaveOperation) (vault.Location, error) {
	r.io.Lock()
	defer r.io.Unlock()
	now, err := r.current()
	if err != nil {
		return "", err
	}
	file, err := r.seal(op.Vault, op.Check.Target)
	if err != nil {
		return "", err
	}
	if !op.Authorize() {
		return "", context.Canceled
	}
	orig := r.store.Name(string(now.loc))
	ext := filepath.Ext(orig)
	loc, err := r.writeSibling(now.loc, strings.TrimSuffix(orig, ext)+" (conflict "+time.Now().Format("2006-01-02 1504"), " ", ")"+ext, file)
	if err != nil {
		return "", err
	}
	r.wrote(loc, op.Check.Target, file)
	return loc, nil
}

// SaveAsCopy leaves the original alone; the new vault becomes the session's file once it reads back (spec 003 operations.md).
func (r *repository) SaveAsCopy(_ context.Context, op vault.SaveOperation, to vault.Location) error {
	r.io.Lock()
	defer r.io.Unlock()
	now, err := r.current()
	if err != nil {
		return err
	}
	if !op.Known {
		if _, err := r.source(now, op.Check); err != nil {
			return err
		}
	}
	file, err := r.seal(op.Vault, op.Check.Target)
	if err != nil {
		return err
	}
	if !op.Authorize() {
		return context.Canceled
	}
	if err := r.store.WriteNew(string(to), file); err != nil {
		return err
	}
	r.wrote(to, op.Check.Target, file)
	return nil
}

// Reload is "Reload theirs": decrypt the file on disk with the sealed master password, under the same session key.
func (r *repository) Reload(_ context.Context) (vault.Vault, error) {
	r.io.Lock()
	defer r.io.Unlock()
	now, err := r.current()
	if err != nil {
		return vault.Vault{}, err
	}
	file, err := r.store.Read(string(now.loc), cryptobox.MaxFileSize)
	if err != nil {
		return vault.Vault{}, err
	}
	h, err := cryptobox.ReadHeader(file)
	if err != nil {
		return vault.Vault{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return vault.Vault{}, apperror.New(apperror.VaultLocked, "")
	}
	var v vault.Vault
	err = r.box.Use(r.master, ownerMaster, func(master []byte) error {
		return memseal.WithLocked(len(file), func(buf []byte) error {
			p, err := cryptobox.Open(file, master, buf)
			if err != nil {
				return err
			}
			v, err = decodePayload(p, r.box, h.Version)
			return err
		})
	})
	if err != nil {
		return vault.Vault{}, err
	}
	r.session = session{loc: now.loc, format: vault.Format(h.Version), fingerprint: sha256.Sum256(file)}
	return v, nil
}
