package vault_repository

import (
	"context"
	"crypto/sha256"
	"slices"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// maxKeptName leaves room within a 255-byte file name for the date and number of a kept copy and its temporary name.
const maxKeptName = 200

// CheckSave picks the lowest format that holds v and never goes below the file it replaces (spec 003 vault-format.md).
func (r *repository) CheckSave(_ context.Context, v vault.Vault, over bool) (vault.SaveCheck, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return vault.SaveCheck{}, apperror.New(apperror.VaultLocked, "")
	}
	check := vault.SaveCheck{Source: r.format, Target: r.format, Fingerprint: r.fingerprint}
	needed := vault.FormatLogin
	if slices.ContainsFunc(v.Entries, func(e vault.Entry) bool { return e.Kind != vault.KindLogin }) {
		needed = vault.FormatTyped
	}
	verified := true
	if over {
		theirs, err := r.store.Read(string(r.loc), cryptobox.MaxFileSize)
		check.Missing = apperror.Is(err, apperror.VaultNotFound)
		if err != nil && !check.Missing {
			return check, err
		}
		if !check.Missing {
			check.Fingerprint = sha256.Sum256(theirs)
			h, err := cryptobox.ReadHeader(theirs)
			verified = err == nil
			if verified {
				check.Source = vault.Format(h.Version)
			}
		}
		// Only a file this session can open may be archived as the old vault and replaced by a newer format.
		if verified && max(r.format, needed) > check.Source {
			verified = !check.Missing && r.box.Use(r.master, ownerMaster, func(master []byte) error {
				return memseal.WithLocked(len(theirs), func(buf []byte) error {
					_, err := cryptobox.Open(theirs, master, buf)
					return err
				})
			}) == nil
		}
	}
	check.Target = max(r.format, check.Source, needed)
	if _, err := payloadSize(v, uint16(check.Target)); err != nil {
		return check, err
	}
	if !verified {
		return check, apperror.New(apperror.VaultUnsafeStorage, "")
	}
	return check, r.store.CheckSafe(string(r.loc))
}

// Save writes op.Vault with a fresh salt and nonce atomically, keeping the previous file as .bak (research R5, R8).
func (r *repository) Save(_ context.Context, op vault.SaveOperation) (vault.Location, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.box == nil {
		return "", apperror.New(apperror.VaultLocked, "")
	}
	old, err := r.source(op.Check)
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
	var kept vault.Location
	if op.Check.Target > op.Check.Source {
		name := r.store.Name(string(r.loc))
		if len(name) > maxKeptName {
			name = "vault"
		}
		kept, err = r.writeSibling(name+".pre-v2-"+time.Now().Format("20060102-150405"), "-", ".bak", old)
		if err != nil {
			return "", apperror.New(apperror.VaultUpgradeBackupFailed, "")
		}
	}
	// The key derivation and the copy took time: the file must still be the one that was checked.
	if _, err := r.source(op.Check); err != nil {
		return "", err
	}
	if !op.Authorize() {
		return "", context.Canceled
	}
	if err := r.store.WriteAtomic(string(r.loc), file, old); err != nil {
		return "", err
	}
	r.format, r.fingerprint = op.Check.Target, sha256.Sum256(file)
	return kept, nil
}
