package vault

import (
	"bytes"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Location names the vault file: file:// on desktop, content:// on Android (data-model.md Location).
type Location string

// DefaultHomeChild is the single directory for newly created Mac vaults.
const DefaultHomeChild = ".sandi"

type ID [16]byte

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

// CredentialKind is the body tag in the vault format.
type CredentialKind uint8

const (
	KindLogin CredentialKind = 1
	KindText  CredentialKind = 2
	KindFile  CredentialKind = 3
)

// SecretOwner binds notes to their item and other secrets to their credential.
type SecretOwner struct {
	ID    ID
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

// Open reports whether the items are in memory: unlocked, also while a change is written or held by a conflict.
func (s State) Open() bool {
	return s == StateUnlocked || s == StateSaving || s == StateConflict
}

// Format is the version of a vault file: logins only, then every kind, then items with credentials and folders.
type Format uint16

const (
	FormatLogin Format = 1
	FormatTyped Format = 2
	FormatItems Format = 3
)

// Limits from data-model.md Item, Credential, Folder and Vault: text in characters, secrets in bytes.
const (
	MaxItems          = 10000
	MaxFolders        = 100
	MaxFolderName     = 50
	MaxCredentials    = 20
	MaxCredentialName = 200
	MaxTitle          = 200
	MaxURL            = 2048
	MaxUsername       = 200
	MaxPassword       = 1024
	MaxNotes          = 10000
	MaxText           = 65536
	MaxFile           = 262144
	MinGenLength      = 8
	MaxGenLength      = 128
	MinAutoLock       = time.Minute
	MaxAutoLock       = 60 * time.Minute
	MinClipboard      = 10 * time.Second
	MaxClipboard      = 30 * time.Second
)

type Vault struct {
	Settings Settings
	Folders  []Folder
	Items    []Item
}

// The two choices of the folder list that are not folders, so no folder may use their names.
const (
	AllItems = "All items"
	NoFolder = "No folder"
)

type Folder struct {
	ID   ID
	Name string
}

// FolderChoice is an existing folder, a new one by its name, or neither for No folder.
type FolderChoice struct {
	ID   ID
	Name string
}

type Item struct {
	ID                   ID
	Folder               ID
	Title                string
	URL                  string
	Notes                Secret
	CreatedAt, UpdatedAt time.Time
	Credentials          []Credential
}

type Credential struct {
	ID       ID
	Kind     CredentialKind
	Name     string
	Username string
	Password Secret
	Text     Secret
	FileName Secret
	File     Secret
	FileSize int
	Short    bool
}

// BodyMatchesKind reports whether only the fields of the credential's kind are filled.
func (c Credential) BodyMatchesKind() bool {
	login := c.Username != "" || len(c.Password) != 0
	text := len(c.Text) != 0
	file := len(c.FileName) != 0 || len(c.File) != 0
	switch c.Kind {
	case KindLogin:
		return !text && !file
	case KindText:
		return !login && !file
	case KindFile:
		return !login && !text
	}
	return false
}

func DefaultCredentialName(kind CredentialKind) string {
	switch kind {
	case KindLogin:
		return "User password"
	case KindText:
		return "Secret"
	case KindFile:
		return "File"
	}
	return ""
}

// ShortText reports whether a text may be copied like a password where the clipboard is not guarded (research R9).
func ShortText(plain []byte) bool {
	return len(plain) > 0 && len(plain) <= MaxPassword && !bytes.ContainsAny(plain, "\r\n")
}

// Summary holds no secret and no username.
func (c Credential) Summary() CredentialSummary {
	name := c.Name
	if name == "" {
		name = DefaultCredentialName(c.Kind)
	}
	return CredentialSummary{
		ID: c.ID, Kind: c.Kind, Name: name,
		HasSecret: c.Kind != KindLogin || len(c.Password) > 0,
		Short:     c.Short,
	}
}

func (item Item) Summary() ItemSummary {
	out := ItemSummary{ID: item.ID, Title: item.Title, URL: item.URL, Folder: item.Folder}
	out.Credentials = make([]CredentialSummary, len(item.Credentials))
	for i, c := range item.Credentials {
		out.Credentials[i] = c.Summary()
	}
	return out
}

type FolderSummary struct {
	ID    ID
	Name  string
	Count int
}

// Listing is one answer for the list, so its rows and counts always agree; Elsewhere counts matches outside the open folder.
type Listing struct {
	Rows                              []ItemSummary
	Folders                           []FolderSummary
	AllCount, UnfiledCount, Elsewhere int
}

type ItemSummary struct {
	ID          ID
	Title, URL  string
	Folder      ID
	Credentials []CredentialSummary
	Open        bool
}

type CredentialSummary struct {
	ID               ID
	Kind             CredentialKind
	Name             string
	HasSecret, Short bool
}

type ItemView struct {
	Summary              ItemSummary
	Notes                []byte
	CreatedAt, UpdatedAt time.Time
}

type CredentialView struct {
	ItemView
	Credential                      CredentialSummary
	Username, FileName              string
	FileSize                        int
	CanReveal, CanCopy, CanDownload bool
}

type ItemInput struct {
	Title, URL  string
	Notes       []byte
	Folder      FolderChoice
	Credentials []CredentialInput
}

// ItemEdit changes an item and either its only credential or the order of all of them.
type ItemEdit struct {
	Title, URL string
	URLChanged bool // without it the stored URL stays, whatever URL says
	Notes      []byte
	Folder     FolderChoice
	Credential *CredentialInput
	Order      []ID
}

type CredentialInput struct {
	Kind            CredentialKind
	Name, Username  string
	Password        []byte
	PasswordChanged bool // an empty password without it keeps the stored one
	Text            []byte
	FileDraft       uint64
}

// UploadRequest is an open file selection; Editor stays the same for every selection of one form.
type UploadRequest struct {
	ID, Editor, Slot uint64
}

// FileDraft is a file accepted for a form, ready to be saved with it.
type FileDraft struct {
	ID   uint64
	Name string
	Size int
}

// StagedFile is a file read whole and sealed for one credential.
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
	// ReasonFormat: the change needs the current format, which older apps cannot open.
	ReasonFormat UpgradeReason = "format"
	// ReasonStorage: the vault's folder cannot replace it safely, so only a copy elsewhere can be written.
	ReasonStorage UpgradeReason = "storage"
)

// RemovedURL is a text that the upgrade takes out of the URL field of the item with that title.
type RemovedURL struct {
	Title, Text string
}

type UpgradeRequest struct {
	ID          uint64
	Reason      UpgradeReason
	From, To    Format
	KeepsCopy   bool
	RemovedURLs []RemovedURL
}

// SaveOutcome is what a save did: with Upgrade set nothing was written.
type SaveOutcome struct {
	Folder     ID
	Credential ID
	Item       ItemSummary
	Upgrade    *UpgradeRequest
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

// NormalizeURL is the rule of research R5: a web address, or with upgrade also an address that only lacks its scheme.
func NormalizeURL(text string, upgrade bool) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", nil
	}
	invalid := apperror.New(apperror.ItemURLInvalid, "")
	address, lower := text, strings.ToLower(text)
	bare := !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://")
	switch {
	case !bare:
		address = text[strings.Index(text, "//")+2:]
	case upgrade:
		text = "https://" + text
	default:
		return "", invalid
	}
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > MaxURL ||
		strings.ContainsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return "", invalid
	}
	// Only the host is checked: a path or query may hold what net/url refuses, such as a lone percent sign.
	authority := address
	if i := strings.IndexAny(address, "/?#"); i >= 0 {
		authority = address[:i]
	}
	user := strings.LastIndex(authority, "@")
	u, err := url.Parse("https://" + authority[user+1:])
	if err != nil || u.Hostname() == "" {
		return "", invalid
	}
	if bare {
		_, notIP := netip.ParseAddr(u.Hostname())
		named := strings.Contains(u.Hostname(), ".") || strings.EqualFold(u.Hostname(), "localhost")
		if user >= 0 || strings.HasSuffix(authority, ":") || notIP != nil && !named {
			return "", invalid
		}
	}
	return text, nil
}

