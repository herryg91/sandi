# Vault Backup data model

[Plan](plan.md) · [Actions and errors](contracts/backup.md) · [Android grant](contracts/android-share.md)

All new state is transient except the user's encrypted file and the short-lived
Android cache copy. No schema, format, entry, master password or preference changes.

| Object | Owner and fields | Lifetime and rules |
| --- | --- | --- |
| Saved revision | Vault domain owns session generation, mutation revision and retained-edits flag. Repository owns location and last verified SHA-256. | A successful open or create starts a clean generation. Invalidate pending requests when an edit starts, a conflict arises, a vault closes or the session changes. |
| Backup request | Domain owns opaque one-use ID, generation, revision, route, suggested name and cancellation state. | At most one pending request. A local request accepts one destination. Desktop users choose a folder and Android confirms Downloads → Sandi. A share request accepts none. Never persist the request. |
| Snapshot | Repository owns encrypted bytes, length and digest for one read. | At most [MaxFileSize](../../internal/pkg/cryptobox/header.go) (64 MiB). Reject overflow, short or changed reads. Release buffers on all exits. No key or plaintext references. |
| Local output | Storage adapter owns staging identity, destination folder, proposed basename, actual basename and returned location. | Publish only the complete staging file. Desktop moves to a fresh name. Android publishes its own pending Downloads item. The result is independent of the working vault. |
| Shared output | Android adapter owns an opaque token, private ciphertext, safe display name, byte count and expiry. | One URI resolves to one completed, immutable file. No folder listing, path input or reference to the live vault. |
| Result | Usecase returns local save with actual location, chooser launched, cancelled, or a stable error. | Never record a remote outcome. Discard stale UI results, including after same-path re-unlock. |

## Saved revision rules

- A write failure that retains edits sets the flag even when state returns to
  `StateUnlocked`. A rejected edit leaves the previous flag intact. Clear only on a
  successful full save, successful conflict resolution or session reset.
- A separate unsent Settings draft blocks backup until saved or discarded. Read
  all controls, including character toggles. Never auto-apply, drop or log a draft.
- The [existing vault states](../../internal/domain/vault/entity.go) do not change.
  Only a clean `StateUnlocked` session can authorize this operation. Backing up
  does not make the vault enter ordinary saving or conflict resolution.

## Operation lifetime

| From | Event | To | Effect |
| --- | --- | --- | --- |
| Idle | Accepted local request | Awaiting folder | Return the name and keep the token live while the picker is open. |
| Idle | Accepted Android share | Reading | No destination folder needed. |
| Awaiting folder | Confirm and validate token | Reading | Consume the token once. |
| Reading | Snapshot digest matches | Staging | Use the bytes just checked. |
| Pending before commit | Cancel, lock, mutation, conflict, mismatch or I/O failure | Stopped | Reject further callbacks. Release only owned staging resources. |
| Staging | Current request wins the guard | Committing | Admit a single in-flight exclusive move or chooser launch. |
| Committing | Definite name collision, nothing published | Staging | Reuse the same staged bytes if still authorized and within the candidate limit. Otherwise stop. |
| Committing | Success | Finished | Return actual local path or launch status. |
| Committing | Error or ambiguous result | Stopped | No success claim or deletion of an uncertain destination. |
| Finished after chooser launch | Lock, resume or receiver exit | Independent copy | Enforce the [Android access lifetime](contracts/android-share.md#lifetime-and-limits) separately from request cleanup. |

Only Finished and Stopped release the matching pending request. A successful
`BeginLocal` returns while Awaiting folder. Ignore duplicate or stale callbacks
without clearing a newer request. Consuming a picker token starts work and does
not authorize a second picker callback.

Serialize each attempt against cancellation with an atomic state transition.
Never hold a session mutex during I/O. Invalidation during a move cannot undo
that call, but suppresses stale UI and prevents retries. Only a definite
no-write collision permits another attempt. Recheck generation, revision and
cancellation before every attempt. Success ends publication permanently.
On an ambiguous result stop and preserve the possible destination. No callback
may change the active location.

## Naming

Use local time at request creation and a fixed ASCII pattern
`Sandi-YYYY-MM-DD-HHmm.sandi`. For desktop collisions append ` (2)`, ` (3)` and so on
before the extension. Try at most 100 candidates including the original name.
On exhaustion, stop and offer another folder. Reject separators, traversal and unexpected extensions.
The folder is a separate input. Only the recipient controls the final remote name.
