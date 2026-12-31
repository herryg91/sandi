# Vault file format, versions 1 through 3

The format of a `.sandi` file. Code:
`internal/pkg/cryptobox/header.go` (header, encryption) and
`internal/domain/vault/repository/vault_repository/codec.go` and `codec_old.go` (payload). Fixtures:
`testdata/vault-v1.sandi`, `vault-v2.sandi` and `vault-v3.sandi`. Diagram of the envelope:
[specs/001-vault-basics/diagrams/vault-format.html](../specs/001-vault-basics/diagrams/vault-format.html).
Why version 2: [spec 003, vault format](../specs/003-add-secret-types/contracts/vault-format.md).
Why version 3: [spec 004, vault format](../specs/004-folders-and-items/contracts/vault-format.md).

| Version | Holds | Written for |
|---|---|---|
| 1 | logins only | read-only |
| 2 | one login, secret text or secret file per record | read-only |
| 3 | items, credentials and folders | new vaults and saves |

All three versions use the same header layout and encryption. The payload follows the format version in the header.

A vault is one file, by convention named `<name>.sandi`. All integers are **big-endian**
and unsigned unless stated otherwise. The file is an 80-byte plaintext header followed by one
authenticated ciphertext.

```text
┌──────────────── header (80 bytes, plaintext, = AAD) ────────────────┐┌── ciphertext ──┐
│ sig.  │ ver │ hlen │ kdf │ mem │ iter │ par │ slen │ salt │ ciph │ nonce ││ payload │ tag │
└──────────────────────────────────────────────────────────────────────┘└────────────────┘
```

## Header

| Offset | Size | Field | Value | Reader rule |
|---:|---:|---|---|---|
| 0 | 8 | signature | `53 41 4E 44 49 00 00 00` (`SANDI\0\0\0`) | different, or file shorter than 8 bytes → `VAULT_NOT_SANDI`; the file is not read further |
| 8 | 2 | format version | `1`, `2` or `3` | greater than 3 → `VAULT_NEWER_VERSION`; 0 → damaged |
| 10 | 2 | header length | `80` | must be exactly 80, else damaged |
| 12 | 1 | KDF id | `1` = Argon2id v1.3 | anything else → damaged |
| 13 | 4 | Argon2 memory, KiB | `65536` (64 MiB) | 65,536–1,048,576, else damaged |
| 17 | 4 | Argon2 iterations | `3` | 3–32, else damaged |
| 21 | 1 | Argon2 parallelism | `4` | 1–4, else damaged |
| 22 | 1 | salt length | `32` | must be 32, else damaged |
| 23 | 32 | salt | random on **every save** | — |
| 55 | 1 | cipher id | `1` = XChaCha20-Poly1305 | anything else → damaged |
| 56 | 24 | nonce | random on **every save** | — |

"Damaged" means `VAULT_WRONG_PASSWORD_OR_DAMAGED`: the same error as a wrong password
(FR-008). The bounds are checked **before** running the KDF, so a doctored header can neither
downgrade the KDF nor make the app allocate gigabytes.

## Ciphertext

```text
key        = Argon2id(password = master password bytes, salt, memory, iterations, parallelism, 32)
ciphertext = XChaCha20-Poly1305.Seal(key, nonce, plaintext = payload, additionalData = header[0:80])
```

- The ciphertext runs from byte 80 to the end of the file and ends with the 16-byte Poly1305
  tag. The smallest valid file is 80 + 16 + 1,024 bytes.
- Any change to the header, the ciphertext or the tag fails authentication and gives
  `VAULT_WRONG_PASSWORD_OR_DAMAGED`.
- The largest file accepted is 64 MiB (67,108,864 bytes); a bigger file is damaged. The largest
  padded payload is therefore 67,107,840 bytes. A save that would pass it stops with
  `VAULT_CAPACITY_EXCEEDED` before the key is derived.

## Payload (plaintext after decryption)

| Offset | Size | Field | Rule |
|---:|---:|---|---|
| 0 | 2 | payload version | the header's format version, else damaged |
| 2 | 4 | auto-lock, seconds | 60–3,600, a multiple of 60 |
| 6 | 2 | clipboard clear, seconds | 10–30 |
| 8 | 2 | generator length | 8–128 |
| 10 | 1 | generator flags | bit 0 upper, bit 1 lower, bit 2 digits, bit 3 symbols; at least one set; bits 4–7 zero |
| 11 | 4 | record count *N* | 0–10,000 |
| 15 | … | records | layout depends on the version |
| … | … | padding | zero bytes up to the next multiple of 1,024 bytes; must be all zero |

### Entry in version 1

Every entry is a login.

