# Create a vault

**Spec**: Story 1 · **Screen**: Create vault

## What it does

Makes a new, empty vault file in a folder you choose, locked with a master password you choose.
The vault is unlocked right away and becomes this device's last vault.

## How to use it

1. On Welcome, choose **Create new vault**. **‹ Back** returns to the previous screen.
2. **Vault file** shows where the vault will go: `Passwords.onepass` in your home folder by
   default. To put it elsewhere, choose **Change**. The **Vault file** dialog has:
   - **Folder** with **Choose folder**: any folder the system picker reaches, including a synced
     cloud folder;
   - **File name**: without an extension, `.onepass` is added.

   **Use this file** keeps the choice; **Cancel** keeps the previous one.
3. Type the **master password**, then again in **Confirm master password**. The meter below the
   first field shows Weak, Fair, Good or Strong, and the reason when it is weak.
4. Tick **I understand that if I forget my master password, my vault cannot be recovered.**
   Create vault stays disabled until you do.
5. Choose **Create vault**. It reads "Creating…" while the key is derived.

## Rules and messages

| Case | Message |
|---|---|
| Fewer than 12 characters, a common password, or mostly repeats and sequences | Master password is too weak: *the reason* |
| The two fields differ | Passwords do not match |
| A file with that name is already in the folder | A file with this name already exists. Choose another name |
| The folder cannot be written | Can't save: OnePass has no permission to write to this folder |
| No folder is known (no home folder) | Choose where to save the vault |

An existing file is never overwritten: you pick the folder and type the name, rather than
picking a file.

## Limits

- There is no way to recover a forgotten master password, and no way to change it yet.
- On Android, creating a vault is not built yet.
