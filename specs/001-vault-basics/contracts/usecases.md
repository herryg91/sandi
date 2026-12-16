# Contract: Layer Interfaces

**Plan**: [../plan.md](../plan.md) · **Diagram**: [../diagrams/architecture.html](../diagrams/architecture.html)

These are the interfaces between layers (Principle VIII):

- `ui` calls a **usecase**;
- a usecase calls a **domain**;
- a domain calls its **repository**.

Every UI action calls exactly one usecase method. Signatures are a contract, not final code:
names may change in implementation if this file changes with them.

Secrets travel as `[]byte`. A function that **returns** one passes ownership to the caller, who
zeroes it (`clear(b)`) after use. A function that **takes** one does not keep it, and zeroes
nothing the caller owns.

## Business cases

| Case | Business case | Domains | pkg | Way in (screens) |
|---|---|---|---|---|
| `access` | getting into a vault and out of it: create, open, unlock, lock, auto-lock | vault, preference | clipboard, syslock, strength | Welcome, Create, Unlock, Lock button, timers, system events |
| `safekeeping` | everyday use of saved logins: find, view, copy, add, edit, delete, generate, settle a conflict | vault, preference (Save mine as a copy becomes the last vault) | clipboard, passgen | Entry list, Entry details, Entry form + generator, Changed-elsewhere dialog |
| `setting` | shaping how the vault behaves | vault | — | Settings |

No usecase is named after a domain, and usecases never call each other.
`internal/usecase/cases_test.go` enforces the first rule.

## `access.IUsecase`

```go
type IUsecase interface {
	// What the first screen shows: the last vault if any (Story 2 #2), else Welcome.
	Start(ctx context.Context) (StartView, error)
	// Live strength meter while the user types the new master password.
	MasterPasswordStrength(master []byte) strength.Result
	// Story 1 #1–#4. Leaves the new vault unlocked and remembers it as the last vault.
	CreateVault(ctx context.Context, in CreateVaultInput) error
	// Story 2 #1, #5: checks the header only (no KDF), then shows the unlock screen.
	OpenVault(ctx context.Context, loc vault.Location) (LockView, error)
	// Story 2 #3, #4.
	Unlock(ctx context.Context, master []byte) error
	// Story 5 #1, and every automatic lock. Clears the clipboard.
	Lock(ctx context.Context, reason LockReason) error
	// Activity that is not a usecase call (key events) postpones the idle lock.
	KeepAlive()
	// Called every second by the UI ticker; locks on idle, sleep or screen lock (research R11).
	CheckIdle(ctx context.Context, ev syslock.Event) (locked bool, err error)
	// The time left before the idle lock, for the countdown on the Lock button; 0 when locked.
	LockIn() time.Duration
	// Android only (Story 5 #3).
	Background(ctx context.Context)
	Foreground(ctx context.Context) (locked bool, err error)
}

type CreateVaultInput struct {
	Location     vault.Location
	Master       []byte
	Confirm      []byte
	Acknowledged bool
}
type StartView struct {
	LastVault *vault.Location
	Name      string // the file's name, for the unlock screen
	Missing   bool   // "Vault file not found"
}
type LockView struct{ Location vault.Location; Name string }
type LockReason string // LockReasonUser, LockReasonIdle, LockReasonSleep, LockReasonScreen, LockReasonBackground, LockReasonQuit
```

## `safekeeping.IUsecase`

```go
type IUsecase interface {
	ListEntries(ctx context.Context, query string) ([]vault.EntrySummary, error) // FR-013
	// Fields shown in details; Notes is returned open, and the caller zeroes it.
	Entry(ctx context.Context, id vault.EntryID) (EntryView, error)
	RevealPassword(ctx context.Context, id vault.EntryID) ([]byte, error)            // FR-011
	Copy(ctx context.Context, id vault.EntryID, field CopyField) (ClipboardNotice, error) // FR-014, FR-015
	AddEntry(ctx context.Context, in EntryInput) (vault.EntrySummary, error)         // FR-009, FR-012
	UpdateEntry(ctx context.Context, id vault.EntryID, in EntryInput) error          // FR-010
	DeleteEntry(ctx context.Context, id vault.EntryID) error                         // FR-010
	GeneratePassword(ctx context.Context, opt vault.GeneratorSettings) ([]byte, error) // FR-017, FR-018
	CopyGenerated(ctx context.Context, password []byte) (ClipboardNotice, error)     // FR-019
	// Story 6. PendingChange names the change the conflict holds ("Added GitHub") for the dialog;
	// ResolveConflict is only valid while the vault is in the Conflict state.
	PendingChange() string
	ResolveConflict(ctx context.Context, choice ConflictChoice) (ConflictResult, error)
}

type EntryInput struct {
	Title, URL, Username string
	Password             []byte
	PasswordChanged      bool // false: keep the stored password without revealing it
	Notes                []byte
}
type EntryView struct {
	Summary     vault.EntrySummary
	HasPassword bool
	Notes       []byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
type CopyField string        // CopyFieldUsername, CopyFieldPassword
type ClipboardNotice struct{ What string; ClearsAt time.Time }
type ConflictChoice string   // ConflictReloadTheirs, ConflictKeepMine, ConflictSaveCopy
type ConflictResult struct {
	Dropped string             // Reload theirs: which change was dropped, e.g. "Added GitHub"
	Copy    *vault.Location    // Save mine as a copy: the new file, now open
}
```

Any save that finds the file changed returns `VAULT_CHANGED_ON_DISK`. The UI then shows the
conflict dialog and calls `ResolveConflict` with the user's choice.

## `setting.IUsecase`

