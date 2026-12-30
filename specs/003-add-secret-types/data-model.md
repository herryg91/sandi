# Data model for typed entries

[Plan](plan.md) · [Wire format](contracts/vault-format.md) · [Operations](contracts/operations.md)

## Persisted values

One Vault owns Settings and an ordered sequence of 0–10,000 entries.
The active repository session records the authenticated format separately.
The Entry ID, creation time and kind do not change on edit. Preserve entry
order on round trips. List ordering is a projection.

| Value | Required invariants |
| --- | --- |
| Entry | Unique 16-byte ID, created and updated UTC milliseconds, updated ≥ created, Kind, Title, Notes, exactly one matching body |
| Title | Trim on user submission. Require 1–200 Unicode code points. Preserve stored titles during migration. Duplicates allowed. |
| Notes | Optional valid UTF-8, 0–10,000 bytes. Sealed in memory for all kinds. |
| Login | Optional URL up to 2,048 code points and username up to 200, valid UTF-8. Optional opaque password up to 1,024 bytes. Retain existing login generator rules. |
| Secret Text | `Secret Text.value` is required, valid UTF-8 of 1–65,536 bytes. Spaces alone count. No trimming, newline conversion, normalization or line splitting. |
| Secret File | Required original leaf name and 1–262,144 opaque bytes. Store no directory, provider URI, MIME inference or external reference. Derive size from content. |
| Settings | Preserve auto-lock 1–60 whole minutes, clear timeout 10–30 seconds, generator length 8–128 and nonempty enabled sets. |

Use a closed `EntryKind` with explicit stable wire tags. Reject unknown values
and mixed bodies at the domain boundary. Map absent type to Login only in
the v1 reader. Make default Login creation explicit in the form and existing
Go constructors. New add input requires the matching body for Text or File.
For updates, distinguish **keep** from **replace**. An untouched or empty
replacement field means keep the saved value. A nonempty invalid password
or text replacement blocks Save until corrected or cleared. A rejected file
never becomes a draft. Save uses the latest accepted draft, otherwise it
keeps the stored file on edit or stays disabled on add. No operation changes
a saved kind. All fields and limits above apply again on write.

### Memory and projections

| Representation | Owner and lifetime |
| --- | --- |
| `vault.Entry` | Vault session. Retain existing login metadata. Use immutable `vault.Secret` envelopes for password, notes, text, filename and file data. Bind each to ID plus distinct owner bytes `password`, `notes`, `text`, `filename` or `file`. Preserve `master` as separate owner. |
| `EntrySummary` | ID, kind, title, login URL and username only. Build a case-insensitive all-words search from just these display fields, excluding ID and kind. Keep the existing stable title then username ordering. |
| `EntryView` | Summary, timestamps, notes and applicable action availability. File adds the display name and actual size only. No body. Clear display buffers after binding and clear widgets on leave. |
| `EntryInput` | One form submission. Common fields, explicit kind and keep/replace intent. Borrow byte slices for text or password or a file draft ID. Caller wipes input bytes after the call, including errors. |
| `FileDraft` | One live staged selection per editor. Session generation, revision, editor ID, selected entry ID (reserved on add), request sequence, sealed name/body, byte count. The UI receives an opaque ID and display metadata. |
| `DownloadRequest` | One pending approval per session, bound to generation, revision, entry ID, cancellation context and unique request ID. No password, body or path. |
| `UpgradeRequest` | Single-use pending sealed candidate, triggering action, source and target versions, source fingerprint, generation and revision. For conflict, include choice and observed competing fingerprint. |
| Repository session | Location, active format, saved ciphertext fingerprint, sealed master and session box. File identity, draft IDs and approvals are never persisted as vault fields. |

A file selection opened for an add reserves the final ID once. Check uniqueness
again at commit. On edit, seal under the existing ID. Use separate owners for the
two fields. Stage both together, with bounded size computed from the actual
read. The sealed body length less `memseal.Overhead` must match that size.
Never unseal a body to list, count bytes or validate capacity.

## State transitions

Retain `NoVault → Locked → Unlocked` and the existing Saving and Conflict states.
Pending operations are subordinate to one unlocked generation.

| Trigger | Result |
| --- | --- |
| Add or edit | Create a form lifetime. A type switch with populated type-specific fields asks first. Decline preserves everything. Confirm drops only type-specific content. |
| Begin selection | Issue a fresh sequence number. Keep any previously accepted draft available until a complete valid selection commits. |
| Cancel, rejected selection, late result or read error | Close resources. Drop just that attempt. Preserve the prior draft ID and Save eligibility. A late callback cannot update the current form. |
| Successful selection | Swap the complete sealed pair for the previous one, invalidate the prior handle. No vault write. |
| Submit | Validate candidate, count and encoded capacity before publishing any mutation. A correction leaves the form available. A version transition awaits approval without changing saved state. |
| Decline upgrade | Discard the approval and frozen candidate. Return to the originating form or conflict screen with no disk change. |
| Unsafe storage | Stop before replacement. Offer a separate copy using a fresh single-use request for the frozen candidate and target version, even outside Conflict. |
| Save as a copy | Consume the request on selection or cancellation. Switch location and revision only after exclusive creation and verification. Cancel or failure restores the unlocked form and its draft. Lock or session change discards both. |
| Approve and save | Consume once. Successful commit advances the saved revision, clears retained edits and drops draft state. A mismatched disk revision enters Conflict with the sealed proposal. |
| Conflict | Reload adopts verified contents and their version. Keep mine rechecks the competing revision. Save mine as a copy changes location only on success. Invalidate obsolete approvals. |
| Ordinary write error | Use [existing retention rules](../../docs/howitwork/save.md). When retained, disable backup and download until saved or discarded. Preflight and upgrade-protection failures do not become retained edits. |
| Verify download | Only a saved File in a clean unlocked session can acquire approval. Wrong input, duplicate callback, changed revision, invalid destination or cancellation ends the attempt. |
| Lock, close or session replacement | Invalidate requests before callbacks can run, cancel work, drop drafts and pending changes, wipe exposed buffers, destroy the session box, clear owned clipboard content and report discarded edits at next unlock. |

Revisions are invalidation counters, not timestamps. Invalidate requests on
mutation attempts even if the old data survives. Rebind an unchanged draft
to the same editor after recoverable preflight failure or a cancelled or
failed separate copy, provided the session and source still match. On a changed
session require a new selection. Locks and generation changes always win
against stale UI completion. A delayed operation never creates a new session.
