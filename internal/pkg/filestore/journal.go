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
// earlier crash is deleted first. The .bak is the old vault itself, so backup is used only by the
// fallback for a provider that cannot rename: there the backup is written in full first, then the
// vault is rewritten in place, and a crash leaves a good .bak.
func Journal(f Folder, name string, data, backup []byte) error {
	docs, err := f.List()
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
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
	if tmp != nil {
		if err := f.Delete(*tmp); err != nil {
			return failed(err, apperror.VaultSaveFailed)
		}
	}
	if vault != nil && !vault.CanRename {
		if backup == nil {
			if backup, err = f.Read(*vault); err != nil {
				return failed(err, apperror.VaultSaveFailed)
			}
		}
		if bak != nil {
			err = f.Rewrite(*bak, backup)
		} else {
			var d Doc
			if d, err = f.Create(name+".bak", backup); err == nil && d.Name != name+".bak" {
				_ = f.Delete(d)
				err = apperror.New(apperror.VaultSaveFailed, "")
			}
		}
		if err != nil {
			return failed(err, apperror.VaultSaveFailed)
		}
		return failed(f.Rewrite(*vault, data), apperror.VaultSaveFailed)
	}
	t, err := f.Create(name+".tmp", data)
	if err == nil && t.Name != name+".tmp" {
		_ = f.Delete(t)
		err = apperror.New(apperror.VaultSaveFailed, "")
	}
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	if vault != nil {
		if bak != nil {
			if err := f.Delete(*bak); err != nil {
				return failed(err, apperror.VaultSaveFailed)
			}
		}
		d, err := f.Rename(*vault, name+".bak")
		if err == nil && d.Name != name+".bak" {
			err = apperror.New(apperror.VaultSaveFailed, "")
		}
		if err != nil {
			return failed(err, apperror.VaultSaveFailed)
		}
	}
	d, err := f.Rename(t, name)
	if err == nil && d.Name != name {
		err = apperror.New(apperror.VaultSaveFailed, "")
	}
	return failed(err, apperror.VaultSaveFailed)
}

// Recover reads the file name from f. If a save stopped after step 3 of Journal, the vault is
// missing and name.tmp holds the new version: when whole accepts it, the rename is finished first.
func Recover(f Folder, name string, whole func([]byte) bool) ([]byte, error) {
	docs, err := f.List()
	if err != nil {
		return nil, failed(err, apperror.VaultUnreadable)
	}
	var tmp *Doc
	for i := range docs {
		switch docs[i].Name {
		case name:
			data, err := f.Read(docs[i])
			return data, failed(err, apperror.VaultUnreadable)
		case name + ".tmp":
			tmp = &docs[i]
		}
	}
	if tmp == nil {
		return nil, apperror.New(apperror.VaultNotFound, "")
	}
	data, err := f.Read(*tmp)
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
