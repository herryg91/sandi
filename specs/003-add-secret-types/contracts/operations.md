# Application operations and storage boundaries

[Data model](../data-model.md) · [UI](ui.md) · [Version rules](vault-format.md)

These are proposed in-process contracts. Sandi exposes a GUI and a portable
file. There is no server protocol. Each action calls one usecase. Typed inputs
carry data or opaque request IDs, never a domain object with callable methods.

## Entry management

| Owner and operation | Input → result | Required behavior |
| --- | --- | --- |
| access · Create / Open | Location and transient master → active session | Create v2 exclusively. Authenticate and validate before installing a session. Preserve prior selection on error. |
| safekeeping · ListEntries / Entry | Query or entry ID → summaries or view | Return minimum projections from the [model](../data-model.md). File details can request name and size, never its body. |
| safekeeping · AddEntry / UpdateEntry / DeleteEntry | Validated entry input or confirmed delete ID → saved result, pending upgrade or error | Domain validates the kind, identity, field limits and draft ownership. Prepare an immutable candidate. Repository preflights encoded size and version. Use the same policy for setting saves. |
| safekeeping · DecideUpgrade | Request ID and decision → commit result or return to caller | Reject replay and stale approval. Bind to the frozen action including conflict choice. Refusal performs zero writes. |
| safekeeping · SaveAsCopy | Pending request ID and selected new location or Cancel → verified location or stopped | Allow a blocked save outside Conflict. Consume once. Keep the original unchanged and switch only on verified success. |
| safekeeping · ResolveConflict | Reload, Keep mine or Save copy → active location or renewed prompt | Respect the [version matrix](vault-format.md#version-selection-and-migration). Update last-used location only after successful copy. |
| safekeeping · Reveal / Copy | Entry ID and field → temporary bytes for reveal or clipboard deadline for copy | Login allows password reveal/copy and username copy. Text allows full text reveal/copy. Notes are for display/edit only. Reject unknown fields, absent values and all File body access. No clipboard call on rejection. |
| transfer · BeginUpload / FinishUpload | Editor and optional existing ID → selection ID. Selection ID and transient source → draft ID, display name and size | Reject callbacks after cancellation, newer selection or session change. Replace only after full validation. No saved mutation. |
| transfer · BeginDownload | File entry ID and fresh master input after warning → one request ID and suggested leaf | Require clean unlocked state and the saved revision. Verify inside the repository. Reject a pending save, retained edit or conflict. Clear password even on cancellation. |
| transfer · FinishDownload | Request ID, chosen folder and confirmed leaf → completed, stopped or uncertain outcome | Consume before attempting output. Reject stale requests and mismatched entries. Require fresh confirmation for any retry. |
| transfer · Cancel | Request or editor identity → invalidate matching work | Cancelling selection keeps a valid prior draft. Cancelling the editor also releases that draft. Late Cancel cannot affect another request. |

Use `vault.IVault` and `vault.IRepositoryVault` as the existing inward-facing
boundaries. Keep transfer policy on the same vault instance as access,
safekeeping, setting and backup. Domain interfaces accept context, values and
cancellable operations. Repository owns sealing, format choice, the authenticated
source revision and adapters. No sibling usecase calls or extra forwarding tier.

## Save as a copy

When safe publication or required recovery is unavailable, stop before
replacing the original. Offer a new, independent save with its own single-use
`UpgradeRequest` for the frozen candidate, even if both versions are equal.
The user can decline or select another folder and unused vault name.
Explain compatibility before consent to create v2 from v1. Keep the existing
conflict action `SaveCopy` for a sibling in a safe folder. Neither action is a
dated backup or a plaintext download.

On confirmation, consume the request, validate generation and revision,
recheck the source fingerprint and enter Conflict on change. Skip that recheck
when the user already chose Save mine as a copy in Conflict. Reject aliases,
collisions and unsupported storage. The repository's `SaveAsCopy` must
exclusively create the encrypted candidate at the chosen location, flush,
close and compare a bounded read-back against the expected ciphertext
fingerprint. Recheck the session before installing the verified location,
version and fingerprint together. Only then remember the new vault.
Cancel or failure leaves the original location active and restores the
draft in the same live editor. Lock invalidates the picker and draft.
Never retry an uncertain write automatically.

## Repository and local I/O

- **Session** Extend Create, Open, Reload, Save, SaveOver, SaveCopy and SaveAsCopy with
  explicit version dispatch. Record the successful version and fingerprint
  together. Close clears both. Use the existing comparison policy for saved
  fingerprints, master verification and ownership checks. Verify the fresh
  input in `memseal.Box.Use` under `ownerMaster`. Return a result only.
- **Upload** Add a transfer adapter separate from the vault Store and
  BackupStore. Read one local regular file or an allowed Android document.
  Never rely on reported size alone. Read at most 262,145 bytes into wipeable
  storage, require actual EOF within the limit and check read and close errors.
  A short read without EOF continues. Reject a demonstrably truncated or
  changing source. A mere inaccurate size hint cannot override complete bytes.
  Seal the name and bytes before returning. Close every descriptor and drop
  the temporary source reference even on stale delivery.
- **Download** Validate exactly one safe leaf in a user-chosen directory.
  Reject separators, dot segments, NUL, device names, alternate streams,
  absolute paths and OS-invalid or ambiguous names. Reject targets equal to
  the vault, backup or reserved journal names, including platform aliases.
  Suggest the stored name only when valid. Require an explicit alternative
  if unsafe. Never silently rewrite it. Use the new final file as the sole
  plaintext output. No staging, preview, share cache, shell open or overwrite.
- **Desktop** Accept local filesystem selections. Close any chooser reader.
  Anchor the output in `os.OpenRoot` with a single relative basename. Use
  `O_WRONLY|O_CREATE|O_EXCL` and `0600` where supported. Rely on exclusive
  creation for collisions including links. Reject special input devices and
  nonlocal URI authorities. Keep paths out of preferences and recent-vault state.
  Suggest a local folder and warn users that a separate sync client can
  upload plaintext placed in a synced folder.
- **Android** Register an unexported result activity with the existing relink
  tooling. Request `ACTION_OPEN_DOCUMENT`, openable, local only, one file,
  unrestricted extension. For output request `ACTION_OPEN_DOCUMENT_TREE`,
  local only. Validate `content` and `saf.LocalAuthority` before access.
  Distinguish document IDs from tree URIs. Use a transient grant and a
  session-bound callback. Never call the persistent vault grant path.
  Confirm the filename inside the secure app window. Use `createDocument`
  only after a live claim, refuse a name already present, require the returned
  new identity and exact display name before opening it. No provider rewrite.
  Reject unsupported roots with a local folder alternative. If a grant expires,
  stop and request a fresh selection. Close descriptors and end the grant
  lifetime without revoking unrelated vault permissions.
- **Completion** Handle short writes, flush, sync where available and check
  close. On cancellation or failure remove only an incomplete output whose
  new identity still matches this request. If cleanup or publication is
  uncertain, warn that a partial file may remain. Never claim success or
  retry automatically. Preserve every pre-existing target.

## Lock and concurrency

1. Record editor, request, `closes` generation and `revision` under the domain
   mutex. Invalidate work on lock, close, session replacement, conflict,
   mutation or screen cancellation. Check Android Foreground and elapsed
   grace before dispatching picker results. Closing a stale picker must not
   revive the UI.
2. Serialize the final live claim with lock invalidation. One caller consumes
   the token. Check cancellation immediately before exclusive creation and
   again before the first byte. A lock before writing must leave no file.
   If creation won the race, close the handle, remove only the owned empty
   result and verify its absence. Lost identity, refused removal or unverified
   absence yields `DOWNLOAD_UNCERTAIN` and fails the zero-file acceptance
   check. An error warning alone cannot satisfy this check.
3. Hold neither the vault nor repository mutex across a picker, user prompt
   or transfer I/O. Do not call back into the domain while holding a repository
   mutex or box lease. Open only the authorized body into a bounded wipeable
   buffer, release the box lease, write in cancellable chunks and wipe on every
   exit. Lock cancels and closes in-flight handles, prevents further writes
   and drops UI immediately. After the first byte, attempt removal of the
   owned partial copy. If cleanup is uncertain, warn without identifying it.
4. For vault saves prepare sealed candidates under the session lock, perform
   expensive work outside the UI thread and check generation before publication.
   Lock cancels uncommitted work. A journal already committing must settle
   into a recoverable old or new revision without reinstalling a locked session.
   Gate backup during pending work. Reuse the existing retained-edit policy
   for actual ordinary write errors only.

## Error contract

Use stable `apperror` codes and static English messages. Keep existing locked,
too-many-entries, conflict, permission, newer-version and damaged-file handling.
The following are proposed additions. Never interpolate the OS error, name,
URI, secret, size of rejected content or password into diagnostics.

| Code | User outcome |
| --- | --- |
| `ENTRY_KIND_INVALID` | Return to a supported form or action. No field disclosure. |
| `ENTRY_SECRET_REQUIRED` / `ENTRY_SECRET_TOO_LARGE` | Require content or show the applicable KB limit. Keep the form. |
| `ENTRY_FILE_UNREADABLE` | Choose another complete local file. Preserve any prior draft. |
| `VAULT_CAPACITY_EXCEEDED` | Explain the whole vault limit. No candidate accepted. |
| `VAULT_UNSAFE_STORAGE` / `VAULT_UPGRADE_BACKUP_FAILED` | Original unchanged. Cancel or choose Save as a copy in another folder. |
| `DOWNLOAD_PASSWORD_INVALID` | Ask for fresh verification. No output. |
| `DOWNLOAD_TARGET_INVALID` / `DOWNLOAD_EXISTS` | Choose a different safe name or location and reauthorize. |
| `DOWNLOAD_FAILED` / `DOWNLOAD_UNCERTAIN` | Distinguish verified cleanup from possible partial output. Check destination before retrying. |

User cancellation and stale completions are silent. An uncertain output needs a
generic warning in the next safe foreground UI even if the operation was cancelled.
