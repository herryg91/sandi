// Package safekeeping is the business case of everyday use of saved logins: find, view, copy, add, edit, delete,
// generate, and settle a conflict with another device.
package safekeeping

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/domain/preference"
	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/clipboard"
)

type IUsecase interface {
	ListEntries(ctx context.Context, query string) ([]vault.EntrySummary, error)
	// Entry returns what the details view shows; Notes is open and the caller zeroes it.
	Entry(ctx context.Context, id vault.EntryID) (EntryView, error)
	RevealPassword(ctx context.Context, id vault.EntryID) ([]byte, error)
	RevealText(ctx context.Context, id vault.EntryID) ([]byte, error)
	// CanCopyText reports whether this device can clear a copied secret text safely; without that it is not copied.
	CanCopyText() bool
	Copy(ctx context.Context, id vault.EntryID, field CopyField) (ClipboardNotice, error)
	// The calls that save return an outcome with Upgrade set when nothing was written and the user must decide.
	AddEntry(ctx context.Context, in vault.EntryInput) (vault.SaveOutcome, error)
	UpdateEntry(ctx context.Context, id vault.EntryID, in vault.EntryInput) (vault.SaveOutcome, error)
	DeleteEntry(ctx context.Context, id vault.EntryID) (vault.SaveOutcome, error)
	// DecideUpgrade answers a format request, SaveAsCopy a storage request; each request works once.
	DecideUpgrade(ctx context.Context, id uint64, approve bool) (vault.SaveOutcome, error)
	// SaveAsCopy with an empty location declines; after a copy the new vault is the one to open next time.
	SaveAsCopy(ctx context.Context, id uint64, to vault.Location) (vault.SaveOutcome, error)
	GeneratePassword(ctx context.Context, opt vault.GeneratorSettings) ([]byte, error)
	CopyGenerated(ctx context.Context, password []byte) (ClipboardNotice, error)
	// PendingChange names the change a conflict holds, for the dialog: "Added GitHub" (Story 6).
	PendingChange() string
	// ResolveConflict is valid only while the vault is in the Conflict state (Story 6).
	ResolveConflict(ctx context.Context, choice ConflictChoice) (ConflictResult, error)
}

// EntryView is one entry without its secret; the Can fields say which actions its kind and content allow.
type EntryView struct {
	Summary     vault.EntrySummary
	CanReveal   bool
	CanCopy     bool
	CanDownload bool
	// FileName and FileSize are set for a secret file only.
	FileName  string
	FileSize  int
	Notes     []byte
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CopyField string

const (
	CopyFieldUsername CopyField = "username"
	CopyFieldPassword CopyField = "password"
	CopyFieldText     CopyField = "text"
)

type ClipboardNotice struct {
	What     string
	ClearsAt time.Time
}

type ConflictChoice string

const (
	ConflictReloadTheirs ConflictChoice = "reload_theirs"
	ConflictKeepMine     ConflictChoice = "keep_mine"
	ConflictSaveCopy     ConflictChoice = "save_copy"
)

type ConflictResult struct {
	// With Upgrade set nothing was written, and the vault is still in conflict until the user decides.
	vault.SaveOutcome
	// Dropped names the change Reload theirs dropped, such as "Added GitHub".
	Dropped string
}

type usecase struct {
	vault vault.IVault
	pref  preference.IPreference
	clip  clipboard.Clipboard
}

func New(v vault.IVault, pref preference.IPreference, clip clipboard.Clipboard) IUsecase {
	return &usecase{vault: v, pref: pref, clip: clip}
}
