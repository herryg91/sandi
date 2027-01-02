# Architecture

How the code is laid out today. The reasons are in
[plan.md](../../specs/001-vault-basics/plan.md) and the rules in [CONVENTIONS.md](../CONVENTIONS.md).

## Layers

```text
main.go → ui → usecase → domain → repository
                              ↘ internal/pkg (infrastructure, used where the table below allows)
```

Dependencies point inward. `main.go` builds every layer, in this order:

1. `netguard.Install()`: the HTTP client in the dependency tree refuses every request.
2. `hardening.Apply()`: no core dumps; on Linux and Android, not dumpable; on Windows, a process DACL.
3. Repositories: `vault_repository` over `filestore.Desktop`, `preference_repository` over Fyne's preferences.
4. Domains: `vault`, `preference`.
5. Usecases: `access`, `safekeeping`, `setting`, `backup`, `tidy` and `transfer`, with the platform's clipboard and file transfer.
6. `ui.Run`, with `syslock.New()` for sleep and screen-lock signals.

## Packages

| Package | Layer | What it does |
|---|---|---|
| `internal/ui` | ui | The Fyne window: one file per screen, the theme and the widget kit that draws the [mock-ups](../../specs/001-vault-basics/mockups/requirements.html) (see [The UI kit](#the-ui-kit)) |
| `internal/usecase/access` | usecase | Getting in and out: start, create, open, unlock, lock, auto-lock |
| `internal/usecase/safekeeping` | usecase | Everyday use: list, view, reveal, copy, add, edit, delete, generate, settle a conflict |
| `internal/usecase/setting` | usecase | Auto-lock, clipboard and generator settings |
| `internal/usecase/tidy` | usecase | Folder management, bulk moves and merge preview and confirmation |
| `internal/usecase/transfer` | usecase | Files in and out: upload into a form, download after the master password |
| `internal/domain/vault` | domain | The vault's rules and states (NoVault, Locked, Unlocked, Saving, Conflict) |
| `internal/domain/vault/repository/vault_repository` | repository | The encrypted file: create, inspect, open, save, conflict, and the payload codec |
| `internal/domain/preference` | domain | The last vault opened on this device |
| `internal/domain/preference/repository/preference_repository` | repository | Fyne's device preferences |
| `internal/pkg/cryptobox` | pkg | The file encryption: header, Argon2id, XChaCha20-Poly1305 |
| `internal/pkg/memseal` | pkg | Secrets sealed in memory under a session key in locked pages |
| `internal/pkg/filestore` | pkg | Reading and atomically writing the vault file (`Store`), and reading and making the user's own files (`Transfer`) |
| `internal/pkg/a11y` | pkg | Hands the list of what is on screen to the system's screen reader ([screen readers](../howitwork/screen-readers.md)) |
| `internal/pkg/clipboard` | pkg | Copy with a timed clear |
| `internal/pkg/syslock` | pkg | Sleep and screen-lock signals |
| `internal/pkg/hardening` | pkg | Process hardening at start |
| `internal/pkg/netguard` | pkg | Disables the default HTTP client |
| `internal/pkg/strength` | pkg | Master password strength |
| `internal/pkg/passgen` | pkg | Password generator |
| `internal/pkg/apperror` | pkg | Error codes and the messages the user sees |

## Layer rules (enforced by `depguard` in `.golangci.yml`)

| Code in | May not import |
|---|---|
| everything except `netguard` and `scripts/nonet` | `net`, `net/http`, `net/rpc`, `net/smtp`, `net/mail`, `net/textproto`, `crypto/tls` |
| `internal/ui` | repositories, the `preference` domain, `cryptobox`, `memseal`, `filestore`, `passgen`, `clipboard`, any `crypto/` package |
| `internal/usecase` | `fyne.io`, `internal/ui`, repositories, `cryptobox`, `memseal`, `filestore`, any `crypto/` package, `os` |
| `internal/domain` (repositories excluded) | `fyne.io`, `os`, `crypto/rand`, `crypto/cipher`, `crypto/sha256`, `golang.org/x/crypto`, `internal/usecase`, `internal/ui`, `cryptobox`, `memseal`, `filestore` |
| `internal/domain/vault` | the `preference` domain, and the other way round |
| repositories | `internal/usecase`, `internal/ui` |
| `internal/pkg` | `internal/domain`, `internal/usecase`, `internal/ui` |

`ui` may import the `vault` domain for its types (`ID`, `ItemSummary`, `Listing`, `Settings`); it calls
usecases only. `internal/usecase/cases_test.go` fails if a usecase folder is named like a domain,
or is missing from the table in [CONVENTIONS.md](../CONVENTIONS.md).

## Usecases and the domains they use

| Usecase | Domains |
|---|---|
| `access` | `vault`, `preference` |
| `safekeeping` | `vault`, `preference` (for "Save mine as a copy", which becomes the last vault) |
| `setting` | `vault` |
| `transfer` | `vault` |
| `tidy` | `vault` |
| `backup` | `vault` (version checks and a separate storage operation) |

## Where a new vault is written

`vault.DefaultHomeChild` is the name of the default folder on a Mac, `.sandi`. The UI uses it to
suggest a path and the repository hands it to the store, so the file store knows no Sandi rule. The
store may have the extra capability `filestore.InitialWriter`. `vault_repository.Create` uses it when
it is there, as on a Mac, and `Store.WriteNew` otherwise. A failure is never tried again the other
way. Copies and upgrades do not use it. How it writes: [save](../howitwork/save.md#the-first-save-of-a-new-vault-on-a-mac).

## The UI and threads

- Every screen is an exported method of `ui.App` (`Start`, `Welcome`, `Create`, `Unlock`, `Main`,
  `Details`, `Form`, `Settings`, `Conflict`), so the tests in `tests/` drive them.
- Unlock and Create run the key derivation on a goroutine and return to the main thread with
  `fyne.Do`, so the window stays responsive. The vault domain does not hold its mutex during the
  derivation, so the main thread's once-a-second `State` call never waits for it. One Open or
  Create runs at a time, and one that finishes after a lock is dropped (`VAULT_LOCKED`).
- Create takes no second click while it runs. Its result changes nothing on a screen that was left. If a
  lock came just after the vault was made, Unlock shows the new vault, which is the one it opens.
- Open vault on a Mac reads a folder on a goroutine and drops an answer that comes late.
- A one-second ticker calls `App.Tick` on the main thread: auto-lock checks, the countdown on
  the Lock button, and the clipboard countdown.
- The clipboard's clear timer also returns to the main thread with `fyne.Do`, because the system
  clipboard may only be used there.

## Item screens

The item page, the credential page and the five forms are put together from four parts:

| Part | File |
|---|---|
| Title, folder, URL and notes to read | `item_info.go` |
| Title, URL, folder and notes to fill in | `item_fields.go` |
| One credential to fill in, with its type, file slot and Remove | `credential_block.go` |
| The buttons that stay at the bottom | `bottom_bar.go` |

`details.go` and `form.go` choose the parts and make the one usecase call. `list.go` draws the rows, `selection.go` the bars
while selecting, `folders.go` the folder menu and its dialogs, `merge.go` the merge dialog.

- `App.clearReadable` hides the one secret that is on screen. Whatever shows a secret calls it first.
- `App.formChanged` says whether the open form would lose something. Every way out goes through `App.leaveForm`, which asks. A
  lock does not.
- Rows of the list are reused, so each update sets the icon, name, spoken name, Copy and target together.

## The UI kit

The screens follow `specs/001-vault-basics/mockups/requirements.html` and the design tokens in
`design-system/`. Fyne's own widgets are used only where they are the input itself: the text
entry, the list, the slider and the scroll. Everything else is drawn by `internal/ui`:

| File | What it holds |
|---|---|
| `theme.go` | The colour, spacing, radius and size tokens, the fonts (IBM Plex Sans; Plex Mono Regular and Medium), and the icons |
| `layout.go` | Layouts on the spacing tokens: `column`, `row`, `inset`, `capped` (a centred max-width panel), `sized` |
| `text.go` | `Text`: a line or paragraph in one of the type styles, each line as tall as the style's line height. A wrapping `Text` breaks at spaces; a word wider than the box (a file path, a URL) breaks after `/`, `\` or `-`, and between characters if a piece is still too wide, so it never runs past its box. `NewSecretText` colours digits and symbols |
| `controls.go` | `Button` (default, key, text, danger, choice, row and title styles), `Chip`, `Acknowledge` (the "I understand" box) |
| `widgets.go` | `Entry` and `Input` (the field and its frame with the focus ring), surfaces (card, dialog, well, generator panel), `KindTile` (the icon of an item's type), `StrengthMeter`, `ItemRow` (an item or one of its credentials), `NewSection` (a line, a head and its action), `RowList` (a long list of row buttons that makes only those in view) and `Modal` |
| `secret_text.go` | `NewSecretEditor` (a masked field of many lines) and `SecretLines` (a revealed text) |
| `accessibility.go` | The list of what is on screen, for screen readers |
| `toast.go` | `ClipboardToast`: the countdown ring and "… copied. Clears in N s" |
| `vault_file_darwin.go`, `open_vault_darwin.go` | The Mac dialogs for the place of a new vault and for Open vault |
| `page.go` | `Page`: the vertical scroll of a screen, a dialog or the pane, which the wheel scrolls even over a field, and which keeps the field in use in view |

Four things in Fyne decide how the kit is built:

- Fyne's `widget.Button` shows the arrow cursor on purpose. The kit's `Button`, `Chip` and
  `Acknowledge` return the hand cursor.
- Fyne caches fonts per theme-override scope, and every `container.NewThemeOverride` is a new
  scope that parses the font files again. The kit uses no override: `Text` draws `canvas.Text`
  itself, and `Entry` hides the box and border that Fyne's text field draws, so `Input` draws the frame.
- The window gives a wheel event to the deepest scrollable object under the pointer, and every
  Fyne entry holds a scroll of its own, so a plain scroll would not move with the pointer over a
  field. `Page` lays a layer over its scroll that takes only the wheel: a multi-line field (Notes)
  gets it while it can still scroll that way, and the page gets it otherwise.
- A focus ring is drawn 4px outside its control. A scroll around inputs leaves `ringRoom` inside
  its edge and reaches the same distance out, so the ring is not cut off.

## Platform files

| Package | macOS | Windows | Linux | Android |
|---|---|---|---|---|
| `hardening` | `hardening_darwin.go` | `hardening_windows.go` | `hardening_linux.go` | `hardening_linux.go` (Android is Linux to Go) |
| `memseal` allocator | `alloc_darwin.go` | `alloc_windows.go` | `alloc_linux.go` | `alloc_linux.go` |
| `syslock` | `darwin.go` (cgo) | `windows.go` | `linux.go` (D-Bus) | `android.go` |
| `filestore`, `clipboard` | `desktop.go` | `desktop.go` | `desktop.go` | `android.go` |
| `filestore`, a new vault | `initial_darwin.go` | `desktop.go` | `desktop.go` | `android.go` |
| `filestore` transfers | `transfer_desktop.go` | `transfer_desktop.go` | `transfer_desktop.go` | `transfer_android.go` |
| `a11y` | `a11y_darwin.go`, `.m` | none: Fyne's bridge | `a11y_linux.go` (D-Bus) | `a11y_android.go` |
| `ui` | `platform_desktop.go`, `transfer_desktop.go`, `create_darwin.go`, `vault_file_darwin.go`, `open_vault_darwin.go` | `platform_desktop.go`, `transfer_desktop.go`, `create_other.go`, `open_vault_other.go`, `accessibility_windows.go` | as Windows, without `accessibility_windows.go` | `platform_android.go`, `transfer_android.go` |
| `main` | `platform_desktop.go` | `platform_desktop.go` | `platform_desktop.go` | `platform_android.go` |
| `androidx`, `saf` | none | none | none | the JNI bridge, the secure window, folder access ([Android](android.md)) |
