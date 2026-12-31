# Files in and out of the vault

A form can hold several files. Each file credential has its own **slot**: a replacement, **Remove** or another type changes that
slot only, and leaving the form or a lock closes all of them. One approval to download is good for one file.

**Packages**: `internal/usecase/transfer`, `internal/domain/vault` (`upload.go`, `download.go`),
`internal/pkg/filestore` (`transfer*.go`), `scripts/android/TransferPicker.java` ·
**Why**: [spec 003 contracts](../../specs/003-add-secret-types/contracts/operations.md)

## In plain words

A secret file enters the vault as a copy: Sandi reads the whole file, encrypts it in memory, and
**Save** writes it with the rest of the vault. The original is not touched. A download goes the other
way and crosses the line that the vault draws: it makes an ordinary, readable file. So it needs the
master password again, never replaces anything, and either finishes or cleans up after itself.

## Upload

1. **Upload file** starts a request. The form gets a number, and a new credential gets its ID now, because
   the file is sealed for that ID.
2. The picker answers with a location. The answer counts only if the same form is still open, no
   newer request was made, and the vault was neither locked nor changed meanwhile.
3. The file is read once, from start to end, into one buffer of 256 KB and one byte: the size that the
   system reports is not trusted. A file that is empty, too large, not an ordinary local file, or that
   changed or broke off while it was read is refused.
4. The name and the bytes are [sealed](sealing.md), each for its own field, and the buffer is zeroed.
   Only the name and the size go back to the screen.
5. **Save** puts the sealed pair in the credential. Until then a refused or cancelled choice leaves the
   earlier one in place, and closing the form or a lock drops it.

## Download

1. The master password is compared, in constant time, with the one sealed at unlock, and the field is
   cleared. The vault must have no unsaved change and no conflict. This allows **one** download.
2. The user picks a folder and confirms the name. The stored name is suggested only if every system
   can use it: no path, no Windows device name, no trailing dot or space, no invisible marks that turn
   the reading direction.
3. **Download** uses the permission up before anything is written, also if it then fails.
4. A new file is made with an operation that fails if the name exists, also as a link. Names that
   the vault's own saves use are refused, in any letter case. On desktop only the user can read the
   file (mode `0600`).
5. The bytes are opened and written in parts of 16 KB. Before each part Sandi checks that the
   vault is still unlocked. At the end the file is flushed and closed, and only then is it reported
   as done. The buffer is zeroed on every path.

## When it stops half way

A lock, a full disk or any other error removes the new file, but only after checking that the file
under that name is still the one Sandi made, and then checks that it is gone. If someone replaced or
moved it, or the folder refuses, Sandi removes nothing and says that a file may remain. After a lock
that message waits until the app is in front, and names no file.

No lock of the vault is held while a picker is open or while bytes are read or written, so a lock
never waits for a slow disk.

## On Android

- `TransferPicker` is an activity of its own that other apps cannot start. It asks the system for one
  local document, or for a folder, and stays under Sandi's window until the file is read or written.
  Android ties the access to that activity, so the access ends when the activity does. The lasting
  access to the vault's folder is separate and is not touched.
- Only the device's own storage is accepted. Other providers are refused with a message.
- Before a picker's answer is used, the time in the background is checked: past 30 seconds the vault
  locks and the answer is dropped.
- The document provider picks another name when one is taken. The name is therefore checked before,
  and the new document must have exactly the name that was asked for; else it is removed again.
- If Android ends Sandi while the picker is open, the answer has no form to go to and is ignored.

## Limits

- The downloaded copy is outside Sandi's protection: other apps, backups and sync tools can read it.
- Removing a file does not erase it from the disk or from a sync tool's history.
- If Sandi is killed while it writes, a cut-short file stays behind.
