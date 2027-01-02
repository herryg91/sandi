# Where the file picker opens

On desktop, Sandi uses Fyne's file picker for **Open vault**, for **Choose folder** in Create
vault, and for **Save backup as…**. Each of them opens in the first of these that still exists:

1. **The folder picked last in this session**: the folder of the vault opened with Open vault,
   the folder chosen for a new vault, or the folder chosen for a backup.
2. **The folder of the open vault**, or, before any unlock, of the last vault this device used.
3. **The home folder.**

A folder that was moved or deleted is skipped, so the picker never opens on a missing folder.

New vaults on a Mac go to `~/.sandi`, but pickers do not start there for that reason. They do when
the last vault is in it, by step 2.

## Open vault on a Mac

Fyne's picker hides folders whose name starts with a dot and has no place for an extra button. So
when `~/.sandi` is a real folder that can be read, **Open vault** shows a dialog of Sandi's own, with
**Sandi folder** and **Browse…** ([how to use it](../features/open-vault.md#sandi-folder-on-a-mac)).
It starts in the folder from the list above.

- A folder is read off the window's thread, and only the answer for the folder asked for last
  counts. Nothing is opened to make the list: Sandi reads a file's header after it is chosen.
- Moving through folders changes no starting place. Choosing a file does, here and in Browse.
- The **Sandi folder** button checks again on every click that the folder is there and is not a link.

**Choose folder** and **Save backup as…** still use Fyne's picker.

## What is stored

The folder picked last is kept in memory only and is forgotten when Sandi quits. The device
preferences still hold only the last vault's location ([threat model](../threat-model.md), T32);
step 2 is worked out from that location, so nothing new is written to disk.

Fyne's picker also writes a `fyne:fileDialogLastFolder` key of its own to the preferences when it
opens or changes folder. Sandi does not read that key.

## Secret files

**Upload file** and **Download** use a picker of their own (`ui.Picker`). On desktop it always opens
in the home folder, and where a secret file came from or went to is neither remembered nor mixed up
with the folders above. What happens to the file: [files in and out](file-transfer.md).

## On Android

Android's own picker is used and keeps its own place; Sandi does not set where it opens. For a secret
file Sandi asks for internal storage as the starting point.

## In the code

`App.pickerStart` in `internal/ui/platform_desktop.go` picks the folder, and `App.lastFolder` holds
the folder picked last. `App.pickVault` is Sandi's dialog in `open_vault_darwin.go` and goes straight
to `App.browseVault`, Fyne's picker, in `open_vault_other.go`. Tested by
`TestPickerStartsInLastFolder`, `TestBackupDesktopCancelAndRetry`, `TestOpenVault_*` and `TestMacOpen_*`.
