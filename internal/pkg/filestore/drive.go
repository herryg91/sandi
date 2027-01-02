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
	progress *driveProgress // nil outside a save
}

// driveProgress is what a save has done so far, for settle.
type driveProgress struct {
	tmp     Doc  // the temporary file this save made
	renamed bool // a rename was asked for, whether or not it was confirmed
}

// drivePoll is the pause between two listings while Drive catches up.
var drivePoll = 250 * time.Millisecond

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

// driveReader is the folder as a read sees it: the vault, or without one the .tmp that Recover may
// finish. A duplicated .bak or .tmp does not stop a vault whose own name is unique from opening.
type driveReader struct{ driveFolder }

func (f driveReader) List() ([]Doc, error) {
	docs, err := f.Folder.List()
	if err != nil {
		return nil, err
	}
	var vault, tmp []Doc
	for _, d := range docs {
		switch d.Name {
		case f.name:
			vault = append(vault, d)
		case f.name + ".tmp":
			tmp = append(tmp, d)
		}
	}
	if len(vault) == 0 {
		vault = tmp
	}
	if len(vault) > 1 {
		return nil, apperror.New(apperror.VaultUnsafeStorage, "Google Drive has duplicate vault names. Give each file a unique name before continuing.")
	}
	return vault, nil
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

// await lists the folder for a few seconds, until ready accepts the document called name.
func (f driveFolder) await(name string, ready func(Doc) (bool, error)) (Doc, error) {
	for i := 0; i <= 20; i++ {
		got, err := f.lookup(name)
		if err != nil {
			return Doc{}, err
		}
		ok, err := ready(got)
		if err != nil {
			return Doc{}, err
		}
		if ok {
			return got, nil
		}
		if i < 20 {
			time.Sleep(drivePoll)
		}
	}
	return Doc{}, apperror.New(apperror.VaultSaveFailed, "Google Drive could not confirm the file. Check the folder before trying again.")
}

// Wait briefly for a new or renamed document to appear. Never substitute a
// different document that happens to have the same name.
func (f driveFolder) published(d Doc, name string) (Doc, error) {
	return f.await(name, func(got Doc) (bool, error) {
		if got.Loc != "" && got.Loc != d.Loc {
			return false, apperror.New(apperror.VaultChangedOnDisk, "")
		}
		return got.Loc != "" && got.CanRename, nil
	})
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

// discard removes a document that this save itself made, so it does not block the next one.
func (f driveFolder) discard(d Doc) {
	if d.Loc != "" {
		_ = f.Folder.Delete(d)
	}
}

func (f driveFolder) Create(name string, data []byte) (Doc, error) {
	d, err := f.Folder.Create(name, data)
	if err != nil {
		f.discard(d)
		return Doc{}, err
	}
	ready, err := f.published(d, name)
	if err != nil {
		f.discard(d)
		return Doc{}, err
	}
	if f.progress != nil {
		f.progress.tmp = ready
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
		return apperror.New(apperror.VaultSaveFailed, "A temporary vault file is already in Google Drive. Wait for syncing to finish. If it stays, move it to another folder and save again.")
	}
	current, err := f.lookup(d.Name)
	if err != nil {
		return err
	}
	if current.Loc != d.Loc || !current.CanRename {
		return apperror.New(apperror.VaultChangedOnDisk, "")
	}
	if err := f.Folder.Delete(d); err != nil {
		return err
	}
	// The next step needs the name, and a listing that still shows the old file is no conflict.
	_, err = f.await(d.Name, func(got Doc) (bool, error) {
		if got.Loc != "" && got.Loc != d.Loc {
			return false, apperror.New(apperror.VaultChangedOnDisk, "")
		}
		return got.Loc == "", nil
	})
	return err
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
	if f.progress != nil {
		f.progress.renamed = true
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
	f.previous, f.pending, f.progress = old, data, &driveProgress{}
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
		return f.settle(err)
	}
	installed, err := f.lookup(f.name)
	if err != nil || installed.Loc == "" || f.verify(installed, data) != nil {
		return apperror.New(apperror.VaultSaveFailed, "Google Drive could not confirm the saved vault. Check the folder before trying again.")
	}
	return nil
}

// settle looks at what a save that failed with cause left behind. The new version may be in place
// after all: listed late, or renamed from the .tmp by another device that opened the vault. While
// the old vault is in place, this save's own .tmp goes. Without a vault it stays, for Recover.
func (f driveFolder) settle(cause error) error {
	if f.progress.renamed {
		vault, err := f.await(f.name, func(got Doc) (bool, error) { return got.Loc != "", nil })
		if err != nil {
			return cause
		}
		if f.verify(vault, f.pending) == nil {
			return nil
		}
		if f.previous == nil || f.verify(vault, f.previous) != nil {
			return cause
		}
	}
	if tmp, err := f.lookup(f.name + ".tmp"); err == nil && tmp.Loc == f.progress.tmp.Loc {
		f.discard(tmp)
	}
	return cause
}
