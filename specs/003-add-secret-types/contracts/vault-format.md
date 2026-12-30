# Proposed vault contract · version 2

[Released v1](../../../docs/vault-format.md) · [Layout](../diagrams/vault-format.html) · [Decision](../research.md#r1--version-policy-and-capacity)

This is the proposed reader and writer contract for feature 003. The released
fixture stays byte-for-byte unchanged. Update the public format document,
migration tests and release notes in the same implementation change as the codec.

## Envelope and reader dispatch

All integers are big-endian. Preserve the v1 signature, 80-byte header layout,
reader bounds, cipher, KDF and authenticated header. At offset 8 write the
selected u16 version, 1 or 2. Generate fresh salt and nonce on every logical
vault write using the existing approved libraries and parameters. Copies of an
already saved encrypted file preserve its bytes. No type, filename or per-entry
index appears outside the ciphertext.

1. Bound the complete input to 67,108,864 bytes, rejecting an additional byte.
   Use the existing signature and header errors. Reject version zero as damaged.
   Versions above 2 return `VAULT_NEWER_VERSION` without decoding.
2. Authenticate before trusting any payload field. Require the inner u16 at
   offset 0 to match the authenticated version. Route v1 to the old grammar,
   mapping all entries to Login. Route v2 to the layout below. Reload follows
   the same dispatch. No speculative fallback.
3. Reject invalid lengths, unknown tags, invalid UTF-8 where required, invalid
   settings, duplicates, invalid timestamps, over-limit counts, trailing data
   or bad padding. For structural damage, tampering or wrong password return
   `VAULT_WRONG_PASSWORD_OR_DAMAGED` with no partial session or entries.
   Keep existing signature and unsupported-version handling distinct.

## Version 2 payload

Bytes 0–14 use [the existing settings header](../../../docs/vault-format.md#payload-plaintext-after-decryption)
with payload version 2. Offsets 2, 6, 8, 10 and 11 remain auto-lock seconds,
clipboard seconds, generator length, generator flags and entry count.
Parse exactly that many records. `bytesN` means a uN byte length followed by
exactly that many bytes. UTF-8 length prefixes count bytes even for fields
with a separate code-point limit.

| Order | Field | Encoding and validation |
| --- | --- | --- |
| 1 | ID | 16 raw bytes, unique in the vault |
| 2 | Created, updated | Two signed i64 Unix millisecond timestamps, updated ≥ created |
| 3 | Kind | One byte, 1 Login, 2 Secret Text, 3 Secret File |
| 4 | Title | bytes16, 1–200 UTF-8 code points, at most 800 bytes |
| 5 | Notes | bytes32, 0–10,000 valid UTF-8 bytes |
| 6 | Matching body | Exactly one of the rows below, in listed order |

| Kind | Body | Fixed bytes per record including all length prefixes |
| --- | --- | --- |
| 1 | URL bytes32, username bytes32, password bytes32. URL and username are UTF-8, at most 2,048 and 200 code points. Password is opaque, 0–1,024 bytes. | 51 |
| 2 | Text bytes32, 1–65,536 valid UTF-8 bytes. Preserve all whitespace. | 43 |
| 3 | Original leaf name bytes32, nonempty UTF-8, no NUL or source path. File bytes32, 1–262,144 arbitrary bytes. | 47 |

Take the provider's leaf name only. A source leaf that cannot safely be reused
on the destination platform remains display data. Require an edited safe name
there. Never interpret a stored name as a path. No compression, encoded text
wrapper or duplicate stored size. A u32 length must fit the remaining plaintext
and the field limit **before** conversion to a platform index or allocation.

## Byte budget

For each record add its fixed bytes plus actual unsealed field lengths.
Use 52 fixed bytes for v1 with the original field order. Validate sealed
overhead before subtraction. Use checked 64-bit operations and stop early
on overflow or an impossible candidate. Count replaced or deleted records
only in their final form.

- `raw = 15 + sum(record sizes)`
- `padded = ceil(raw / 1024) × 1024`, including zero extra bytes when aligned.
  Append exactly 0–1,023 zero bytes.
- `file = 80 + padded + 16 ≤ 67,108,864`. The greatest valid padded length is
  67,107,840. One extra raw byte at that boundary yields a 67,108,960-byte
  file and must fail. Check before allocating and again before encryption.

## Version selection and migration

| Operation | Output and protection |
| --- | --- |
| Create | v2, exclusive new file |
| Open, reload or dated backup | Preserve the observed version. Opening causes no migration. |
| Save Login or settings on v1 | v1 while all records still fit its schema |
| First non-login save on v1 | Prompt before writing. Decline leaves the original untouched. Approval permits exactly this operation. |
| Any later save from v2 | v2 even after deleting the last non-login |
| Unsafe storage for either version | Stop the save. Offer [Save as a copy](operations.md#save-as-a-copy) in another folder. Use the same target version rules and leave the original intact. |
| Conflict | Reload adopts theirs. A new copy uses the candidate's target version and retains the source. Keep mine must also check the actual target version. Never silently downgrade a competing v2 vault. |

When replacing v1 with v2, create a unique encrypted sibling such as
`<vault>.pre-v2-<timestamp>.bak` without overwriting anything. Use a safe
short fallback name and collision suffix if necessary. Copy the validated
source bytes, flush, close and compare a bounded read-back with the source
fingerprint. Keep this sibling independent from `.bak` rotation and disclose
its location in the unlocked upgrade result. Recheck the working revision
before publish. Fail closed if safe publication or retention is unavailable.

For Keep mine, require the same consent and preservation for a competing
v1 destination. An unrecognized, missing or unverifiable target cannot
stand in for an authenticated v1 backup. Offer a separate new copy with
explicit consent and leave the target untouched. If a v1 session's original
has already disappeared, do not claim to have archived it. A separate copy
creates a new vault and never upgrades a missing source in place.

For **every** save, including v1 Login edits, settings, Keep mine and
upgrades, check storage capabilities before touching existing files.
Write a temporary encrypted file in the same folder, flush and publish by
atomic replacement on desktop or the recoverable Android rename journal
with exact-name checks. Never rewrite an existing vault in place. Require
the same safe storage capabilities for new working copies. If publication
is uncertain after interruption,
inspect and recover a complete authenticated revision before retry. Keep
the independent v1 copy. No automatic second add or download.
