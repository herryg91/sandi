# Sandi conventions

How the Go code in this repository is written. The constitution (Principles VIII and IX) sets the
rules; this file spells out the details. Changing a detail here is an edit to this file, not a
constitution amendment, as long as the principles hold.

These conventions follow the shape of the owner's reservin backend, adapted for a GUI app with no
database: `ui` replaces `api`, the repository is an encrypted file, and shared infrastructure is
in `internal/pkg`.

## Layers

```text
main.go                 wiring only: netguard → hardening → repositories → domains → usecases → ui.Run
version.go              the app's version, read from the embedded FyneApp.toml
internal/ui/            one file per screen: read input → one usecase call → render the result
internal/usecase/<case> one business case per package, one flow per method
internal/domain/<name>  business rules of one domain, behind an I<Name> interface; pure, no I/O
  repository/<x>_repository/   storage of that domain's data: the encrypted vault file, or the
                               device preferences
internal/pkg/<name>     infrastructure with no Sandi business knowledge
scripts/<name>/         developer tools, `go run ./scripts/<name>`
tests/                  UI integration tests (Fyne test driver, vaults in t.TempDir())
testdata/               the format fixtures
```

- Dependencies point inward: `ui` → `usecase` → `domain` → `repository`. A domain defines its
  repository interface; the repository package imports the domain, never the reverse.
- `ui` calls usecases only. It may import a domain package **for its types** (the usecase
  contracts return `vault.ItemSummary`, `vault.Location`, `vault.Settings`), never a repository
  and never `internal/pkg` except `apperror` and the platform packages that hold no secrets:
  `syslock`, and in `platform_android.go` also `saf` and `androidx` (`helpers.go` uses
  `saf.Readable` to show a location). It never holds an `IVault`: only `main.go` builds one.
- Usecases and domains use `internal/pkg` through interfaces, so tests replace them with fakes.
- Two domains never import each other. `preference` stores the last vault's location as a plain
  string; the `access` usecase turns it into a `vault.Location`.
- Usecases never call other usecases.
- `.golangci.yml` (depguard, forbidigo) enforces these rules; `make lint` fails on a violation.

## Usecases are business cases

A domain is one business **thing**; a usecase is one business **case**. A usecase is never named
after a domain. `internal/usecase/cases_test.go` fails when a usecase folder has a domain's name,
or is missing from the map below.

**Usecase map** (`cases_test.go` reads the first column):

| Case | Business case | Way in (screens) | Domains |
|---|---|---|---|
| `access` | getting into a vault and out of it: create, open, unlock, lock, auto-lock | Welcome, Create, Unlock, the lock button, timers, system events | vault, preference |
| `safekeeping` | everyday use of saved items and their credentials: find, view, copy, add, edit, delete, generate, agree to a format upgrade, settle a conflict | Item list, Item details, Item form + generator, Upgrade and Changed-elsewhere dialogs | vault, preference |
| `transfer` | bringing a file into a secret file, and taking a plaintext copy of it out again | Item form, Item details + Download dialog | vault |
| `tidy` | creating and managing folders, moving and merging items | Folder picker, selection bar and merge preview | vault |
| `backup` | keeping or sharing a saved encrypted copy | Settings | vault |
| `setting` | shaping how the vault behaves | Settings | vault |

## No nested private calls (Principle IX)

- A public method writes its logic in its own body, top to bottom.
- It may call another layer's interface, `internal/pkg` or a library, and **at most one level**
  of a private helper that several methods reuse, kept in `helpers.go`. That helper calls no
  other private helper.
- A private function used by one method only is written inline.
- No function that only wraps one call or one assignment: no forwarders, trivial getters or
  setters, closure helpers, or injected `now func()`. Call `time.Now().UTC()` inline.
- A callback handed to a library (a Fyne button's `OnTapped`, `time.AfterFunc`, `fyne.Do`) is not a
  closure helper: it is written inline where the widget or timer is made. To reuse one, call the
  widget's own callback (`unlock.OnTapped = func() { pw.OnSubmitted(pw.Text) }`), never a local `func` variable.
- In `internal/ui`, each screen is an exported method of `App` (`Main`, `Details`, …). Moving
  between screens calls another exported method, so screens never form a private call chain.
- In `internal/ui`, build screens from the UI kit, not from Fyne's widgets: `NewButton(text,
  style, tapped)`, `NewChip`, `NewAcknowledge`, `NewText`, `NewEntry` or `NewPasswordEntry` inside
  `NewInput`, `NewField`, `NewWell`, `NewSection` and `NewModal`, laid out with `column`, `row`,
  `inset`, `capped` and `sized`, and scrolled with `NewPage` (not `container.NewVScroll`). Each matches a component of the mock-ups, uses the tokens in
  `theme.go`, and shows the hand cursor where it can be clicked. Fyne's buttons, checks and
  dialogs keep the arrow and do not match the design.
- In `internal/ui`, do not use `container.NewThemeOverride`: each one makes Fyne parse the fonts
  again. Use a type style or a token colour instead.

```go
// not this: Unlock → u.open → u.decrypt
func (u *usecase) Unlock(ctx context.Context, master []byte) error { return u.open(ctx, master) }

