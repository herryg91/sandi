# Open a vault

**Spec**: Story 2 · **Screens**: Welcome, Unlock

## What it does

Opens a vault file and unlocks it with its master password. On desktop the file can be in any
folder, including a synced Google Drive, Dropbox or OneDrive folder. On Android it must be on the
phone's own storage (internal storage or an SD card).

## How to use it

- **Next launch**: Sandi opens on the unlock screen of the last vault used on this device. It
  shows the vault's file name and its whole path; on Android as a file manager shows it, for
  example "Internal storage › Documents › Passwords.sandi". Type the master password and press Enter or
  **Unlock**; the button reads "Unlocking…" while the key is derived.
- **Another file**: on Welcome choose **Open vault** and pick the file. On the unlock screen,
  **Open a different vault** goes back to Welcome. On desktop the picker opens in the folder
  picked last in this session, else in the last vault's folder, else in the home folder (see
  [Where the file picker opens](../howitwork/file-picker.md)).
- **On Android**, **Open vault** asks for the **folder** that holds the vault, not the file:
  saving needs the folder, for the `.tmp` and `.bak` files next to the vault
  ([save](../howitwork/save.md)). Android asks to allow access to the folder once. One `.sandi`
  file there opens at once; several are offered in a **Choose a vault** list. A vault made on
  another device is copied into a folder on the phone first.
- **Which Sandi this is**: Welcome and the unlock screen show the app's version at the bottom, for
  example "Version 0.2.2".
- **A new vault instead**: on Welcome, **Create new vault**.

## Open a working copy of a backup

Download or duplicate the archived `.sandi` file to a separate working location.
On Android, put the copy in a local folder and select that folder in **Open vault**.
Unlock with the master password from when the backup was made. The last file you
successfully unlock is the one offered on the next launch. Edits apply to that
working file. See [Back up a vault](backup.md).

## Vaults from earlier versions

A vault made by Sandi 0.2.3 or earlier opens as it is, and opening it changes nothing. It stays readable
by those versions while it holds only logins. Adding the first secret text or secret file asks to upgrade
it: see [Entries](entries.md) and [the file format](../vault-format.md).

An older Sandi answers "This vault needs a newer version of Sandi" to an upgraded vault, and leaves the
file alone.

## Messages

| Case | Message |
|---|---|
| Wrong master password, or the file was changed or damaged | Wrong master password or damaged vault file |
| The file is not a Sandi vault | This file is not a Sandi vault |
| The vault was made by a newer Sandi | This vault needs a newer version of Sandi |
| The last vault was moved or deleted | Vault file not found (on Welcome) |
| The file cannot be read, for example a cloud file not downloaded yet | Could not read the vault file |
| On Android, a folder from another app, such as Dropbox | On Android, Sandi saves to this device only. Choose a folder on the device, then copy the file to Google Drive or Dropbox yourself. |
| On Android, the folder holds no `.sandi` file | No vault in this folder |

## Limits

- Before unlock, the window title is "Sandi — *file name*" and the screen shows only the file
  name and its folder.
- Only one vault is open at a time.
- On Android, Google Drive and Dropbox folders cannot be used directly, for now: Google Drive
  gives apps no folders at all, and Dropbox needs more work (spec research R8).
