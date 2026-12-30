package vault_repository

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"strconv"
	"unicode/utf8"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

// seal encrypts v in the given format under the session's master password; the caller holds r.mu.
func (r *repository) seal(v vault.Vault, format vault.Format) ([]byte, error) {
	var file []byte
	err := encodePayload(v, r.box, uint16(format), func(p []byte) error {
		return r.box.Use(r.master, ownerMaster, func(master []byte) error {
			var err error
			file, err = cryptobox.Seal(p, master, uint16(format))
			return err
		})
	})
	return file, err
}

// source reads the session's file and fails with VAULT_CHANGED_ON_DISK unless it is the one check saw; the caller holds r.mu.
func (r *repository) source(check vault.SaveCheck) ([]byte, error) {
	file, err := r.store.Read(string(r.loc), cryptobox.MaxFileSize)
	if apperror.Is(err, apperror.VaultNotFound) {
		if check.Missing {
			return nil, nil
		}
		return nil, apperror.New(apperror.VaultChangedOnDisk, "")
	}
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(file)
	if check.Missing || subtle.ConstantTimeCompare(sum[:], check.Fingerprint[:]) != 1 {
		return nil, apperror.New(apperror.VaultChangedOnDisk, "")
	}
	return file, nil
}

// writeSibling creates prefix+suffix next to the vault, numbered after sep while the name is taken; the caller holds r.mu.
func (r *repository) writeSibling(prefix, sep, suffix string, file []byte) (vault.Location, error) {
	for n := 1; n <= 100; n++ {
		name := prefix + suffix
		if n > 1 {
			name = prefix + sep + strconv.Itoa(n) + suffix
		}
		loc := r.store.Sibling(string(r.loc), name)
		err := r.store.WriteNew(loc, file)
		if apperror.Is(err, apperror.VaultExists) {
			continue
		}
		return vault.Location(loc), err
	}
	return "", apperror.New(apperror.VaultExists, "")
}

// leafName reports whether a file format field can hold name as a file's own name, without a path.
func leafName(name []byte) bool {
	return utf8.Valid(name) && !bytes.ContainsAny(name, "/\x00")
}
