# Save

**Packages**: `vault_repository`, `internal/pkg/filestore` · **Why**: [research R8–R10](../../specs/001-vault-basics/research.md)

Every change (add, edit, delete, settings) is saved at once. There is no Save button for the vault.

For independent dated copies, see [How vault backup works](backup.md).

## Steps

1. **Check the file is still ours**: the file on disk is read and its SHA-256 compared with the
   fingerprint taken at the last open or save. If it differs, or the file is gone, the save stops
   with "This vault was changed on another device" and the conflict dialog opens.
2. **Encode** the payload into locked memory, opening one secret at a time, and pad it with zeros
   to the next multiple of 1,024 bytes.
3. **Encrypt** with a fresh salt and nonce ([encryption](encryption.md)).
4. **Write atomically** (desktop):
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
   step; a different name fails the save. A folder that cannot rename gets the fallback: the
   `.bak` is written in full first, then the vault is rewritten in place.
5. **Keep the new fingerprint.**

A crash at any point leaves either the old vault or the new one, plus a good `.bak`. The test
`TestCrash_InterruptedSaves` kills a saving process 100 times at random moments and opens the
vault after each kill.

On Android, a crash after step 3 leaves no vault and a whole `.tmp`. Opening the vault finishes
the rename first, when the `.tmp` has a vault header; a cut-short `.tmp` is never used.
`TestJournal_CrashAfterEachStep` stops the journal after each step against a fake folder and
checks that the vault opens with the old or the new version.

## When a save fails

| Case | What happens |
|---|---|
| Changed on another device | The change waits in memory; the conflict dialog offers three choices ([conflicts](../features/conflicts.md)) |
| No permission, disk full, other write errors | "Could not save the vault. Your change is kept until the vault locks." The change stays in memory and is shown; if the vault locks first, it is lost and the user is told after the next unlock |
| Nothing was written, such as a file that could not be read before the write | The message for that error. The change is dropped and the form stays open, so saving again applies it once, not twice |

An edit dates the entry with this device's clock, but never before the entry's creation time:
another device's clock may have been ahead, and the [file format](../vault-format.md) refuses an
entry updated before it was created.

## Conflict choices

| Choice | What is written |
|---|---|
| Reload theirs | Nothing. Their file is read again and the waiting change is dropped; the user is told which change |
| Keep mine | This device's version, over theirs. Their bytes go to `.bak` |
| Save mine as a copy | A new file `<name> (conflict YYYY-MM-DD HHMM).sandi` next to theirs, keeping the vault's own extension (or none) (with ` 2`, ` 3`… if taken). The copy becomes the open vault and the device's last vault. Their file is untouched |

There is no automatic merge.
