# Proposed vault format, version 3

[Versions 1 and 2](../../../docs/vault-format.md) · [Layout](../diagrams/vault-format.html) · [Reasons](../research.md#r3--older-formats-are-read-never-written)

Version 3 is proposed until the release that contains it. Until then it may change in place. All integers are big-endian.

## Unchanged

The 80-byte header, its bounds, Argon2id, XChaCha20-Poly1305, the header as associated data, a new salt and nonce on every
save, padding to 1,024 bytes, and the file limit of 64 MiB. Only the version number at offset 8 is `3`.

## Payload

Offsets 0–10 are as before, with payload version `3`.

| Offset | Size | Field | Rule |
| ---: | ---: | --- | --- |
| 11 | 4 | item count | 0–10,000 |
| 15 | 2 | folder count | 0–100 |
| 17 | … | folders | below |
| … | … | items | below |
| … | … | padding | zero bytes to the next multiple of 1,024, never a full block |

**Folder**

| Size | Field | Rule |
| ---: | --- | --- |
| 16 | ID | unique, not all zero |
| 2 + n | name | UTF-8, 1–50 characters, unique without regard to case |

**Item**

| Size | Field | Rule |
| ---: | --- | --- |
| 16 | ID | unique among items |
| 8 + 8 | created, updated | signed Unix milliseconds, updated ≥ created |
| 16 | folder | the ID of a folder above, or all zero |
| 2 + n | title | UTF-8, 1–200 characters |
| 4 + n | URL | UTF-8, 0–2,048 characters |
| 4 + n | notes | UTF-8, 0–10,000 bytes |
| 1 | credential count | 1–20 |
| … | credentials | below, in the user's order |

**Credential**

| Size | Field | Rule |
| ---: | --- | --- |
| 16 | ID | unique among all credentials of the vault |
| 1 | kind | 1 login, 2 secret text, 3 secret file |
| 2 + n | name | UTF-8, 0–200 characters. Empty means the default name of the kind. |
| … | body | one row below |

| Kind | Body |
| --- | --- |
| 1 | 4 + n username (0–200 characters), 4 + n password (0–1,024 bytes of any value) |
| 2 | 4 + n text (UTF-8, 1–65,536 bytes) |
| 3 | 4 + n file name (UTF-8, at least 1 byte, no `/` or zero byte), 4 + n content (1–262,144 bytes of any value) |

## Reader

1. Check the signature, the bounds and the version. Above 3 gives `VAULT_NEWER_VERSION`, 0 is damaged.
2. Decrypt and authenticate, then require the payload version to equal the header version.
3. Read version 1, 2 or 3 with its own grammar into the same model. Seal each secret as soon as it is read.
4. Any broken rule gives `VAULT_WRONG_PASSWORD_OR_DAMAGED` and no part of the vault.

The reader does **not** check that a URL is a web address or that a folder name is not reserved. Such rules may change, and a vault must still open.
Check every length against the remaining bytes and its limit before using it, and reserve no memory from a count alone.

| Version 1 or 2 | Becomes |
| --- | --- |
| Entry ID, times, title, URL, notes | The same values on the item, No folder |
| Entry ID again, kind, body | The item's only credential, with an empty name |
| Settings | The same |

Nothing in this step changes a value. URLs are cleaned only in the copy that a save writes.

## Writer

- Write version 3 only. No code of the app can write version 1 or 2.
- Work out the padded size from the sealed lengths, with 64-bit numbers, before reserving memory or deriving a key.
- An item with one login takes 86 bytes plus its content, against 51 in version 2 ([capacity](../research.md#r13--capacity)).

## Upgrade

| Step | Rule |
| --- | --- |
| Ask | By the [table in R4](../research.md#r4--when-to-ask-for-the-upgrade), with every URL text that will be removed and the title of its item |
| Keep | Before replacing a version 1 or 2 file, write its exact bytes to `<name>.pre-v3-<date>-<time>.bak` and read them back. If this fails, change nothing. |
| Replace | Atomic, after checking again that the file on disk is still the one that was checked |
| Never | On open, on reload, on a dated backup, or without an answer. Never back to an older version. |

Sandi 0.3.0 answers a version 3 vault with `VAULT_NEWER_VERSION` and changes nothing. It opens the kept copy.

## Fixtures

`vault-v1.sandi` and `vault-v2.sandi` stay byte for byte. Add `vault-v3.sandi` when the format is final: two folders, one of them empty,
an item with all three kinds, an item with one unnamed credential and one without a folder. Its SHA-256 is pinned like the others.
