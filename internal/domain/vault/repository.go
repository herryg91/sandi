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
	// CheckSave plans a save without writing: the formats, the file it replaces, and whether v fits and the
	// storage is safe. over looks at the file on disk now, for "Keep mine". A VAULT_UNSAFE_STORAGE error
	// comes with a filled check, for a copy elsewhere.
	CheckSave(ctx context.Context, v Vault, over bool) (SaveCheck, error)
	// Save replaces the file op.Check saw; VAULT_CHANGED_ON_DISK if it is another one now (research R9).
	// An upgrade first writes a copy of the old file that no later save touches, and returns its location.
	Save(ctx context.Context, op SaveOperation) (kept Location, err error)
	// SaveCopy writes a conflict copy next to the vault, and the copy becomes the session's file.
	SaveCopy(ctx context.Context, op SaveOperation) (Location, error)
	// SaveAsCopy writes a new vault at to, never over a file, and it becomes the session's file.
	SaveAsCopy(ctx context.Context, op SaveOperation, to Location) error
	Reload(ctx context.Context) (Vault, error)
	Seal(owner SecretOwner, plain []byte) (Secret, error)
	// Reveal fails if s was sealed for another owner; the caller zeroes the result.
	Reveal(owner SecretOwner, s Secret) ([]byte, error)
	NewID() (ID, error)
	// StageFile reads the file at source, at most MaxFile bytes, and seals its name and bytes for a credential.
	StageFile(ctx context.Context, credential ID, source Location) (StagedFile, error)
	// VerifyMaster fails with DOWNLOAD_PASSWORD_INVALID unless master is the session's master password.
	VerifyMaster(master []byte) error
	// SuggestName returns a stored file name that a new file can have as it is, or "".
	SuggestName(credential Credential) (string, error)
	// Download writes one new file and never replaces one. context.Canceled means that no file is left.
	Download(ctx context.Context, op DownloadOperation) error
	// Close zeroes the session key and the sealed master password.
	Close()
}

// SaveCheck is what CheckSave found: the file a save would replace and the formats before and after.
type SaveCheck struct {
	Session, Source, Target Format
	Fingerprint             [32]byte
	// Missing means there is no file to replace.
	Missing bool
}

// DownloadOperation is one download; Authorize is asked before the file is made and before each part of it is written.
type DownloadOperation struct {
	Credential Credential
	Folder     Location
	Name       string
	Authorize  func() bool
}

// SaveOperation is one checked write; Authorize is asked right before the file is written.
type SaveOperation struct {
	Vault     Vault
	Check     SaveCheck
	Authorize func() bool
	// Known means the user knows that the file changed since Check, which a copy elsewhere may ignore.
	Known bool
}
