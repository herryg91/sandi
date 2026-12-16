# Secrets in memory: sealing and process hardening

**Packages**: `internal/pkg/memseal`, `internal/pkg/hardening` · **Why**: [research R6, R21](../../specs/001-vault-basics/research.md)

## In plain words

While the vault is unlocked, its passwords and notes stay encrypted in memory too. Each one is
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
- The **owner** is the associated data: the entry's 16-byte ID followed by the field name
  (`password` or `notes`). The master password's owner is `master`.
- A sealed value moved to another entry, or from Password to Notes, does not open (threat T74).
- After a lock, a sealed value kept from before does not open, because the key is gone (T75).

## Opening for a moment

- `Use(sealed, owner, fn)` opens into locked memory, calls `fn`, then zeroes it.
- `WithLocked(n, fn)` lends a locked buffer, for example for the whole decrypted payload while
  the file is decoded. If the system refuses to lock more memory, it falls back to ordinary
  memory and still zeroes it.
- `WipeAEAD` zeroes the copy of the key that the cipher library keeps. It first checks, at run
  time, that the copy is where it expects; if the library changes, the test fails.

## Copies outside OnePass's control

Fyne's text fields, labels and clipboard use Go strings, which cannot be zeroed. Each such copy is
named in [contracts/usecases.md](../../specs/001-vault-basics/contracts/usecases.md) (S1–S6):

- the master password field (S1): cleared right after Unlock or Create;
- a revealed or generated password (S2, S4): shown only until Hide, leave or lock;
- the form's password field (S3): cleared on save, cancel or lock;
- notes (S5);
- the clipboard (S6).

## Process hardening (`hardening.Apply`, at start)

| System | What it sets | What it stops |
|---|---|---|
| Linux, Android | `PR_SET_DUMPABLE = 0`, `RLIMIT_CORE = 0` | other processes of the same user reading `/proc/<pid>/mem` or attaching a debugger; core dumps |
| macOS | `RLIMIT_CORE = 0` (release builds also use the hardened runtime) | core dumps; debugger attach for signed release builds |
| Windows | a process DACL that grants full access to SYSTEM and limited access to the owner, without memory read or write | generic memory scrapers of the same user |

**Limits**: malware running as administrator or root, a kernel driver, or a rooted phone can
still read memory. On Windows, malware aimed at OnePass can change the DACL back. See
[threat-model.md](../threat-model.md#not-covered).
