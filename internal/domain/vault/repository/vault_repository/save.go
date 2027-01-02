package vault_repository

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// maxKeptName leaves room within a 255-byte file name for the date and number of a kept copy and its temporary name.
const maxKeptName = 200

// CheckSave plans a version 3 save against the expected file.
func (r *repository) CheckSave(_ context.Context, v vault.Vault, over bool) (vault.SaveCheck, error) {
	r.io.Lock()
	defer r.io.Unlock()
	now, err := r.current()
	if err != nil {
		return vault.SaveCheck{}, err
	}
	check := vault.SaveCheck{Session: now.format, Source: now.format, Target: vault.FormatItems, Fingerprint: now.fingerprint}
	if _, err := payloadSize(v, uint16(check.Target)); err != nil {
		return check, err
	}
	verified := true
	if over {
		theirs, err := r.store.Read(string(now.loc), cryptobox.MaxFileSize)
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
		if verified && !check.Missing && check.Target > check.Source {
			verified = r.opens(theirs)
		}
	}
	if !verified {
		return check, apperror.New(apperror.VaultUnsafeStorage, "")
	}
	return check, r.store.CheckSafe(string(now.loc))
}

// opens reports whether the session's master password decrypts file.
func (r *repository) opens(file []byte) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.box != nil && r.box.Use(r.master, ownerMaster, func(master []byte) error {
		return memseal.WithLocked(len(file), func(buf []byte) error {
			_, err := cryptobox.Open(file, master, buf)
			return err
		})
	}) == nil
}

// Save writes op.Vault with a fresh salt and nonce atomically, keeping the previous file as .bak (research R5, R8).
func (r *repository) Save(_ context.Context, op vault.SaveOperation) (vault.Location, error) {
	r.io.Lock()
	defer r.io.Unlock()
	now, err := r.current()
	if err != nil {
		return "", err
	}
	old, err := r.source(now, op.Check)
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
	if !op.Check.Missing && op.Check.Target > op.Check.Source {
		name := r.store.Name(string(now.loc))
		if len(name) > maxKeptName {
			name = "vault"
		}
		kept, err = r.writeSibling(now.loc, name+".pre-v3-"+time.Now().Format("20060102-150405"), "-", ".bak", old)
		if err != nil {
			return "", apperror.New(apperror.VaultUpgradeBackupFailed, "")
		}
	}
	// The key derivation and the copy took time: the file must still be the one that was checked.
	if _, err := r.source(now, op.Check); err != nil {
		return "", err
	}
	if !op.Authorize() {
		return "", context.Canceled
	}
	if err := r.store.WriteAtomic(string(now.loc), file, old); err != nil {
		r.mu.Lock()
		// A failed upgrade is left out: the session still has the older format, which would be wrong for that file.
		if r.box != nil && r.format == op.Check.Target {
			r.attempt = sha256.Sum256(file)
		}
		r.mu.Unlock()
		return "", err
	}
	r.wrote(now.loc, op.Check.Target, file)
	return kept, nil
}
