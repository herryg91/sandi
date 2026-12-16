//go:build android

package filestore

import (
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// Android stores files in a folder the user granted, through the Storage Access Framework, and
// saves with the journal (research R8). Whole tells a complete vault file from a cut-short one, so
// recovery never promotes a broken .tmp.
type Android struct {
	Whole func([]byte) bool
}

// safFolder is the folder that holds a location, as a Folder for the journal.
type safFolder struct{ dir string }

// Read finishes a save that stopped after step 3 of the journal, then reads the vault. A lost
// folder grant reads as an unreadable vault, not as a save error.
func (a Android) Read(loc string) ([]byte, error) {
	data, err := Recover(safFolder{saf.Parent(loc)}, saf.Name(loc), a.Whole)
	if apperror.Is(err, apperror.VaultNoWritePermission) {
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	return data, err
}

func (Android) WriteAtomic(loc string, data, backup []byte) error {
	return Journal(safFolder{saf.Parent(loc)}, saf.Name(loc), data, backup)
}

func (Android) WriteNew(loc string, data []byte) error {
	f := safFolder{saf.Parent(loc)}
	docs, err := f.List()
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	for _, d := range docs {
		if d.Name == saf.Name(loc) {
			return apperror.New(apperror.VaultExists, "")
		}
	}
	return Journal(f, saf.Name(loc), data, nil)
}

func (Android) Exists(loc string) (bool, error) {
	docs, err := safFolder{saf.Parent(loc)}.List()
	if err != nil {
		return false, apperror.New(apperror.VaultUnreadable, "")
	}
	for _, d := range docs {
		if d.Name == saf.Name(loc) {
			return true, nil
		}
	}
	return false, nil
}

func (Android) Sibling(loc, name string) string { return saf.Sibling(loc, name) }

func (Android) Name(loc string) string { return saf.Name(loc) }

func (f safFolder) List() ([]Doc, error) {
	docs, err := saf.List(f.dir)
	if err != nil {
		return nil, safErr(err)
	}
	out := make([]Doc, len(docs))
	for i, d := range docs {
		out[i] = Doc{Loc: d.Loc, Name: d.Name, CanRename: d.Flags&saf.FlagRename != 0}
	}
	return out, nil
}

func (f safFolder) Create(name string, data []byte) (Doc, error) {
	d, err := saf.Create(f.dir, name, data)
	return Doc{Loc: d.Loc, Name: d.Name, CanRename: d.Flags&saf.FlagRename != 0}, safErr(err)
}

func (safFolder) Rename(d Doc, name string) (Doc, error) {
	n, err := saf.Rename(d.Loc, name)
	return Doc{Loc: n.Loc, Name: n.Name, CanRename: n.Flags&saf.FlagRename != 0}, safErr(err)
}

func (safFolder) Delete(d Doc) error { return safErr(saf.Delete(d.Loc)) }

func (safFolder) Read(d Doc) ([]byte, error) {
	b, err := saf.Read(d.Loc)
	return b, safErr(err)
}

func (safFolder) Rewrite(d Doc, data []byte) error { return safErr(saf.Rewrite(d.Loc, data)) }
