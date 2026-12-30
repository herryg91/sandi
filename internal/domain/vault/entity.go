package vault

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Location names the vault file: file:// on desktop, content:// on Android (data-model.md Location).
type Location string

type EntryID [16]byte

// Secret is a value sealed by the repository; the domain cannot read it. Nil means empty.
type Secret []byte

type SecretField string

const (
	SecretPassword SecretField = "password"
	SecretNotes    SecretField = "notes"
	SecretText     SecretField = "text"
	SecretFilename SecretField = "filename"
	SecretFile     SecretField = "file"
)

// EntryKind says which body an entry has; the numbers are the tags in the file (spec 003 vault-format.md).
type EntryKind uint8

const (
	KindLogin EntryKind = 1
	KindText  EntryKind = 2
	KindFile  EntryKind = 3
)

// SecretOwner binds a Secret to one field of one entry (research R6).
type SecretOwner struct {
	Entry EntryID
	Field SecretField
}

type State string

const (
	StateNoVault  State = "NoVault"
	StateLocked   State = "Locked"
	StateUnlocked State = "Unlocked"
	StateSaving   State = "Saving"
	StateConflict State = "Conflict"
)

// Open reports whether the entries are in memory: unlocked, also while a change is written or held by a conflict.
func (s State) Open() bool {
	return s == StateUnlocked || s == StateSaving || s == StateConflict
}

// Format is the version of a vault file: the first holds logins only, the second every kind.
type Format uint16

const (
	FormatLogin Format = 1
	FormatTyped Format = 2
)

// Limits from data-model.md Entry and Vault: text in characters, secrets in bytes.
const (
	MaxEntries   = 10000
	MaxTitle     = 200
	MaxURL       = 2048
	MaxUsername  = 200
	MaxPassword  = 1024
	MaxNotes     = 10000
	MaxText      = 65536
	MaxFile      = 262144
	MinGenLength = 8
	MaxGenLength = 128
	MinAutoLock  = time.Minute
	MaxAutoLock  = 60 * time.Minute
	MinClipboard = 10 * time.Second
	MaxClipboard = 30 * time.Second
)

// Vault is everything inside the encrypted file (data-model.md Vault).
type Vault struct {
	Settings Settings
	Entries  []Entry
}

// Entry is one saved login, secret text or secret file (spec 003 data-model.md Entry).
type Entry struct {
	ID        EntryID
	Kind      EntryKind
	Title     string
	Notes     Secret
	CreatedAt time.Time
	UpdatedAt time.Time
	// The body of a login.
	URL      string
	Username string
	Password Secret
	// The body of a secret text.
	Text Secret
	// The body of a secret file.
	FileName Secret
	File     Secret
	// FileSize counts the bytes of File; the file format does not repeat it.
	FileSize int
}

// Summary is what the list, the search and the outcome of a save show of e.
func (e Entry) Summary() EntrySummary {
	return EntrySummary{
		ID: e.ID, Kind: e.Kind, Title: e.Title, URL: e.URL, Username: e.Username,
		HasSecret: e.Kind != KindLogin || len(e.Password) > 0,
	}
}

// BodyMatchesKind reports whether e has a known kind and holds no field of another kind.
func (e Entry) BodyMatchesKind() bool {
	login := e.URL != "" || e.Username != "" || len(e.Password) != 0
	text := len(e.Text) != 0
	file := len(e.FileName) != 0 || len(e.File) != 0
	switch e.Kind {
	case KindLogin:
		return !text && !file
	case KindText:
		return !login && !file
	case KindFile:
		return !login && !text
	}
	return false
}

// EntrySummary is what the list and search see: never a secret.
type EntrySummary struct {
	ID    EntryID
	Kind  EntryKind
	Title string
	// HasSecret is false only for a login without a password; it says whether there is something to copy.
	HasSecret bool
	URL       string
	Username  string
}

// EntryInput is a new or edited entry as the user typed it; the caller zeroes its bytes after the call.
type EntryInput struct {
	Kind  EntryKind
	Title string
	Notes []byte
	// Login only. PasswordChanged false keeps the stored password without revealing it.
	URL, Username   string
	Password        []byte
	PasswordChanged bool
	// Secret text only. Empty on an edit keeps the stored text.
	Text []byte
	// Secret file only: the accepted selection to store; zero on an edit keeps the stored file.
	FileDraft uint64
}

// UploadRequest is an open file selection; Editor stays the same for every selection of one form.
type UploadRequest struct {
	ID, Editor uint64
}

// FileDraft is a file accepted for a form, ready to be saved with it.
type FileDraft struct {
	ID   uint64
	Name string
	Size int
}

