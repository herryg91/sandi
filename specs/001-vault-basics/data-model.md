# Data Model: Vault Basics (MVP)

**Plan**: [plan.md](plan.md) · **File layout**: [contracts/vault-format.md](contracts/vault-format.md)
· **Diagram**: [diagrams/vault-format.html](diagrams/vault-format.html)

There are two domains (Principle VIII):

- **`vault`** holds every entity that lives inside the encrypted file.
- **`preference`** holds the one device-local value that lives outside it.

## Domain `vault`

### Vault

| Field | Type | Rules |
|---|---|---|
| `Settings` | `Settings` | always present; defaults below |
| `Entries` | `[]Entry` | 0 to 10,000; the order is the order entries were added. The list is sorted by title in the UI |

The vault has no ID or name of its own: it is identified by its location (the file). The format
version lives in the file header, not in the entity.

### Entry

| Field | Type | Held as | Rules (FR-009, Edge Cases) |
|---|---|---|---|
| `ID` | `[16]byte` | plain | random on create (`crypto/rand`, through the repository); never changes |
| `Title` | `string` | plain in memory | required after trimming; 1–200 characters |
| `URL` | `string` | plain in memory | 0–2,048 characters; stored as typed, no validation of the scheme |
| `Username` | `string` | plain in memory | 0–200 characters |
| `Password` | `Secret` | **sealed** (research R6) | 0–1,024 bytes |
| `Notes` | `Secret` | **sealed** | 0–10,000 bytes |
| `CreatedAt` | `time.Time` | plain | UTC, set on create |
| `UpdatedAt` | `time.Time` | plain | UTC, set on each edit |

- `Secret` is an opaque value made by the repository. The domain cannot read it; only
  `IRepositoryVault.Reveal` opens it, into a `[]byte` that the caller zeroes.
- A `Secret` is bound to its owner, the entry's `ID` and the field (`Password` or `Notes`). It
  does not open under another owner (research R6).
- Lengths are counted in characters (runes) for text and in bytes for secrets.
- Duplicate titles are allowed.

### Settings

| Field | Type | Range | Default |
|---|---|---|---|
| `AutoLock` | `time.Duration` | 1–60 min, whole minutes | 5 min |
| `ClipboardClear` | `time.Duration` | 10–30 s, whole seconds | 30 s |
| `Generator.Length` | `int` | 8–128 | 20 |
| `Generator.Upper`, `.Lower`, `.Digits`, `.Symbols` | `bool` | at least one on | all on |

### Location

`Location` is a `string` URI: `file:///…` on desktop, `content://…` on Android. It names the
vault file. The backup is the same name plus `.bak`, in the same folder.

### Master password (input, never stored)

| Rule | Error |
|---|---|
| Two entries must be equal (`subtle.ConstantTimeCompare`) | `MASTER_PASSWORD_MISMATCH` |
| Level from `strength` must not be Weak (research R13) | `MASTER_PASSWORD_WEAK` + reason |
| No-recovery acknowledgement must be ticked | `MASTER_PASSWORD_NOT_ACKNOWLEDGED` |

It is held only as `[]byte`. Once the vault is open it stays **sealed** in the repository
(research R5, R6) and is zeroed on lock.

### Entry summary (read model for the list)

`ID`, `Title`, `URL`, `Username`. The list and search work only on this, so no secret is ever
matched or drawn on screen.

### Search rule (FR-013)

Each word of the query must appear, case-insensitively (`strings.ToLower`), in the entry's
title, URL or username. An empty query returns all entries. Results are sorted by title, then by
username.

## Domain `preference`

### Preference

| Field | Type | Rules |
|---|---|---|
| `LastVault` | location string (optional) | the location of the last vault that was unlocked; no content, no entry names |

It is stored in Fyne `Preferences` (research R16).

## Session states (the vault's life in the app)

These match [diagrams/vault-states.html](diagrams/vault-states.html) from the spec.

| State | Held in memory | Comes from | Goes to |
|---|---|---|---|
| **NoVault** | nothing | first start; "Vault file not found" | Locked (open or create) |
| **Locked** | location only | NoVault; Lock; auto-lock | Unlocked (correct password); NoVault (open another) |
| **Unlocked** | settings, entry summaries, sealed secrets, sealed master password, session key, file fingerprint | Locked; Create | Saving; Locked |
| **Saving** | the same, plus one save in progress (edits disabled) | Unlocked, after every change | Unlocked (saved); Conflict (fingerprint differs); Unlocked with an error (no permission or I/O error, change kept in memory) |
| **Conflict** | the same; the pending change is not saved | Saving | Unlocked (Reload theirs, Keep mine, Save mine as a copy) |

What each transition clears:

- **Lock** (any state except NoVault, also on quit):
  - zero the session key and the sealed master password;
  - drop the entries and summaries;
  - clear the clipboard (research R12);
  - discard any unsaved form, and report it after the next unlock (FR-022).
- **Reload theirs**: replace the entries with the file's, and report the dropped change.

## Validation errors at a glance

| Rule | Code | Message shown |
|---|---|---|
| Title empty | `ENTRY_TITLE_REQUIRED` | Title is required |
| Field too long | `ENTRY_FIELD_TOO_LONG` | `<Field>` can be at most `<n>` characters |
| Settings out of range | `SETTINGS_OUT_OF_RANGE` | `<Setting>` must be between `<min>` and `<max>` |
| No character type | `GENERATOR_NO_CHARSET` | Choose at least one character type |
| Length out of range | `GENERATOR_LENGTH_RANGE` | Length must be between 8 and 128 |

The full list of codes is in [contracts/errors.md](contracts/errors.md).
