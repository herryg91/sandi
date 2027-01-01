# Research for 005 · Default vault folder on macOS

**Basis** [Spec](spec.md) at `8d2debf` and the [pinned module versions](../../go.mod).
All decisions below concern new macOS vaults or explicit Open vault navigation.
The pre-design review found no new exception to the [constitution](../../.specify/memory/constitution.md).

## R1 · A folder that does not exist yet

**Decision** Keep the suggested parent as a file URI in the Mac creation form.
Derive it from the current absolute home and the single directory name `.sandi`.
Create the child URI from one validated filename. Use the existing `location` and
`shortPath` conversions for storage and display. Read the home per operation, never
from a hardcoded path or a package-global snapshot.

**Evidence** [Create](../../internal/ui/create.go) currently starts with a
`fyne.ListableURI`. The pinned Fyne module's `internal/repository/file.go`
(Child, CanList) joins a child without opening it, but checks a directory by
opening and reading it. A local headless probe in a disposable home confirmed that
a missing parent fails listing, both `Work.2027.sandi` and `New #1 %20 演?.sandi`
survive URI conversion, and no directory appears.

**Alternatives** Creating on display changes disk state on Back or invalid input.
Changing [startFolder](../../internal/ui/platform_desktop.go) also changes
[secret transfers](../../internal/ui/transfer_desktop.go) and the
[picker fallback](../../docs/howitwork/file-picker.md). Keep both intact.

## R2 · Name and folder are separate edits

**Decision** Give the new Mac vault dialog its own draft and a fixed suffix beside
the input. Keep the existing copy dialog for [upgrades](../../internal/ui/upgrade.go).
Use the project's [Entry, Input and Modal](../../internal/ui/widgets.go). Select
the editable stem on open through the ordinary select-all shortcut. Normalize at
paste or commit, never while composing a name such as `Work.2027`. Revalidate at
the filesystem boundary that the requested name stays in its parent.

**Reason** The existing dialog appends an extension only when the text lacks a dot.
That cannot distinguish a dotted name from an editable extension. A separate draft
also lets Cancel discard both fields after restoring the default.

**Alternatives** Replacing the extension with `filepath.Ext` loses `.2027`.
Changing every call to `VaultFile` changes copies and other platforms. Testing
dialog captions to decide the mode couples logic to wording.

## R3 · One-click access to a hidden directory

**Decision** Use a Sandi Open vault modal on macOS when the default folder is
available. Show the current directory immediately, with **Sandi folder** and
**Browse…**. Browse uses the existing full file dialog at the viewed location.
Ordinary files can be selected directly, including renamed vaults. Directory
navigation and filtering are defined in the [UI contract](contracts/ui.md).
When the shortcut is unavailable at launch, use the ordinary picker directly.

**Evidence** In Fyne v2.8.4 `dialog/file.go`, `loadFavorites` and the favorites
list are private. [FileDialog.SetLocation](https://pkg.go.dev/fyne.io/fyne/v2/dialog#FileDialog.SetLocation)
sets a location but does not provide an extra action. The stock dialog normally
hides dot-prefixed children. Selecting a folder with a button avoids changing
global hidden-file settings. [Welcome](../../internal/ui/welcome.go) already
accepts a selected URI through `OpenPicker` and delegates inspection to Access.

**Alternatives** Starting in `~/.sandi` discards the last folder. A preliminary
choice screen adds a click before showing the current folder. Patching private
widget children or forking Fyne ties the app to toolkit internals. Reimplementing
the entire filesystem browser would duplicate Browse.

## R4 · Only creation can make the directory

**Decision** Add a narrow optional `filestore.InitialWriter` capability on the
macOS Desktop store. Use it only from [repository.Create](../../internal/domain/vault/repository/vault_repository/create.go).
Pass the permitted home child as a single component from the repository.
Declare its value once as a vault location constant shared with the UI. The
adapter knows filesystem mechanics and never needs to import a domain. Keep
`Store.WriteNew` for other callers and stores. See [operations](contracts/operations.md).

**Reason** [Vault.Create](../../internal/domain/vault/vault.go) checks the two
passwords, strength and acknowledgment before repository entry. Publication
already follows encoding and encryption. [Access](../../internal/usecase/access/vault_access.go)
records the path only after successful creation or unlock. The production preference
adapter currently returns success after setting the value. No new preference is needed.

**Alternatives** A generic `MkdirAll` would recreate missing custom paths and
affect [conflict copies](../../internal/domain/vault/repository/vault_repository/conflict.go)
and [upgrade siblings](../../internal/domain/vault/repository/vault_repository/helpers.go).
A UI check before saving duplicates validation and cannot reserve the name. A new
flag through Access and Vault is unnecessary because the operation and exact
destination determine eligibility. A Darwin test must assert the real store
implements the capability and that a failed attempt never falls back.

## R5 · Publish only at the exact free name

**Decision** Use a directory handle and stage encrypted bytes privately. For
the default, open the home directory, create only its missing child with mode
`0700`, then acquire the child relative to that handle as a directory without
following a final symlink. Never chmod an existing directory. Publish once with
the Darwin exclusive move already used by [backups](../../internal/pkg/filestore/publish_darwin.go).
Verify the result before reporting success. Apply the same no-replacement rule
to custom Mac creation, without creating its parent.

**Evidence** [Desktop.WriteNew](../../internal/pkg/filestore/desktop.go) reserves
an empty name, then uses a replacing rename and removes the path on error.
It handles ordinary competing creators, but replacement of the reservation
can put someone else's file at that name. The [backup staging pattern](../../internal/pkg/filestore/backup_desktop.go)
avoids replacing the destination. [Go's OpenRoot](https://pkg.go.dev/os#OpenRoot)
follows links in its input path, so opening the implicit child by name alone
does not enforce the directory rule.

A local Darwin arm64 probe in a temporary home with spaces verified one-level
creation, refusal of a symlink in place of the child, file and directory sync,
one successful `RENAME_EXCL` and a second result of `EEXIST` with the first
file intact. It used disposable bytes. This covers the local test volume only.
The pinned `golang.org/x/sys/unix` already supplies these operations.

**Alternatives** A prior existence check alone misses a late collision. Backup
numbering silently changes the chosen name. An unsupported exclusive move must
give a recoverable error. A link at the implicit directory is treated as blocked
to avoid redirecting the default. The user may explicitly choose its real target.
These are conservative design decisions for the failure cases.

## R6 · Evidence and regression scope

**Decision** Use the repository's [Go 1.27.5 toolchain](https://go.dev/doc/devel/release#go1.27.5),
Fyne v2.8.4 and x/sys v0.51.0. No new module, asset, license, permission or
network path. Run integration checks against a single disposable home across
launches. The [Makefile](../../Makefile) generates a fresh home for each
`make run`, which cannot establish remembered-location behavior across runs.

**Evidence** At the baseline, the [focused checks](quickstart.md#2-automated-checks)
passed in all six packages on darwin/arm64. Several tests implicitly use the
home root for new vaults, conflicts or dated backups. Derive those expectations
from the actual selected parent, retaining explicit old-path cases. The keyboard
test currently locates the name field by its old placeholder.

**Alternative** Replacing every home reference with `~/.sandi` would also move
legacy fixtures and hide regressions. Keep supplied paths and tests of the
unchanged picker order independent.

The remaining verification belongs to implementation. No open design questions.