// StagedFile is a file read whole and sealed for one entry.
type StagedFile struct {
	Name       string
	Size       int
	SealedName Secret
	SealedFile Secret
}

// DownloadRequest allows one download; Name is empty when the stored name cannot be used for a new file.
type DownloadRequest struct {
	ID   uint64
	Name string
}

// UpgradeReason says which decision a held save needs.
type UpgradeReason string

const (
	// ReasonFormat: the change needs the typed format, which older apps cannot open.
	ReasonFormat UpgradeReason = "format"
	// ReasonStorage: the vault's folder cannot replace it safely, so only a copy elsewhere can be written.
	ReasonStorage UpgradeReason = "storage"
)

// UpgradeRequest is a save that waits for the user; its ID works once.
type UpgradeRequest struct {
	ID       uint64
	Reason   UpgradeReason
	From, To Format
}

// SaveOutcome is what a save did: with Upgrade set nothing was written.
type SaveOutcome struct {
	Entry   EntrySummary
	Upgrade *UpgradeRequest
	// Retained comes with an error: the write failed and the change lives in memory until the vault locks.
	Retained bool
	// Kept is the separate copy of the old vault an upgrade leaves; Moved is set when a copy became the open vault.
	Kept  Location
	Moved Location
}

type GeneratorSettings struct {
	Length                        int
	Upper, Lower, Digits, Symbols bool
}

// Settings live inside the vault (data-model.md Settings).
type Settings struct {
	AutoLock       time.Duration
	ClipboardClear time.Duration
	Generator      GeneratorSettings
}

// DefaultSettings are a new vault's settings.
var DefaultSettings = Settings{
	AutoLock:       5 * time.Minute,
	ClipboardClear: 30 * time.Second,
	Generator:      GeneratorSettings{Length: 20, Upper: true, Lower: true, Digits: true, Symbols: true},
}

// validate checks spec 003 data-model.md: the limits, and that in fills only the fields of its kind.
func (in EntryInput) validate() error {
	login := in.URL != "" || in.Username != "" || len(in.Password) != 0 || in.PasswordChanged
	text := len(in.Text) != 0
	file := in.FileDraft != 0
	switch {
	case in.Kind == KindLogin && !text && !file:
	case in.Kind == KindText && !login && !file:
	case in.Kind == KindFile && !login && !text:
	default:
		return apperror.New(apperror.EntryKindInvalid, "")
	}
	if strings.TrimSpace(in.Title) == "" {
		return apperror.New(apperror.EntryTitleRequired, "")
	}
	for _, f := range []struct {
		name string
		n    int
		max  int
	}{
		{"Title", utf8.RuneCountInString(strings.TrimSpace(in.Title)), MaxTitle},
		{"URL", utf8.RuneCountInString(in.URL), MaxURL},
		{"Username", utf8.RuneCountInString(in.Username), MaxUsername},
		{"Password", len(in.Password), MaxPassword},
		{"Notes", len(in.Notes), MaxNotes},
	} {
		if f.n > f.max {
			return apperror.New(apperror.EntryFieldTooLong, f.name+" can be at most "+strconv.Itoa(f.max)+" characters")
		}
	}
	if len(in.Text) > MaxText {
		return apperror.New(apperror.EntrySecretTooLarge, "Secret text can be at most 64 KB")
	}
	// The file format holds these as UTF-8: a vault with other bytes in them would not open again.
	if !utf8.ValidString(in.Title) || !utf8.ValidString(in.URL) || !utf8.ValidString(in.Username) || !utf8.Valid(in.Notes) || !utf8.Valid(in.Text) {
		return apperror.New(apperror.EntryKindInvalid, "Only text can be saved here")
	}
	return nil
}

// validate checks data-model.md Settings.AutoLock, Settings.ClipboardClear and Settings.Generator.
func (s Settings) validate() error {
	switch {
	case s.AutoLock < MinAutoLock || s.AutoLock > MaxAutoLock || s.AutoLock%time.Minute != 0:
		return apperror.New(apperror.SettingsOutOfRange, "Auto-lock must be between 1 and 60 minutes")
	case s.ClipboardClear < MinClipboard || s.ClipboardClear > MaxClipboard || s.ClipboardClear%time.Second != 0:
		return apperror.New(apperror.SettingsOutOfRange, "Clipboard clear time must be between 10 and 30 seconds")
	case s.Generator.Length < MinGenLength || s.Generator.Length > MaxGenLength:
		return apperror.New(apperror.SettingsOutOfRange, "Password length must be between 8 and 128")
	case !s.Generator.Upper && !s.Generator.Lower && !s.Generator.Digits && !s.Generator.Symbols:
		return apperror.New(apperror.GeneratorNoCharset, "")
	}
	return nil
}
