// Package vault is the domain of the one encrypted vault: its entries, settings and the rules on them.
package vault

import (
	"context"
	"sync"
	"time"
)

// IVault holds the unlocked vault in memory; it does no I/O itself (contracts/usecases.md).
type IVault interface {
	Create(ctx context.Context, loc Location, master, confirm []byte, acknowledged bool) error
	// Inspect checks the header only and returns the file's display name.
	Inspect(ctx context.Context, loc Location) (name string, err error)
	Open(ctx context.Context, loc Location, master []byte) error
	Lock()
	State() State
	Location() Location
	LastActive() time.Time
	Touch()
	BeginBackup(ctx context.Context, draftChanged, share bool) (BackupRequest, error)
	FinishBackup(ctx context.Context, id uint64, folder Location) (Location, error)
	CancelBackup(id uint64)

	Summaries(query string) ([]EntrySummary, error)
	Entry(id EntryID) (Entry, error)
	// Reveal opens one field; the caller zeroes the result.
	Reveal(id EntryID, field SecretField) ([]byte, error)
	AddEntry(ctx context.Context, in EntryInput) (EntrySummary, error)
	UpdateEntry(ctx context.Context, id EntryID, in EntryInput) error
	DeleteEntry(ctx context.Context, id EntryID) error
	Settings() (Settings, error)
	UpdateSettings(ctx context.Context, s Settings) error

	// PendingChange names the change a conflict holds, such as "Added GitHub"; empty outside a conflict.
	PendingChange() string
	ReloadTheirs(ctx context.Context) (dropped string, err error)
	KeepMine(ctx context.Context) error
	SaveCopy(ctx context.Context) (Location, error)
}

type vault struct {
	mu         sync.Mutex
	repo       IRepositoryVault
	state      State
	loc        Location
	data       Vault
	lastActive time.Time
	// The change a save could not write because the file changed on disk, and its description.
	pending     Vault
	pendingDesc string
	// opening runs one Open or Create at a time. Their key derivation takes about a second and
	// runs without mu, so State, which the UI reads every second on its main thread, never waits
	// for it. closes counts locks and new locations: an Open that finishes after one does not unlock.
	opening       sync.Mutex
	closes        uint64
	revision      uint64
	retainedEdits bool
	backupID      uint64
	backup        *pendingBackup
}

func New(repo IRepositoryVault) IVault {
	return &vault{repo: repo, state: StateNoVault}
}
