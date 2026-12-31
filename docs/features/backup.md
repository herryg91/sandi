# Back up a vault

**Screen** · Settings

**Design** · [Vault Backup](../../specs/002-drive-backup/spec.md)

A backup is a dated copy of the saved encrypted vault. It includes folders, items
with all their credentials, files included, and settings. It keeps the format version of the vault, so a backup of a
vault that was never upgraded opens in the earlier versions too. It uses the password that unlocked the vault when the copy was
made. Backing up leaves the working file and its automatic previous version
in place.

## Save a copy

1. Unlock the vault and open **Settings**. Save or discard any pending changes first.
2. Choose the action for your device.
   - **Desktop** · Choose **Save backup as…** and select a local or synced
     folder. The picker opens in the folder picked last in this session, else in the
     vault's folder ([Where the file picker opens](../howitwork/file-picker.md)). Sandi shows
     the actual file path. If the chosen folder cannot
     safely publish a new file, choose another local folder. To upload from a
     browser, open drive.google.com and use **New → File upload**.
   - **Android** · Choose **Save to device** and confirm **Downloads → Sandi**.
     This route works offline on Android 10 and later. Android may add a
     suffix if the name is taken.
3. If you used a sync folder, check the sync client for transfer status.

## Share on Android

Choose **Share backup**. Pick a compatible app in the Android Sharesheet.
If Drive appears, select it and finish the upload in Drive. Check the result
in the receiving app. Use **Save to device** if sharing is unavailable.

Sandi gives the selected app temporary read access to the encrypted copy.
Keep sharing destinations private and use a receiver you trust. A receiver
can keep any bytes it has copied.

A version 3 upgrade that replaces an older file keeps an exact copy named
`<name>.pre-v3-<date>-<time>.bak`. Dated backups keep the format of the saved vault at the time you create them.
[How upgrades save](../howitwork/save.md#upgrading-an-older-vault)

## Use a backup later

Download or duplicate the archive to a separate working file. Choose
**Open vault** on Welcome. On Android, select the local folder containing the
working file. Use the master password from the time of the backup. Later changes
apply to the working copy. See [Open a vault](open-vault.md#open-a-working-copy-of-a-backup).