```go
type IUsecase interface {
	Settings(ctx context.Context) (vault.Settings, error)
	UpdateSettings(ctx context.Context, s vault.Settings) error // FR-025; saves at once
}
```

## Domain `vault.IVault`

The domain holds the unlocked vault in memory and its rules. It does no I/O itself: it calls
`IRepositoryVault`.

```go
type IVault interface {
	Create(ctx context.Context, loc Location, master, confirm []byte, acknowledged bool) error
	Inspect(ctx context.Context, loc Location) (name string, err error) // header only: is it a OnePass vault we can read?
	Open(ctx context.Context, loc Location, master []byte) error
	Location() Location // the vault last inspected, opened or created
	Lock()
	State() State // NoVault, Locked, Unlocked, Saving, Conflict
	LastActive() time.Time
	Touch()

	Summaries(query string) ([]EntrySummary, error)
	Entry(id EntryID) (Entry, error)
	Reveal(id EntryID, field SecretField) ([]byte, error) // SecretField: Password or Notes
	AddEntry(ctx context.Context, in EntryInput) (EntrySummary, error)
	UpdateEntry(ctx context.Context, id EntryID, in EntryInput) error
	DeleteEntry(ctx context.Context, id EntryID) error
	Settings() (Settings, error)
	UpdateSettings(ctx context.Context, s Settings) error

	PendingChange() string // empty outside a conflict
	ReloadTheirs(ctx context.Context) (dropped string, err error)
	KeepMine(ctx context.Context) error
	SaveCopy(ctx context.Context) (Location, error)
}
```

## Repository `vault.IRepositoryVault`

This is the encrypted file. It holds the per-session state: the location, the sealed master
password, the session key and the file fingerprint.

```go
type IRepositoryVault interface {
	Inspect(ctx context.Context, loc Location) (name string, err error)
	Create(ctx context.Context, loc Location, master []byte, v Vault) error
	Open(ctx context.Context, loc Location, master []byte) (Vault, error)
	Save(ctx context.Context, v Vault) error          // VAULT_CHANGED_ON_DISK if the fingerprint differs (research R9)
	SaveOver(ctx context.Context, v Vault) error      // Keep mine: theirs becomes .bak
	SaveCopy(ctx context.Context, v Vault) (Location, error)
	Reload(ctx context.Context) (Vault, error)
	Seal(owner SecretOwner, plain []byte) (Secret, error) // owner = entry ID + field (research R6)
	NewEntryID() (EntryID, error)                         // the domain may not import crypto/rand
	Reveal(owner SecretOwner, s Secret) ([]byte, error) // fails if s was sealed for another owner
	Close()                                           // zero the session key and the sealed master password
}
```

## Domain `preference.IPreference` and its repository

```go
type IPreference interface {
	LastVault() (string, bool)
	SetLastVault(loc string) error
}
type IRepositoryPreference interface {
	Get(key string) (string, bool)
	Set(key, value string) error
}
```

As built, `preference` keeps the location as a plain string and never imports `vault`; the
usecases convert with `vault.Location(s)`. Two domains therefore never import each other.

## `internal/pkg` capability interfaces

| Package | Interface | Implementations |
|---|---|---|
| `clipboard` | `Clipboard{ Copy(value []byte, clearAfter time.Duration) (time.Time, error); Clear() }` | desktop (Fyne), android (JNI, sensitive clip) |
| `filestore` | `Store{ Read, WriteAtomic, WriteNew, Exists, Sibling }` | desktop (`os`), android (`saf`) |
| `syslock` | `Watcher{ Poll() Event }` | darwin, windows, linux, android (no-op) |
| `passgen` | `Generate(opt Options) ([]byte, error)` | — |
| `strength` | `Estimate(pw []byte) Result` | — |
| `cryptobox` | `Seal(payload, master) ([]byte, error)` (builds the header itself) / `ReadHeader(file) (Header, error)` (every reader rule, before the KDF) / `Open(file, master, dst) ([]byte, error)` (decrypts into the caller's locked buffer) | — |
| `memseal` | `New() (*Box, error); (*Box).Seal(plain, owner []byte) ([]byte, error) / Open(sealed, owner []byte) ([]byte, error) / Use(sealed, owner []byte, fn func([]byte) error) error / Destroy()`; `WithLocked(n, fn)`, `WipeAEAD(aead)`, `Overhead`; locked pages (R21) | — |
| `hardening` | `Apply() error` | linux, android, darwin, windows (R21) |
| `apperror` | `New(code, msg) *Error` | — |
| `netguard` | `Install()` | — |
| `androidx` | `SecureWindow() error` | android only |

Usecases and domains depend on these through interfaces. `main.go` wires the concrete
packages.

## Strings made from secrets (named, as the constitution requires)

Fyne's widgets and the desktop clipboard take `string`, so these are the **only** places a secret
becomes a `string`. Each one is created as late as possible and dropped right after.

| # | Where | Why |
|---|---|---|
| S1 | `ui` master password `widget.Entry.Text` (Create, Unlock) | Fyne's `Entry` stores text as a string. The UI converts it to `[]byte`, calls the usecase, then sets the text to `""` |
| S2 | `ui` revealed password in Entry details | the label needs a string. Shown only while revealed; set to the mask on hide, leave or lock |
| S3 | `ui` password field in the Entry form | the same as S1; cleared on save, cancel or lock |
| S4 | `ui` generated password display | the same as S2 |
| S5 | `ui` notes in Entry details and the form | the label and the entry need a string |
| S6 | `pkg/clipboard` desktop `SetContent(string)` and the `Content()` compare | Fyne's clipboard API is string-only. On Android, JNI passes the bytes as a Java string |
