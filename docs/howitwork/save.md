# Save

**Packages**: `vault_repository`, `internal/pkg/filestore` · **Why**: [research R8–R10](../../specs/001-vault-basics/research.md)

Every change (add, edit, delete, settings) is saved at once. There is no Save button for the vault.

For independent dated copies, see [How vault backup works](backup.md).

## Steps

Encryption takes about a second, so a save runs off the window's thread: its button reads
"Saving…" and takes no second tap, and one save runs at a time. The form's fields take no typing
until the save ends, and they open again if nothing was saved.

1. **Plan**: compute the [version 3](../vault-format.md) payload size, check that the vault fits in 64 MiB, and
   check that the folder can replace the vault safely. Nothing is written yet. A change that needs a
   newer version stops here and [asks](#upgrading-an-older-vault).
2. **Check the file is still ours**: the file on disk is read and its SHA-256 compared with the
   fingerprint taken at the last open or save. If it differs, or the file is gone, the save stops
   with "This vault was changed on another device" and the conflict dialog opens. The same check
   runs again right before the file is replaced.
3. **Encode** the payload into locked memory, opening one secret at a time, and pad it with zeros
   to the next multiple of 1,024 bytes.
4. **Encrypt** with a fresh salt and nonce ([encryption](encryption.md)).
5. **Write atomically** (desktop):
   1. write `.<name>.tmp-<random>` in the same folder and `fsync` it;
   2. write the current file's bytes to `<name>.sandi.bak` through a temporary file and a rename;
   3. rename the temporary file over the vault, then `fsync` the folder.
   **Android** cannot overwrite or rename onto a name, so it saves as a small journal in the
   vault's folder, through the Storage Access Framework:
   1. write `<name>.tmp` and `fsync` it (a `.tmp` left by an earlier crash is deleted first);
   2. delete the old `<name>.bak`;
   3. rename the vault to `<name>.bak`;
   4. rename `<name>.tmp` to the vault.

   Android gives a taken name another one ("x (1).sandi"), so the name is checked after every
   step; a different name fails the save and puts the old names back. A vault is never rewritten in
   place: a folder that cannot rename stops the save before anything changes
   ([below](#when-the-folder-cannot-replace-a-vault-safely)).

   In **Google Drive** a `.tmp` that is already there is not deleted, because another device may
   still be saving. The save stops and says so. Each step also waits a few seconds for Drive's
   listing to show it ([Android](../system/android.md#saving)).
6. **Keep the new fingerprint and version.** If the write failed, its fingerprint is kept as well:
   the file can have reached a cloud folder although Sandi could not confirm it. The next save then
   knows that file as its own and opens no conflict. This does not cover a failed upgrade.

A crash at any point leaves either the old vault or the new one, plus a good `.bak`. The test
`TestCrash_InterruptedSaves` kills a saving process 100 times at random moments and opens the
vault after each kill. `TestCrash_InterruptedUpgrades` does the same to 60 upgrades.

On Android, a crash after step 3 leaves no vault and a whole `.tmp`. Opening the vault finishes
the rename first, when the `.tmp` has a vault header; a cut-short `.tmp` is never used.
`TestJournal_CrashAfterEachStep` stops the journal after each step against a fake folder and
checks that the vault opens with the old or the new version.

## The first save of a new vault on a Mac

A new vault must never replace a file, and may need the folder `~/.sandi`, so a Mac writes it in a way
of its own (`filestore.Desktop.WriteInitial`). The steps after the passwords are accepted and the
vault is encrypted:

1. Open the folder and keep it open to the end. Only `~/.sandi` is made if it is missing, readable by
   this user alone. A file or a link with that name is refused, and no other folder is ever made.
2. Write the encrypted bytes to `.sandi-create-<random>.tmp` in that folder and `fsync` it.
3. Check that the path still leads to the same folder and the temporary file is still Sandi's own.
4. Move the file to its name with a rename that fails if the name is taken (`RENAME_EXCL`). Of two
   programs that create the same name, one wins and the other changes nothing.
5. `fsync` the folder, read the file back and compare it.

If steps 1 to 4 fail, the temporary file is removed and there is no vault, though a new, empty
`~/.sandi` can stay. If step 5 fails, the vault may well be there: Sandi says so, leaves it alone and
does not remember it as the last vault. A crash before the move can leave the encrypted temporary file, and
a crash after it leaves the whole vault. `TestCrash_InitialPublication` stops a process on both sides
of the move. On other desktops a new vault is still written by `Store.WriteNew`.

Later saves are the steps above, in the vault's folder, and so is the `.bak`.

## Upgrading an older vault

The first save of a version 1 or 2 vault asks to upgrade to version 3. Sandi 0.3.0 and earlier cannot open the result.

1. The change waits in memory and the dialog **Upgrade this vault?** says so. **Cancel** writes
   nothing and goes back to the form with everything still in it. The dialog lists each URL value that will be removed. Legacy addresses without a scheme get `https://` when possible.
2. When an upgrade replaces a version 1 or 2 file, **Upgrade and save** first writes a separate copy of it next to the vault,
   `<name>.pre-v3-<date>-<time>.bak`, and reads it back. No later save touches that copy, unlike the
   ordinary `.bak`. It is still encrypted with the master password, and the older Sandi opens it
   once it is renamed to end in `.sandi`.
3. Only then is the vault replaced, as in the steps above. If the copy cannot be written, the
   vault is not touched.

The answer counts once, and only for the vault as it was when the question came up: a lock, another
change or a changed file on disk drops it. A crash while the copy is being written can leave an
empty file with its name; the vault is still the old one then, and the next upgrade uses a new name.

## When the folder cannot replace a vault safely

Some Android folders cannot rename files, and a vault on a desktop may be something other than an
ordinary file. Sandi does not rewrite a vault in place, because a crash halfway would destroy it.
The dialog **Unable to save this vault** (or **Unable to upgrade this vault**) offers **Save as a
copy**: choose another folder and a new name. Sandi writes the vault there with the change in it,
reads it back, and only then opens the copy and remembers it as the last vault. The original stays
as it was. **Cancel** or a failure goes back to the form.

## A lock during a save

A lock wins over a save that has not started to replace the file: the save stops, and the file
stays as it was. When the replacement has already begun it finishes, so the file is whole either
way, but the vault stays locked. Sandi cannot tell on the locked screen which of the two happened.
After the next unlock it says "The vault locked while a change was being saved. Check whether it is
there."

A lock never waits for the folder, which can be slow in Google Drive. The repository has two locks:
`io` is held while it works on vault files and `mu` only while it uses the session key, and locking
takes `mu` alone. The key is gone at once, or after the encryption that is running. The next unlock
waits until the write has ended, so it never reads a half-finished save.

## When a save fails

| Case | What happens |
|---|---|
| Changed on another device | The change waits in memory; the conflict dialog offers three choices ([conflicts](../features/conflicts.md)) |
| No permission, disk full, other write errors | "Could not save the vault. Your change is kept until the vault locks." The change stays in memory and is shown; if the vault locks first, it is lost and the user is told after the next unlock |
| The folder cannot replace the vault safely | Nothing is written; Sandi offers [Save as a copy](#when-the-folder-cannot-replace-a-vault-safely) |
| The vault would pass 64 MiB | "The vault would be larger than 64 MB"; the form stays open |
| Nothing was written, such as a file that could not be read before the write | The message for that error. The change is dropped and the form stays open, so saving again applies it once, not twice |

An edit dates the item with this device's clock, but never before the item's creation time:
another device's clock may have been ahead, and the [file format](../vault-format.md) refuses an
item updated before it was created.

## Conflict choices

| Choice | What is written |
|---|---|
| Reload theirs | Nothing. Their file is read again and the waiting change is dropped; the user is told which change |
| Keep mine | This device's version, over theirs. Their bytes go to `.bak` |
| Save mine as a copy | A new file `<name> (conflict YYYY-MM-DD HHMM).sandi` next to theirs, keeping the vault's own extension (or none) (with ` 2`, ` 3`… if taken). The copy becomes the open vault and the device's last vault. Their file is untouched |

**Keep mine** asks when the open vault or the file on disk is from version 1 or 2. If it replaces a version 1 or 2 file, it keeps a separate `.pre-v3-` copy. **Save mine as a copy** asks when the open vault was older and writes a new version 3 file. **Cancel** returns to the conflict choices.