// this
func (u *usecase) Unlock(ctx context.Context, master []byte) error {
	if err := u.vault.Open(ctx, loc, master); err != nil { // another layer's interface
		return err
	}
	// … the rest of the flow, step by step
}
```

An entity's `validate()` is that one allowed level: reused, next to its entity in `entity.go`.

## Package layout

```text
domain/vault/
  domain.go         type IVault interface, type vault struct (private), func New(...) IVault
  entity.go         every entity of the domain, its limits and its validate()
  vault.go          the *vault methods for create, open, lock and state
  item.go           the *vault methods on items
  credential.go     the *vault methods on one credential of an item
  folder.go         the *vault methods on folders and on moving items
  merge.go          the *vault methods that merge items
  upload.go  download.go   the *vault methods for files in and out
  upgrade.go        the *vault methods for the answer to an upgrade question
  settings.go       the *vault methods on settings
  conflict.go       the *vault methods for a changed-on-disk conflict
  repository.go     type IRepositoryVault
  errors.go         the domain's apperror values
  repository/vault_repository/
    repository.go   type repository struct (private), func New(...) vault.IRepositoryVault
    create.go  open.go  inspect.go  save.go  conflict.go  codec.go  seal.go
usecase/access/
  usecase.go        type IUsecase interface, its input and view types, type usecase struct, func New
  vault_access.go   lock.go   errors.go
```

- No `constructor.go`. A domain's interface and `New` are in `domain.go`; a usecase's in
  `usecase.go`; a repository's in `repository.go`.
- A method file never declares a type; types live in `entity.go`, `domain.go`, `usecase.go` or
  `repository.go`.

## Naming

| What | Rule | Example |
|---|---|---|
| Domain interface | `I` + package name | `IVault`, `IPreference` |
| Usecase interface | `IUsecase`, private `usecase` struct | `access.IUsecase` |
| Repository interface | `IRepository` + domain | `IRepositoryVault` |
| Repository package | name + `_repository` | `vault_repository` |
| `internal/pkg` interface | a capability name, no `I` | `clipboard.Clipboard`, `filestore.Store` |
| Fixed value list | a named string type, constants `<Type><Value>` | `LockReason`, `LockReasonIdle` |
| Error code | `UPPER_SNAKE`, from contracts/errors.md | `VAULT_WRONG_PASSWORD_OR_DAMAGED` |

## Secrets in code

- Master passwords, keys, item passwords and notes are `[]byte`, never `string`.
- A function that **returns** a secret passes ownership: the caller zeroes it with `clear(b)`
  after use. A function that **takes** one does not keep it and zeroes nothing the caller owns.
- Comparisons of secrets or MACs use `crypto/subtle.ConstantTimeCompare`.
- The only places a secret becomes a `string` are S1–S7, listed in
  [howitwork/sealing.md](howitwork/sealing.md#copies-outside-sandis-control). A new one is added to that list in the same change.
- No `fmt.Print*` or `log.*` outside `main.go` (forbidigo). Error messages never hold a path, a
  title or a secret.

## Errors

- Every error a user can see is an `apperror.Error` with a code from
  [contracts/errors.md](../specs/001-vault-basics/contracts/errors.md). The UI shows its message.
- `VAULT_WRONG_PASSWORD_OR_DAMAGED` is produced in one place only: the repository's open path.

## Comments

- A comment is one line, or there is none. If it needs more, the name or the code is not clear
  enough, or the reason belongs in the spec: cite it (`// research R6`).
- No comment at the end of a code line. Inside a function body, comment only a step that is not
  obvious, on the line above it.
- A doc comment on an exported name is one line, and only when the name does not say it already.

## Tests

- Unit tests sit next to the code (`*_test.go`), table-driven, with in-memory fakes in
  `fakes_test.go`.
- Repository tests write real files in `t.TempDir()`.
- UI integration tests are in `tests/`, one file per user story, with `fyne.io/fyne/v2/test`.
- Threat tests are named after their group in
  [threat-scenarios.md](../specs/001-vault-basics/threat-scenarios.md): `TestLeak_*`,
  `TestTamper_*`, `TestReplace_*`, `TestSideLeak_*`, `TestHarden_*`, `TestMemseal_*`.
  `make test-threats` runs them all.
- Crypto and vault-format code is written test-first (Principle VII).
- The only master password in tests and fixtures is `test-only-not-a-real-password`, and every
  item is fake.
- Slow tests (the 1,000-save salt check, the crash loop) skip under `-short`.

## Platform code

- Platform-specific code is split by file suffix (`_linux.go`, `_windows.go`, `_darwin.go`) or
  build tag (`android`, `!android`), never by `runtime.GOOS` checks in one body.
- Android calls into Java through `driver.RunNative` and JNI only, in `internal/pkg/androidx`.
- What differs per platform in the UI and in `main` sits in `platform_desktop.go` and
  `platform_android.go`, with the same function names in both.
