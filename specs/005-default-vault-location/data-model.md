# Data model · Vault locations on macOS

[Plan](plan.md) · [UI](contracts/ui.md) · [Storage](contracts/operations.md)

A folder here is a filesystem directory. The folders *inside* a version 3 vault
are unaffected. There is no schema change, migration, scan of previously used
vaults or new preference key.

## Values and owners

| Value | Fields and identity | Owner and lifetime |
| --- | --- | --- |
| Suggested parent | Absolute home plus the single child `.sandi`, or absent if home is unknown | Derived afresh on entering Create. It can name a missing directory. |
| Confirmed destination | Optional parent URI and full leaf name, initially `Passwords.sandi` | One Create form. Only **Use this file** replaces the pair. |
| Dialog draft | Copy of parent, editable stem and constant suffix `.sandi` | One Change dialog. No password, file handle or preference. |
| Open chooser | Start URI, viewed directory, available shortcut, list generation and entries identified by URI | A single Open vault action. Discard on close or screen change. |
| Last picked folder | Existing `App.lastFolder`, a listable URI | Successful desktop picker selection for this session. Browsing, reset and selection of a proposed missing path do not set it. |
| Active location | `vault.Location`, an escaped absolute `file:` URI | Supplied to Access on explicit create or file selection. The session remains subject to the existing lock rules. |
| Last vault | Existing `preference.KeyLastVault` string | Updated by Access on successful creation or unlock only. |

Two files named `Passwords.sandi` in different parents are distinct. Compare
the selected directory's clean absolute path to the derived default, never a
string prefix, basename, display abbreviation or file extension. The filesystem
decides collisions, including case and Unicode equivalence on the volume.
Preserve spelling for display. Never lowercase a whole path.

## Validation

1. A known home is a nonempty absolute path. No working-directory fallback.
   If there is no known home, keep the filename and ask for a parent.
2. Trim surrounding whitespace from the editable stem. Strip repeated trailing
   `.sandi` tokens case-insensitively, trimming between tokens. Keep other dots,
   case, internal spaces and Unicode. Append one lowercase `.sandi` to the result.
3. Reject an empty stem, a path component of `.` or `..`, slash or NUL.
   Validate before joining. A slash typed as part of a name must never choose
   another directory. Ordinary filesystem errors such as excessive name length
   return to editing. Existing filenames are never normalized on Open.
4. Join one literal child to the selected parent. Convert the resulting local path
   to `vault.Location` exactly once. Use `~` only when displaying a path under
   the user's home. The URI round trip must preserve literal percent sequences.

| Edited text | Leaf on confirmation |
| --- | --- |
| `Personal`, `Personal.sandi` or `Personal.SANDI.sandi` | `Personal.sandi` |
| `Work.2027` | `Work.2027.sandi` |
| `Team #1 %20` | `Team #1 %20.sandi` |
| Blank, `.sandi` alone, `../other` | No confirmation |

## Transitions

| Event | Form or chooser | Disk and remembered vault |
| --- | --- | --- |
| Create new vault | Start with suggested parent and usual name, independent of picker history | Unchanged |
| Change, then edit | Work on a copy. Choosing a folder changes only the draft parent. Cancelling the picker keeps the draft. | Unchanged |
| Use default folder | Replace only the draft parent. Keep the name. Hide the reset button. | Unchanged, even when the directory is missing |
| Cancel dialog / Back from form | Restore the confirmed pair / discard the form | Unchanged |
| Use this file | Commit a valid pair to the form | Unchanged |
| Create vault | Freeze the pair for one request. Check password rules before publication. | See [failure boundaries](contracts/operations.md#failure-boundaries) |
| Success | Open the new session if still current | Verified vault at the exact path, then remember it |
| Open vault / Sandi folder | Start from picker history / navigate to the hidden directory | Directory reads only |
| Select file | Inspect exactly that URI, then show Unlock on a valid header | No preference update until successful unlock |
| Relaunch | Offer the last successful location, including an old or custom path | No automatic search, move or replacement |

The existing [vault format](../../docs/vault-format.md), adjacent backup,
upgrade copies and [lock behavior](../../docs/howitwork/auto-lock.md) stay in force.
