// Package filestore reads and writes the vault file at a location URI, atomically, on desktop and Android (research R8).
package filestore

import "context"

// Store is the file access the vault repository needs. A location is a URI: file:// on desktop, content:// on Android.
type Store interface {
	// Read returns at most limit+1 bytes: a longer result means the file is over the limit.
	Read(loc string, limit int) ([]byte, error)
	// CheckSafe fails with VAULT_UNSAFE_STORAGE when the file could only be rewritten in place; it changes nothing.
	CheckSafe(loc string) error
	// WriteAtomic replaces the file with data in one step; a non-nil backup is written to <name>.bak first.
	WriteAtomic(loc string, data, backup []byte) error
	// WriteNew creates the file, reads it back and compares; it fails with VAULT_EXISTS if the name is taken.
	WriteNew(loc string, data []byte) error
	Exists(loc string) (bool, error)
	// Sibling is the location of another file in the same folder.
	Sibling(loc, name string) string
	Name(loc string) string
}

// InitialWriter publishes a new vault and may create the single permitted home child.
type InitialWriter interface {
	WriteInitial(loc string, data []byte, homeChild string) error
}

// Folder is one folder of an Android document provider, or a fake in tests. Its names are never
// overwritten: creating or renaming onto a name that is taken gives another name, such as
// "x (1).sandi", so the journal checks the name it got after every step (research R8).
type Folder interface {
	List() ([]Doc, error)
	// Create makes a document, writes data and syncs it.
	Create(name string, data []byte) (Doc, error)
	Rename(d Doc, name string) (Doc, error)
	Delete(d Doc) error
	// Read returns at most limit+1 bytes.
	Read(d Doc, limit int) ([]byte, error)
}

// Doc is a document in a Folder.
type Doc struct {
	Loc       string
	Name      string
	CanRename bool
}

// BackupStore separates snapshot I/O from the ordinary save journal.
type BackupStore interface {
	ReadBackupSource(ctx context.Context, loc string, max int) ([]byte, error)
	SaveBackup(ctx context.Context, folder, name string, data []byte, authorize func() bool) (string, error)
	ShareBackup(ctx context.Context, name string, data []byte, authorize func() bool) error
}
