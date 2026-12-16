// Package filestore reads and writes the vault file at a location URI, atomically, on desktop and Android (research R8).
package filestore

// Store is the file access the vault repository needs. A location is a URI: file:// on desktop, content:// on Android.
type Store interface {
	Read(loc string) ([]byte, error)
	// WriteAtomic replaces the file with data in one step; a non-nil backup is written to <name>.bak first.
	WriteAtomic(loc string, data, backup []byte) error
	// WriteNew creates the file and fails with VAULT_EXISTS if it is already there.
	WriteNew(loc string, data []byte) error
	Exists(loc string) (bool, error)
	// Sibling is the location of another file in the same folder.
	Sibling(loc, name string) string
	Name(loc string) string
}