| Size | Field | Rule |
|---:|---|---|
| 16 | ID | random; unique within the vault |
| 8 | created at | signed, Unix milliseconds, UTC |
| 8 | updated at | signed, Unix milliseconds, UTC, ≥ created at |
| 4 + n | title | length-prefixed UTF-8; 1–200 characters |
| 4 + n | URL | length-prefixed UTF-8; 0–2,048 characters |
| 4 + n | username | length-prefixed UTF-8; 0–200 characters |
| 4 + n | password | length-prefixed bytes; 0–1,024 |
| 4 + n | notes | length-prefixed UTF-8; 0–10,000 bytes |

### Entry in version 2

Every entry starts the same way, then the kind says which body follows.

| Size | Field | Rule |
|---:|---|---|
| 16 | ID | random; unique within the vault |
| 8 | created at | as in version 1 |
| 8 | updated at | as in version 1 |
| 1 | kind | 1 login, 2 secret text, 3 secret file; anything else is damaged |
| 2 + n | title | length-prefixed UTF-8; 1–200 characters |
| 4 + n | notes | length-prefixed UTF-8; 0–10,000 bytes |

| Kind | Body |
|---|---|
| 1 login | 4 + n URL (0–2,048 characters), 4 + n username (0–200 characters), 4 + n password (0–1,024 bytes) |
| 2 secret text | 4 + n text, UTF-8, 1–65,536 bytes |
| 3 secret file | 4 + n original file name, UTF-8, at least 1 byte, without `/` or a zero byte; 4 + n content, 1–262,144 bytes of any value |

A secret text is stored exactly as it was entered: line endings, tabs, blank lines and trailing
spaces included. A secret file stores no path, no source and no type, only its name and its bytes.

### Item in version 3

A folder count of 2 bytes, 0–100, follows the record count at offset 15. The folders come next, then the items.

| Size | Folder field | Rule |
|---:|---|---|
| 16 | ID | random, not all zero; unique among the folders |
| 2 + n | name | length-prefixed UTF-8; 1–50 characters; unique without regard to case |

| Size | Item field | Rule |
|---:|---|---|
| 16 | ID | random; unique among the items |
| 8 | created at | as in version 1 |
| 8 | updated at | as in version 1 |
| 16 | folder | the ID of a folder above, or all zero for no folder |
| 2 + n | title | length-prefixed UTF-8; 1–200 characters |
| 4 + n | URL | length-prefixed UTF-8; 0–2,048 characters |
| 4 + n | notes | length-prefixed UTF-8; 0–10,000 bytes |
| 1 | credential count | 1–20 |
| … | credentials | in the user's order |

| Size | Credential field | Rule |
|---:|---|---|
| 16 | ID | random; unique among all credentials of the vault |
| 1 | kind | as in version 2 |
| 2 + n | name | length-prefixed UTF-8; 0–200 characters; empty stands for the default name of the kind |
| … | body | as in version 2, but a login has no URL, which belongs to the item |

The reader does not check that a URL is a web address, or that a folder name is one the app would accept today.
Such rules may change, and the vault must still open.

Reading version 1 or 2 creates one item and one credential per record. They share the old record's ID.
The item keeps its title, URL, notes and timestamps. The credential keeps its original kind and body.

### Rules for all versions

- A payload that breaks any rule after successful decryption is treated as damaged. That can
  only come from a bug, because the AEAD already proved the bytes came from a writer holding the
  key.
- The padding hides the exact size of the entries, to within 1 KiB.

## Writer rules

- **Every save**:
  - draw a new salt and a new nonce from `crypto/rand`, and run the KDF again ([research R5](../specs/001-vault-basics/research.md));
  - save atomically, and keep the previous file as `<name>.sandi.bak` ([research R8](../specs/001-vault-basics/research.md)).
- Write parameters no lower than the values above. Raising them for new vaults is allowed
  within the reader bounds.

## Compatibility

- A reader of version *v* opens every version ≤ *v* (Principle V). Every released version keeps a fixture in
  `testdata/` (`vault-v1.sandi`, `vault-v2.sandi`, `vault-v3.sandi`, master password `test-only-not-a-real-password`)
  that must keep opening. The fixtures are frozen: a test pins their SHA-256 and no code writes them.
- Opening, reloading and backing up keep the file version. Sandi asks before the first save of
  a version 1 or 2 vault. Before replacing that file, it keeps its bytes as
  `<name>.pre-v3-<date>-<time>.bak`. [How upgrades save](howitwork/save.md#upgrading-an-older-vault)
- Sandi 0.3.0 and earlier answer a version 3 vault with `VAULT_NEWER_VERSION`.
- A released format change requires a new version, this document updated, a new fixture, and a migration test.
