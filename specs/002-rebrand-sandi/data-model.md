# Data Model: Rebrand to Sandi

No entity gains or loses a field. What changes is how a vault file is recognised and named.
Full byte layout: [docs/vault-format.md](../../docs/vault-format.md) (updated by this feature);
picture: [diagrams/vault-format.html](diagrams/vault-format.html).

## Vault file header (80 bytes, plaintext, used as AAD)

| Offset | Size | Field | Before | After |
|---|---|---|---|---|
| 0 | 8 | signature | the old name, ASCII, NUL-padded | `SANDI\0\0\0` (`53 41 4E 44 49 00 00 00`) |
| 8 | 2 | format version | 1 | 1 (never released, so redefined in place) |
| 10–79 | 70 | header length, KDF, cipher, salt, nonce | unchanged | unchanged |

**Validation (reader rules, in order; only the first changes)**

1. Shorter than 8 bytes, or the first 8 bytes are not the Sandi signature → `VAULT_NOT_SANDI`.
   The file is not read further and never written.
2. Every later rule (version, header length, KDF bounds, size, authentication) is unchanged.

Because the header is the AAD, a file whose signature was edited to look like Sandi's still
fails authentication: the signature is a label, not a key.

## Vault file name

| Rule | Value |
|---|---|
| Default for a new vault | `Passwords.sandi` |
| Typed name without a dot | `.sandi` appended |
| Typed name with a dot | kept as typed |
| Existing vault on save | name unchanged |
| Conflict copy | `<base> (conflict YYYY-MM-DD HHMM[ n])<ext>`, `<ext>` = the original's extension, possibly empty |
| Backup | `<name>.bak` |
| Recognised as a vault by | signature only, never by name |

## App identity

| Field | Value | Effect |
|---|---|---|
| App ID | `io.github.herryg91.sandi` | The OS stores preferences (last vault, nothing secret) under it; a new ID starts empty |

## State transitions

Unchanged from 001 ([vault states](../001-vault-basics/diagrams/vault-states.html)). A file with
any signature other than Sandi's never leaves "no vault".