// CleanURLs returns a copy with every URL as the upgrade writes it, and the texts that are not web addresses.
func (v Vault) CleanURLs() (Vault, []RemovedURL) {
	var removed []RemovedURL
	v.Items = slices.Clone(v.Items)
	for i, item := range v.Items {
		clean, err := NormalizeURL(item.URL, true)
		if err != nil {
			removed = append(removed, RemovedURL{Title: item.Title, Text: item.URL})
		}
		v.Items[i].URL = clean
	}
	return v, removed
}

// NormalizeFolderName trims a name and checks data-model.md Folder.Name against the names in use.
func NormalizeFolderName(name string, used []string) (string, error) {
	name = strings.TrimSpace(name)
	same := func(other string) bool { return strings.EqualFold(other, name) }
	switch {
	case name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > MaxFolderName:
		return "", apperror.New(apperror.FolderNameInvalid, "")
	case slices.ContainsFunc([]string{AllItems, NoFolder}, same):
		return "", apperror.New(apperror.FolderNameReserved, "")
	case slices.ContainsFunc(used, same):
		return "", apperror.New(apperror.FolderExists, "")
	}
	return name, nil
}

func validateItemFields(title string, notes []byte) error {
	if strings.TrimSpace(title) == "" {
		return apperror.New(apperror.ItemTitleRequired, "")
	}
	if utf8.RuneCountInString(strings.TrimSpace(title)) > MaxTitle {
		return apperror.New(apperror.ItemFieldTooLong, "Title can be at most "+strconv.Itoa(MaxTitle)+" characters")
	}
	if len(notes) > MaxNotes {
		return apperror.New(apperror.ItemFieldTooLong, "Notes can be at most "+strconv.Itoa(MaxNotes)+" bytes")
	}
	if !utf8.ValidString(title) || !utf8.Valid(notes) {
		return apperror.New(apperror.ItemKindInvalid, "Only text can be saved here")
	}
	return nil
}

