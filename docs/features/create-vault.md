# Create a vault

**Spec**: Story 1, and [spec 005](../../specs/005-default-vault-location/spec.md) for the Mac · **Screen**: Create vault

## What it does

Makes a new, empty vault file in a folder you choose, locked with a master password you choose.
The vault is unlocked right away and becomes this device's last vault.

## How to use it

1. On Welcome, choose **Create new vault**. **‹ Back** returns to the previous screen.
2. **Vault file** shows where the vault will go:
   - on a Mac, `~/.sandi/Passwords.sandi`, whatever folder you used last. The `.sandi` folder does
     not have to exist: Sandi makes it when you choose **Create vault**, and not before. Going
     back, or a password that is refused, leaves no folder behind;
   - on Windows and Linux, `Passwords.sandi` in your home folder;
   - on Android, and on a Mac whose home folder is not known, "Choose a folder".

   To choose another place, select **Change**. [On a Mac](#change-on-a-mac) the dialog is its own.
   Elsewhere the **Vault file** dialog has:
   - **Folder** with **Choose folder**: on desktop, any folder the system picker reaches,
     including a synced cloud folder; the picker opens in the folder picked last in this
     session, else in the last vault's folder, else in the home folder
     ([Where the file picker opens](../howitwork/file-picker.md)); on Android, select a folder on
     internal storage, an SD card or Google Drive and allow folder access.
   - On Android, **File name** starts with `Passwords`. The fixed `.sandi` beside the field works
     like the [Mac field](#change-on-a-mac). Type `Work.2027` to create `Work.2027.sandi`.
     On Windows and Linux, Sandi adds `.sandi` when the name has no extension.

   The whole path is shown, on Android as a file manager shows it, for example
   "Internal storage › Documents › Passwords.sandi", so the file can be found again.

   **Use this file** keeps the choice; **Cancel** keeps the previous one.
3. Type the **master password**, then again in **Confirm master password**. The meter below the
   first field shows Weak, Fair, Good or Strong, and the reason when it is weak.
4. Tick **I understand that if I forget my master password, my vault cannot be recovered.**
   Create vault stays disabled until you do.
5. Choose **Create vault**. It reads "Creating…" while the key is derived.

## Change on a Mac

The **Vault file** dialog edits a draft of two things, each without touching the other:

- **Folder**, with **Choose folder**. Only this button opens the folder picker, which starts
  [where pickers start](../howitwork/file-picker.md). Dismissing it changes nothing. When another
  folder than `~/.sandi` is chosen, **Use default folder** brings `~/.sandi` back in one click,
  even if it does not exist yet, and keeps the name.
- **File name**, which is the part before `.sandi`. The extension stands beside the field and
  cannot be edited. The name is selected when the dialog opens, so typing replaces it.

**Use this file**, or Enter, confirms both and shows the path on the form. Nothing is written yet.
**Cancel** drops the whole draft, **Use default folder** included.

| Typed or pasted | File |
|---|---|
| `Personal`, `Personal.sandi` or `Personal.SANDI.sandi` | `Personal.sandi` |
| `Work.2027` | `Work.2027.sandi` |
| `Team #1 %20` | `Team #1 %20.sandi` |
| nothing, or only `.sandi` | **Use this file** stays disabled |
| `..` or a name with `/` | "This name can’t be used. Choose another name." |

## When the vault cannot be created

The form stays as it was, with the passwords still in it, and the last vault this device remembers
does not change. Select **Change**, choose another name or folder, and **Create vault** again. Sandi
never picks another place by itself. While the vault is being created, **Change**, **‹ Back** and
**Create vault** take no clicks.

## Rules and messages

| Case | Message |
|---|---|
| Fewer than 12 characters, a common password, or mostly repeats and sequences | Master password is too weak: *the reason* |
| The two fields differ | Passwords do not match |
| A file with that name is already in the folder | A file with this name already exists. Choose another name |
| The folder cannot be written | Can't save: Sandi has no permission to write to this folder |
| On a Mac, the folder is gone, or `~/.sandi` is a file or a link | This folder is unavailable. Choose another folder. |
| On a Mac, the disk cannot put a file in place without the risk of replacing another | This folder can’t safely create a vault. Choose another folder. |
| On a Mac, writing failed, for example on a full disk | Could not create the vault. Check the folder and available space. |
| On a Mac, the file is in place but could not be checked | The file may have been created. Check the selected folder before trying again. |
| No folder is known (no home folder, or none chosen yet on Android) | Choose where to save the vault |
| On Android, a folder from another app, such as Dropbox | Choose a folder in internal storage, on an SD card or in Google Drive. |

An existing file is never overwritten: you pick the folder and type the name, rather than
picking a file.

## Limits

- On a Mac, Finder does not show `~/.sandi`, because its name starts with a dot. In Finder use
  **Go → Go to Folder…**, and in Sandi the [Sandi folder button](open-vault.md#sandi-folder-on-a-mac).
- Sandi makes only the `.sandi` folder in your home folder. A folder you chose yourself must exist.
- Backups and the `.bak` copy are beside the vault, so for the default they are in `~/.sandi` too.
- Vaults made before stay where they are. Nothing is moved to `~/.sandi`.
- There is no way to recover a forgotten master password, and no way to change it yet.
- Google Drive must offer a writable folder through the Android picker and support creating,
  renaming and deleting files there. Wait for Drive to finish syncing before editing on another
  device. If the picker only offers individual files or Drive cannot save safely, create the
  vault on the phone and use [Share backup](backup.md) to send an encrypted copy to Drive.
