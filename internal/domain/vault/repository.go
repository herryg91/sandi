package vault

import "context"

// IRepositoryVault is the encrypted vault file. It holds the session: location, sealed master password,
// session key and the file fingerprint (contracts/usecases.md).
type IRepositoryVault interface {
	Backup(context.Context, BackupOperation) (Location, error)
	// Inspect reads the header only and returns the file's display name.
	Inspect(ctx context.Context, loc Location) (name string, err error)
	Create(ctx context.Context, loc Location, master []byte, v Vault) error
	Open(ctx context.Context, loc Location, master []byte) (Vault, error)
	// Save fails with VAULT_CHANGED_ON_DISK when the file differs from the one last read or written (research R9).
	Save(ctx context.Context, v Vault) error
	// SaveOver is "Keep mine": their file becomes the .bak.
	SaveOver(ctx context.Context, v Vault) error
	SaveCopy(ctx context.Context, v Vault) (Location, error)
	Reload(ctx context.Context) (Vault, error)
	Seal(owner SecretOwner, plain []byte) (Secret, error)
	// Reveal fails if s was sealed for another owner; the caller zeroes the result.
	Reveal(owner SecretOwner, s Secret) ([]byte, error)
	NewEntryID() (EntryID, error)
	// Close zeroes the session key and the sealed master password.
	Close()
}