func (in CredentialInput) validate() error {
	login := in.Username != "" || len(in.Password) != 0 || in.PasswordChanged
	text, file := len(in.Text) > 0, in.FileDraft != 0
	switch {
	case in.Kind == KindLogin && !text && !file:
	case in.Kind == KindText && !login && !file:
	case in.Kind == KindFile && !login && !text:
	default:
		return apperror.New(apperror.ItemKindInvalid, "")
	}
	name := strings.TrimSpace(in.Name)
	switch {
	case name == "":
		return apperror.New(apperror.CredentialNameRequired, "")
	case utf8.RuneCountInString(name) > MaxCredentialName:
		return apperror.New(apperror.ItemFieldTooLong, "Name can be at most "+strconv.Itoa(MaxCredentialName)+" characters")
	case utf8.RuneCountInString(in.Username) > MaxUsername:
		return apperror.New(apperror.ItemFieldTooLong, "Username can be at most "+strconv.Itoa(MaxUsername)+" characters")
	case len(in.Password) > MaxPassword:
		return apperror.New(apperror.ItemFieldTooLong, "Password can be at most "+strconv.Itoa(MaxPassword)+" bytes")
	case len(in.Text) > MaxText:
		return apperror.New(apperror.ItemSecretTooLarge, "Secret text can be at most 64 KB")
	case !utf8.ValidString(name) || !utf8.ValidString(in.Username) || !utf8.Valid(in.Text):
		return apperror.New(apperror.ItemKindInvalid, "Only text can be saved here")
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
