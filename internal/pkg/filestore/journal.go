package filestore

import "github.com/herryg91/sandi/internal/pkg/apperror"

// Journal saves data as the file name in f, where a name is never overwritten (research R8):
//
//  1. write name.tmp;
//  2. delete the old name.bak;
//  3. rename the vault to name.bak;
//  4. rename name.tmp to the vault.
//
// A crash after step 3 leaves no vault and a whole .tmp, which Recover finishes. A .tmp left by an
// earlier crash is deleted first. A folder that cannot rename fails with VAULT_UNSAFE_STORAGE and
// keeps every file: no vault is rewritten in place (spec 003 vault-format.md).
func Journal(f Folder, name string, data []byte) error {
	docs, err := f.List()
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	return journal(f, name, data, docs)
}

func journal(f Folder, name string, data []byte, docs []Doc) error {
	var vault, tmp, bak *Doc
	for i := range docs {
		switch docs[i].Name {
		case name:
			vault = &docs[i]
		case name + ".tmp":
			tmp = &docs[i]
		case name + ".bak":
			bak = &docs[i]
		}
	}
	if vault != nil && !vault.CanRename {
		return apperror.New(apperror.VaultUnsafeStorage, "")
	}
	if tmp != nil {
		if err := f.Delete(*tmp); err != nil {
			return failed(err, apperror.VaultSaveFailed)
		}
	}
	t, err := f.Create(name+".tmp", data)
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	if t.Name != name+".tmp" || !t.CanRename {
		_ = f.Delete(t)
		if !t.CanRename {
			return apperror.New(apperror.VaultUnsafeStorage, "")
		}
		return apperror.New(apperror.VaultSaveFailed, "")
	}
	var old Doc
	if vault != nil {
		if bak != nil {
			if err := f.Delete(*bak); err != nil {
				return failed(err, apperror.VaultSaveFailed)
			}
		}
		if old, err = f.Rename(*vault, name+".bak"); err != nil {
			return failed(err, apperror.VaultSaveFailed)
		}
		if old.Name != name+".bak" {
			_, _ = f.Rename(old, name)
			return apperror.New(apperror.VaultSaveFailed, "")
		}
	}
	d, err := f.Rename(t, name)
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	if d.Name != name {
		// The new version goes back to .tmp first, so a crash here still leaves one that Recover finds.
		_, _ = f.Rename(d, name+".tmp")
		if vault != nil {
			_, _ = f.Rename(old, name)
		}
		return apperror.New(apperror.VaultSaveFailed, "")
	}
	return nil
}

// Recover reads the file name from f. If a save stopped after step 3 of Journal, the vault is
// missing and name.tmp holds the new version: when whole accepts it, the rename is finished first.
func Recover(f Folder, name string, limit int, whole func([]byte) bool) ([]byte, error) {
	docs, err := f.List()
	if err != nil {
		return nil, failed(err, apperror.VaultUnreadable)
	}
	var tmp *Doc
	for i := range docs {
		switch docs[i].Name {
		case name:
			data, err := f.Read(docs[i], limit)
			return data, failed(err, apperror.VaultUnreadable)
		case name + ".tmp":
			tmp = &docs[i]
		}
	}
	if tmp == nil {
		return nil, apperror.New(apperror.VaultNotFound, "")
	}
	data, err := f.Read(*tmp, limit)
	if err != nil || !whole(data) {
		return nil, apperror.New(apperror.VaultNotFound, "")
	}
	d, err := f.Rename(*tmp, name)
	if err == nil && d.Name != name {
		err = apperror.New(apperror.VaultUnreadable, "")
	}
	if err != nil {
		return nil, failed(err, apperror.VaultUnreadable)
	}
	return data, nil
}
