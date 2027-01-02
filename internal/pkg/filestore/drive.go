package filestore

import (
	"bytes"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Drive can have two documents with the same display name. Restrict the
// journal to unambiguous names, and check the IDs returned by the provider
// against a fresh listing at each step.
type driveFolder struct {
	Folder
	name     string
	previous []byte
	pending  []byte
}

func (f driveFolder) List() ([]Doc, error) {
	docs, err := f.Folder.List()
	if err != nil {
		return nil, err
	}
	var out []Doc
	for _, d := range docs {
		if d.Name != f.name && d.Name != f.name+".tmp" && d.Name != f.name+".bak" {
			continue
		}
		for _, other := range out {
			if d.Name == other.Name || d.Loc == other.Loc {
				return nil, apperror.New(apperror.VaultUnsafeStorage, "Google Drive has duplicate vault or backup names. Give each file a unique name before continuing.")
			}
		}
		out = append(out, d)
	}
	return out, nil
}

func (f driveFolder) lookup(name string) (Doc, error) {
	docs, err := f.List()
	for _, d := range docs {
		if d.Name == name {
			return d, nil
		}
	}
	return Doc{}, err
}

// Wait briefly for a new or renamed document to appear. Never substitute a
// different document that happens to have the same name.
func (f driveFolder) published(d Doc, name string) (Doc, error) {
	for i := 0; i <= 20; i++ {
		got, err := f.lookup(name)
		if err != nil {
			return Doc{}, err
		}
		if got.Loc != "" && got.Loc != d.Loc {
			return Doc{}, apperror.New(apperror.VaultChangedOnDisk, "")
		}
		if got.Loc != "" && got.CanRename {
			return got, nil
		}
		if i < 20 {
			time.Sleep(250 * time.Millisecond)
		}
	}
	return Doc{}, apperror.New(apperror.VaultSaveFailed, "Google Drive could not confirm the file. Check the folder before trying again.")
}

func (f driveFolder) verify(d Doc, want []byte) error {
	got, err := f.Read(d, len(want))
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return apperror.New(apperror.VaultChangedOnDisk, "")
	}
	return nil
}

func (f driveFolder) Create(name string, data []byte) (Doc, error) {
	d, err := f.Folder.Create(name, data)
	if err != nil {
		return Doc{}, err
	}
	ready, err := f.published(d, name)
	if err != nil {
		return Doc{}, err
	}
	// Confirm the temporary bytes before the journal touches the original.
	if err := f.verify(ready, data); err != nil {
		return Doc{}, apperror.New(apperror.VaultSaveFailed, "Google Drive could not verify the temporary file. Your original vault is unchanged.")
	}
	return ready, nil
}

func (f driveFolder) Delete(d Doc) error {
	// A temporary file may belong to a save on another device.
	if d.Name != f.name+".bak" {
		return apperror.New(apperror.VaultUnsafeStorage, "A temporary vault file is already in Google Drive. Wait for syncing to finish or choose another name.")
	}
	current, err := f.lookup(d.Name)
	if err != nil {
		return err
	}
	if current.Loc != d.Loc || !current.CanRename {
		return apperror.New(apperror.VaultChangedOnDisk, "")
	}
	return f.Folder.Delete(d)
}

func (f driveFolder) Rename(d Doc, name string) (Doc, error) {
	current, err := f.lookup(d.Name)
	if err != nil {
		return Doc{}, err
	}
	if current.Loc != d.Loc || !current.CanRename {
		return Doc{}, apperror.New(apperror.VaultChangedOnDisk, "")
	}
	if d.Name == f.name && f.pending != nil {
		if err := f.verify(d, f.previous); err != nil {
			return Doc{}, err
		}
	}
	if d.Name == f.name+".tmp" && f.pending != nil {
		if err := f.verify(d, f.pending); err != nil {
			return Doc{}, err
		}
	}
	dest, err := f.lookup(name)
	if err != nil {
		return Doc{}, err
	}
	if dest.Loc != "" {
		return Doc{}, apperror.New(apperror.VaultChangedOnDisk, "")
	}
	moved, err := f.Folder.Rename(d, name)
	if err != nil {
		return Doc{}, err
	}
	return f.published(moved, name)
}

// Never turn a stale "new vault" request into a replacement, even if a
// second device publishes the same name between the initial checks.
func (f driveFolder) save(data, old []byte) error {
	f.previous, f.pending = old, data
	docs, err := f.List()
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	var current Doc
	for _, d := range docs {
		switch d.Name {
		case f.name:
			current = d
		case f.name + ".bak":
			if !d.CanRename {
				return apperror.New(apperror.VaultUnsafeStorage, "")
			}
		}
	}
	if old == nil && current.Loc != "" {
		return apperror.New(apperror.VaultExists, "")
	}
	if old != nil {
		if current.Loc == "" {
			return apperror.New(apperror.VaultChangedOnDisk, "")
		}
		if err := f.verify(current, old); err != nil {
			return failed(err, apperror.VaultSaveFailed)
		}
	}
	if err := journal(f, f.name, data, docs); err != nil {
		return err
	}
	installed, err := f.lookup(f.name)
	if err != nil || installed.Loc == "" || f.verify(installed, data) != nil {
		return apperror.New(apperror.VaultSaveFailed, "Google Drive could not confirm the saved vault. Check the folder before trying again.")
	}
	return nil
}
