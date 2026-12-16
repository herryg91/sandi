package vault

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/herryg91/onepass/internal/pkg/apperror"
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

// Limits from data-model.md Entry and Vault: text in characters, secrets in bytes.
const (
	MaxEntries   = 10000
	MaxTitle     = 200
	MaxURL       = 2048
	MaxUsername  = 200
	MaxPassword  = 1024
	MaxNotes     = 10000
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

// Entry is one saved login (data-model.md Entry).
type Entry struct {
	ID        EntryID
	Title     string
	URL       string
	Username  string
	Password  Secret
	Notes     Secret
	CreatedAt time.Time
	UpdatedAt time.Time
}

// EntrySummary is what the list and search see: never a secret.
type EntrySummary struct {
	ID       EntryID
	Title    string
	URL      string
	Username string
}

// EntryInput is a new or edited entry as the user typed it.
type EntryInput struct {
	Title, URL, Username string
	Password             []byte
	// PasswordChanged false keeps the stored password without revealing it.
	PasswordChanged bool
	Notes           []byte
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

// validate checks data-model.md Entry.Title, Entry.URL, Entry.Username, Entry.Password and Entry.Notes.
func (in EntryInput) validate() error {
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
