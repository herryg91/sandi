# Vault file format, version 1

The format of a `.sandi` file as Sandi writes and reads it today. Code:
`internal/pkg/cryptobox/header.go` (header, encryption) and
`internal/domain/vault/repository/vault_repository/codec.go` (payload). Fixture:
`testdata/vault-v1.sandi`. Diagram:
[specs/001-vault-basics/diagrams/vault-format.html](../specs/001-vault-basics/diagrams/vault-format.html).

A vault is one file, by convention named `<name>.sandi`. All integers are **big-endian**
and unsigned unless stated otherwise. The file is an 80-byte plaintext header followed by one
authenticated ciphertext.

```text
┌──────────────── header (80 bytes, plaintext, = AAD) ────────────────┐┌── ciphertext ──┐
│ sig.  │ ver │ hlen │ kdf │ mem │ iter │ par │ slen │ salt │ ciph │ nonce ││ payload │ tag │
└──────────────────────────────────────────────────────────────────────┘└────────────────┘
```

## Header

| Offset | Size | Field | v1 value | Reader rule |
|---:|---:|---|---|---|
| 0 | 8 | signature | `53 41 4E 44 49 00 00 00` (`SANDI\0\0\0`) | different, or file shorter than 8 bytes → `VAULT_NOT_SANDI`; the file is not read further |
| 8 | 2 | format version | `1` | greater than 1 → `VAULT_NEWER_VERSION`; 0 → damaged |
| 10 | 2 | header length | `80` | for v1 it must be exactly 80, else damaged |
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
- The largest file accepted is 64 MiB; a bigger file is damaged.

## Payload (plaintext after decryption)

| Offset | Size | Field | Rule |
|---:|---:|---|---|
| 0 | 2 | payload version | `1` |
| 2 | 4 | auto-lock, seconds | 60–3,600, a multiple of 60 |
| 6 | 2 | clipboard clear, seconds | 10–30 |
| 8 | 2 | generator length | 8–128 |
| 10 | 1 | generator flags | bit 0 upper, bit 1 lower, bit 2 digits, bit 3 symbols; at least one set; bits 4–7 zero |
| 11 | 4 | entry count *N* | 0–10,000 |
| 15 | … | *N* entries | below |
| … | … | padding | zero bytes up to the next multiple of 1,024 bytes; must be all zero |

**Entry**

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

- A payload that breaks any rule after successful decryption is treated as damaged. That can
  only come from a bug, because the AEAD already proved the bytes came from a writer holding the
  key.
- The padding hides the exact size of the entries, to within 1 KiB.

## Writer rules

- **Every save**:
  - draw a new salt and a new nonce from `crypto/rand`, and run the KDF again ([research R5](../specs/001-vault-basics/research.md));
  - save atomically, and keep the previous file as `<name>.sandi.bak` ([research R8](../specs/001-vault-basics/research.md)).
- Write parameters no lower than the v1 values above. Raising them for new vaults is allowed
  within the reader bounds.

## Compatibility

- A reader of version *v* opens every version ≤ *v* (Principle V). Every released version keeps
  a fixture in `testdata/` (`vault-v1.sandi`, master password `test-only-not-a-real-password`)
  that must keep opening.
- Changing any field, algorithm or bound means: a new format version, this document updated, a
  new fixture, and a migration test (Development Workflow).
