# Where the file picker opens

On desktop, Sandi uses Fyne's file picker for **Open vault**, for **Choose folder** in Create
vault, and for **Save backup as…**. Each of them opens in the first of these that still exists:

1. **The folder picked last in this session**: the folder of the vault opened with Open vault,
   the folder chosen for a new vault, or the folder chosen for a backup.
2. **The folder of the open vault**, or, before any unlock, of the last vault this device used.
3. **The home folder.**

A folder that was moved or deleted is skipped, so the picker never opens on a missing folder.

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
the folder picked last. Tested by `TestPickerStartsInLastFolder` and
`TestBackupDesktopCancelAndRetry`.
