# Encryption of the vault file

**Package**: `internal/pkg/cryptobox` · **Why**: [research R4, R5](../../specs/001-vault-basics/research.md) · **Byte layout**: [vault-format.md](../vault-format.md)

## In plain words

The vault is one file. The first 80 bytes, the header, are plain: they say "this is a Sandi
vault" and hold the settings needed to turn the master password into a key. Everything after
the header is encrypted and sealed with a tag, so any change to any byte, header included, is
noticed.

## Steps

**Saving** (`cryptobox.Seal(payload, master)`):

1. Draw a new random 32-byte salt and a new random 24-byte nonce from `crypto/rand`. This
   happens on **every** save, so two saves of the same vault never look alike (threat T05).
2. Build the 80-byte header: signature `SANDI\0\0\0`, version 1, the Argon2id settings
   (64 MiB, 3 iterations, 4 lanes), the salt, the cipher id and the nonce.
3. Derive the key: `Argon2id(master password, salt, 64 MiB, 3, 4) → 32 bytes`.
4. Encrypt the payload with XChaCha20-Poly1305, using the whole header as associated data.
   Changing the header therefore breaks the tag, even though the header is not encrypted.
5. Zero the key, and zero the copy of it that the cipher keeps (`memseal.WipeAEAD`).

**Opening** (`cryptobox.Open(file, master, dst)`):

1. `ReadHeader` checks every header rule **before** any key work: signature, version, length,
   algorithm ids and the bounds on the Argon2id settings (64 MiB–1 GiB, 3–32 iterations,
   1–4 lanes). A doctored header can neither weaken the key derivation nor make the app
   allocate gigabytes (threats T13, T14).
2. Derive the key from the master password and the header's salt and settings.
3. Decrypt into `dst`, a buffer the caller keeps in locked memory, and check the tag.
4. Zero the key.

## What the user sees

- A wrong master password, a flipped bit, a cut or extended file, or a header from another vault
  all give the same message: "Wrong master password or damaged vault file" (FR-008).
- Exceptions: a file that does not start with the signature is "This file is not a Sandi vault",
  and a higher format version is "This vault needs a newer version of Sandi".
- The file holds no password hash. Each guess costs a full Argon2id run; on a current laptop one
  run takes about 35 ms and 64 MiB of memory.

## Tests

`TestKAT_Argon2id`, `TestKAT_XChaCha20Poly1305` (reference vectors), `TestHeader_*`,
`TestLeak_*`, `TestTamper_*`, `FuzzDecodeHeader`. See [threat-model.md](../threat-model.md).
