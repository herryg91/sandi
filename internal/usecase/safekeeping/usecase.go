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
	ListItems(ctx context.Context, query string, folder *vault.ID) (vault.Listing, error)
	// Item returns what the details view shows; Notes is open and the caller zeroes it.
	Item(ctx context.Context, id vault.ID) (vault.ItemView, error)
	Credential(ctx context.Context, id vault.ID) (vault.CredentialView, error)
	AddCredential(ctx context.Context, item vault.ID, input vault.CredentialInput) (vault.SaveOutcome, error)
	UpdateCredential(ctx context.Context, id vault.ID, input vault.CredentialInput) (vault.SaveOutcome, error)
	DeleteCredential(ctx context.Context, id vault.ID) (vault.SaveOutcome, error)
	RevealPassword(ctx context.Context, id vault.ID) ([]byte, error)
	RevealText(ctx context.Context, id vault.ID) ([]byte, error)
	CanCopy(credential vault.CredentialSummary) bool
	Copy(ctx context.Context, id vault.ID, field CopyField) (ClipboardNotice, error)
	// The calls that save return an outcome with Upgrade set when nothing was written and the user must decide.
	AddItem(ctx context.Context, in vault.ItemInput) (vault.SaveOutcome, error)
	UpdateItem(ctx context.Context, id vault.ID, in vault.ItemEdit) (vault.SaveOutcome, error)
	DeleteItem(ctx context.Context, id vault.ID) (vault.SaveOutcome, error)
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
