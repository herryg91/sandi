// Package vault is the domain of the one encrypted vault: its items, folders, settings and the rules on them.
package vault

import (
	"context"
	"sync"
	"sync/atomic"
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

	ListItems(query string, folder *ID) (Listing, error)
	Item(id ID) (Item, error)
	// Reveal opens the notes of an item, or one field that a credential's kind has, never a file's bytes;
	// the caller zeroes the result.
	Reveal(id ID, field SecretField) ([]byte, error)
	// The operations that save return an outcome with Upgrade set when nothing was written yet and the user must decide.
	AddItem(ctx context.Context, in ItemInput) (SaveOutcome, error)
	UpdateItem(ctx context.Context, id ID, in ItemEdit) (SaveOutcome, error)
	DeleteItem(ctx context.Context, id ID) (SaveOutcome, error)
	Credential(id ID) (Item, Credential, error)
	AddCredential(ctx context.Context, item ID, input CredentialInput) (SaveOutcome, error)
	UpdateCredential(ctx context.Context, id ID, input CredentialInput) (SaveOutcome, error)
	DeleteCredential(ctx context.Context, id ID) (SaveOutcome, error)
	AddFolder(ctx context.Context, name string) (SaveOutcome, error)
	RenameFolder(ctx context.Context, id ID, name string) (SaveOutcome, error)
	DeleteFolder(ctx context.Context, id ID, withItems bool) (SaveOutcome, error)
	MoveItems(ctx context.Context, ids []ID, choice FolderChoice) (SaveOutcome, error)
	PlanMerge(keep ID, ids []ID) (MergePlan, error)
	MergeItems(ctx context.Context, keep ID, ids []ID) (SaveOutcome, error)
	Settings() (Settings, error)
	UpdateSettings(ctx context.Context, s Settings) (SaveOutcome, error)
	// DecideUpgrade answers a format request once; declining writes nothing.
	DecideUpgrade(ctx context.Context, id uint64, approve bool) (SaveOutcome, error)
	// SaveAsCopy answers a storage request once with a new vault at to, or declines it when to is empty.
	SaveAsCopy(ctx context.Context, id uint64, to Location) (SaveOutcome, error)

	// BeginUpload opens a file selection for one credential of a form: editor 0 starts a new form and drops the
	// one before it, slot 0 is a file credential that has chosen nothing yet, and saved is the one it edits, or nil.
	BeginUpload(editor, slot uint64, saved *ID) (UploadRequest, error)
	// CloseSlot drops one file of a form.
	CloseSlot(editor, slot uint64)
	// FinishUpload reads and seals the file at source; when it fails, the slot's last accepted file stays.
	FinishUpload(ctx context.Context, id uint64, source Location) (FileDraft, error)
	// BeginDownload checks the master password again and allows one download; the caller zeroes master.
	BeginDownload(ctx context.Context, credential ID, master []byte) (DownloadRequest, error)
	// FinishDownload uses the request up, whatever happens, and writes one new file: name in folder.
	FinishDownload(ctx context.Context, id uint64, folder Location, name string) error
	// CancelTransfer drops a selection or a download by its request ID; the form's accepted file stays.
	CancelTransfer(id uint64)
	// CloseEditor drops a form's selection and its accepted file.
	CloseEditor(editor uint64)

	// PendingChange names the change a conflict holds, such as "Added GitHub"; empty outside a conflict.
	PendingChange() string
	ReloadTheirs(ctx context.Context) (dropped string, err error)
	KeepMine(ctx context.Context) (SaveOutcome, error)
	SaveCopy(ctx context.Context) (SaveOutcome, error)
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
	// for it. closes counts locks and new sessions: work that finishes after one does not count.
	opening sync.Mutex
	closes  atomic.Uint64
	// saving runs one change at a time. The write runs without mu, so Lock can stop it before it lands.
	saving        sync.Mutex
	revision      uint64
	requestID     uint64
	request       *pendingSave
	retainedEdits bool
	backupID      uint64
	backup        *pendingBackup
	// transferID numbers forms, selections, accepted files and downloads together, so no ID fits two of them.
	transferID uint64
	editor     *fileEditor
	download   *pendingDownload
}

func New(repo IRepositoryVault) IVault {
	return &vault{repo: repo, state: StateNoVault}
}

// pendingSave is one change on its way to the file; as v.request it waits for one decision by the user.
type pendingSave struct {
	UpgradeRequest
	action        saveAction
	op            SaveOperation
	desc          string
	item          ItemSummary
	credential    ID
	consumesFiles bool
	folder        ID
	generation    uint64
	revision      uint64
	// from is the state to go back to when nothing was written.
	from State
}

// fileEditor is an open form with one slot per file credential (research R8).
type fileEditor struct {
	id, generation uint64
	slots          map[uint64]*fileSlot
}

// fileSlot is one file credential of a form: the ID it will be saved with, and its last accepted file.
type fileSlot struct {
	credential ID
	selection  *pendingUpload
	draft      FileDraft
	staged     StagedFile
}

// pendingUpload is a file picker that has not answered yet, or the read of the file it gave.
type pendingUpload struct {
	id       uint64
	revision uint64
	consumed bool
	cancel   context.CancelFunc
}

// pendingDownload is one approved download; cancel stops it, also while it writes.
type pendingDownload struct {
	id         uint64
	credential ID
	generation uint64
	revision   uint64
	consumed   bool
	ctx        context.Context
	cancel     context.CancelFunc
}

type saveAction uint8

const (
	saveChange saveAction = iota
	saveKeepMine
	saveCopy
	saveElsewhere
)
