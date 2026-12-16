# Open a vault

**Spec**: Story 2 · **Screens**: Welcome, Unlock

## What it does

Opens a vault file from any folder, including a synced Google Drive, Dropbox or OneDrive folder,
and unlocks it with its master password.

## How to use it

- **Next launch**: OnePass opens on the unlock screen of the last vault used on this device. It
  shows the vault's file name and folder. Type the master password and press Enter or
  **Unlock**; the button reads "Unlocking…" while the key is derived.
- **Another file**: on Welcome choose **Open vault** and pick the file. On the unlock screen,
  **Open a different vault** goes back to Welcome.
- **A new vault instead**: on Welcome, **Create new vault**.

## Messages

| Case | Message |
|---|---|
| Wrong master password, or the file was changed or damaged | Wrong master password or damaged vault file |
| The file is not a OnePass vault | This file is not a OnePass vault |
| The vault was made by a newer OnePass | This vault needs a newer version of OnePass |
| The last vault was moved or deleted | Vault file not found (on Welcome) |
| The file cannot be read, for example a cloud file not downloaded yet | Could not read the vault file |

## Limits

- Before unlock, the window title is "OnePass — *file name*" and the screen shows only the file
  name and its folder.
- Only one vault is open at a time.
