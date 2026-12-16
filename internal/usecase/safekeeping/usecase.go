// Package safekeeping is the business case of everyday use of saved logins: find, view, copy, add, edit, delete,
// generate, and settle a conflict with another device.
package safekeeping

import (
	"context"
	"time"

	"github.com/herryg91/onepass/internal/domain/preference"
	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/clipboard"
)

type IUsecase interface {
	ListEntries(ctx context.Context, query string) ([]vault.EntrySummary, error)
	// Entry returns what the details view shows; Notes is open and the caller zeroes it.
	Entry(ctx context.Context, id vault.EntryID) (EntryView, error)
	RevealPassword(ctx context.Context, id vault.EntryID) ([]byte, error)
	Copy(ctx context.Context, id vault.EntryID, field CopyField) (ClipboardNotice, error)
	AddEntry(ctx context.Context, in vault.EntryInput) (vault.EntrySummary, error)
	UpdateEntry(ctx context.Context, id vault.EntryID, in vault.EntryInput) error
	DeleteEntry(ctx context.Context, id vault.EntryID) error
	GeneratePassword(ctx context.Context, opt vault.GeneratorSettings) ([]byte, error)
	CopyGenerated(ctx context.Context, password []byte) (ClipboardNotice, error)
	// PendingChange names the change a conflict holds, for the dialog: "Added GitHub" (Story 6).
	PendingChange() string
	// ResolveConflict is valid only while the vault is in the Conflict state (Story 6).
	ResolveConflict(ctx context.Context, choice ConflictChoice) (ConflictResult, error)
}

type EntryView struct {
	Summary     vault.EntrySummary
	HasPassword bool
	Notes       []byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CopyField string

const (
	CopyFieldUsername CopyField = "username"
	CopyFieldPassword CopyField = "password"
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
	// Dropped names the change Reload theirs dropped, such as "Added GitHub".
	Dropped string
	// Copy is the new file Save mine as a copy wrote; it is now open.
	Copy *vault.Location
}

type usecase struct {
	vault vault.IVault
	pref  preference.IPreference
	clip  clipboard.Clipboard
}

func New(v vault.IVault, pref preference.IPreference, clip clipboard.Clipboard) IUsecase {
	return &usecase{vault: v, pref: pref, clip: clip}
}
