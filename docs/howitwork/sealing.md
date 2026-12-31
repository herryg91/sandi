# Secrets in memory: sealing and process hardening

**Packages**: `internal/pkg/memseal`, `internal/pkg/hardening` · **Why**: [research R6, R21](../../specs/001-vault-basics/research.md)

## In plain words

While the vault is unlocked, its passwords, notes, secret texts, files and file names stay encrypted in memory too. Each one is
opened only for the moment it is needed (copy, reveal, save), into memory the system may not
swap to disk, and is zeroed right after. The key that seals them is random, lives only while
the vault is unlocked, and is destroyed on lock.

## The session key (`memseal.Box`)

- `memseal.New()` draws a random 32-byte key into a page of its own:
  - Linux and Android: `mmap`, `mlock`, and `MADV_DONTDUMP` so it never appears in a core file;
  - macOS: `mmap` and `mlock`;
  - Windows: `VirtualAlloc` and `VirtualLock`.
- `Destroy()` zeroes the page and returns it to a pool. Pages stay mapped and zeroed rather than
  freed, so the memory is never handed back holding a key.

## Sealed secrets and their owner

- `Seal(plain, owner)` encrypts with XChaCha20-Poly1305 under the session key:
  `nonce (24) ‖ ciphertext ‖ tag (16)`.
- The **owner** is the associated data. For notes it uses the item's 16-byte ID. For a password,
  text, file name or file it uses the credential's ID. Both append the field name. The master
  password's owner is `master`.
- A sealed value opens only for its own ID and field. When versions 1 and 2 are read, the item and its
  single credential get the same ID. Their distinct field names preserve the separation.
- After a lock, a sealed value kept from before does not open, because the key is gone (T75).

## Opening for a moment

- `WithLocked(n, fn)` lends a locked buffer, for example for the whole decrypted payload while
  the file is decoded. If the system refuses to lock more memory, it falls back to ordinary
  memory and still zeroes it. Android lets an app lock 64 KB in all, less than one large secret file.
- `Use(sealed, owner, fn)` opens into such a buffer, calls `fn`, then zeroes it.
- `Open(sealed, owner)` returns an ordinary slice that the caller zeroes. Reveal, Copy and Download use it.
- `WipeAEAD` zeroes the copy of the key that the cipher library keeps. It first checks, at run
  time, that the copy is where it expects; if the library changes, the test fails. It also
  overwrites the processor's vector registers: they still hold the last blocks of the plaintext, and
  the system copies them to memory whenever a signal arrives.

## One secret at a time

- **Reveal** and **Copy** open one field of one credential. Opening an item opens its notes, never a secret.
- Moving, ordering and renaming reuse the sealed values as they are. A merge opens the notes of the items to join them, and
  no password, text or file.
- The app keeps one reference to what is readable on screen. Revealing, **Show** in a form and **Generate** first clear the
  one before.

## Copies outside Sandi's control

Fyne's text fields, labels and clipboard use Go strings, which cannot be zeroed. These are all of them
([spec 001](../../specs/001-vault-basics/contracts/usecases.md),
[spec 003](../../specs/003-add-secret-types/contracts/ui.md)):

| | Where | Until |
|---|---|---|
| S1 | the master password fields: Create, Unlock and Download | right after they are used, Cancel or a lock |
| S2 | a revealed password | Hide, leaving the item or a lock |
| S3 | each credential's password and secret text fields, with their undo steps and pasted or typed edits | Save, Cancel or a lock |
| S4 | a generated password, a revealed secret text | Hide, leaving or a lock |
| S5 | notes, in the details and in the form | leaving or a lock |
| S6 | the clipboard, and on Android its Java string | the timed clear, a lock or quitting |
| S7 | file names: the picker's answer, the details, the name field of a download | the end of the transfer, leaving or a lock |

The bytes of a file never become a string. Cleared means that Sandi lets go of the string and blanks the
field. Go gives the memory to something else later, and cannot zero it.

On Android the keyboard does not type into Fyne's own hidden field but into `SecureInput`, which hands
over UTF-8 bytes. Those are zeroed after the edit. The keyboard app itself still sees what is typed.

## Process hardening (`hardening.Apply`, at start)

| System | What it sets | What it stops |
|---|---|---|
| Linux, Android | `PR_SET_DUMPABLE = 0`, `RLIMIT_CORE = 0` | other processes of the same user reading `/proc/<pid>/mem` or attaching a debugger; core dumps |
| macOS | `RLIMIT_CORE = 0` (release builds also use the hardened runtime) | core dumps; debugger attach for signed release builds |
| Windows | a process DACL that grants full access to SYSTEM and limited access to the owner, without memory read or write | generic memory scrapers of the same user |

**Limits**: malware running as administrator or root, a kernel driver, or a rooted phone can
still read memory. On Windows, malware aimed at Sandi can change the DACL back. See
[threat-model.md](../threat-model.md#not-covered).
