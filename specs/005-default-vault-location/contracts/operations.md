# Operations contract · New vault publication

[Plan](../plan.md) · [Data model](../data-model.md) · [Create sequence](../diagrams/seq-create.html) · [Open sequence](../diagrams/seq-open.html)

## Boundaries

| Boundary | Contract |
| --- | --- |
| UI → `access.IUsecase` | Keep `CreateVault(ctx, CreateVaultInput)`, `OpenVault(ctx, loc)`, `Unlock(ctx, master)` and `Start(ctx)`. Use the confirmed file URI. Navigation makes no vault call. |
| Access → `vault.IVault` | One Create call. Password mismatch, weak password and missing acknowledgment fail before the repository. Existing domain and repository interfaces stay intact. |
| Repository → file adapter | Proposed optional `filestore.InitialWriter` with `WriteInitial(loc string, data []byte, homeChild string) error`. The repository supplies the constant `.sandi` and encrypted v3 bytes only. Implement on `Desktop` for macOS. |
| Other stores and operations | If the capability is absent, repository Create uses the existing `Store.WriteNew`. If present, propagate its result directly. Never retry a failed initial write via `WriteNew`. Copy and upgrade calls continue to use their current methods. |
| Access → preferences | Keep `SetLastVault` after a successful domain Create or Open. Inspect, folder navigation, draft edits, validation failures, collisions and cancellation leave this key alone. |

`InitialWriter` is an internal interface. The production Mac store must satisfy it
at compile time. Do not add a service, command-line option or configuration setting.
The optional dispatch is limited to the existing write point in repository Create.
Tests embedding `filestore.Desktop` inherit a new method on Darwin. Update any
fault-injection doubles that override only `WriteNew` so the intended error
or interleaving is still observed. Test absence of the capability separately.

## First publication on macOS

1. Validate the destination as a local, absolute file URI with one final leaf.
   Reject a remote authority, malformed escape, traversal component, NUL or
   encoded path separator before joining. A literal percent in a filename
   remains valid. Use the decoded path once. Confirm `homeChild` is one valid
   directory component. Only its exact path below the known home qualifies.
2. For that parent, open the existing home and use directory-relative operations.
   Create the missing child with `Mkdirat` and mode `0700`. Treat `EEXIST` only
   as a reason to check again. Open the child with directory and no-follow flags.
   A file, dangling link or directory link at the default is blocked. Never
   create the home or recursively create ancestors. Sync the home after creating
   the child. For any other destination, open the existing selected parent.
3. Keep a handle to the selected directory throughout publication. Create one
   private random temporary file there with exclusive creation and mode `0600`.
   Write only the already encrypted bytes, check length, sync and close. Retain
   file identity for cleanup. Verify the expected parent and staged identity
   before publishing. Refuse a changed parent instead of redirecting a write.
4. Use one same-directory `RenameatxNp` with `RENAME_EXCL`, as in the existing
   [Darwin adapter](../../../internal/pkg/filestore/publish_darwin.go). Reuse
   the low-level operation without the dated backup naming loop. Treat an
   occupied final name as a collision, including links and competing creators.
   No empty final placeholder, overwrite, numbered retry or cross-volume copy.
5. Sync the directory, then read back the published regular file without following
   links. Bound the read to expected length plus one, check file identity, byte
   equality and that the displayed path still resolves to this parent and file.
   A post-move uncertainty is a separate result. Never delete the final name
   merely because verification failed.
6. Retain repository session setup, domain lock checks and the existing preference
   sequence. A lock during creation may leave a valid encrypted file without a
   new active session. Do not override a lock or navigate on a stale callback.
   For subsequent edits use the existing atomic save, conflict and backup paths.

The initial writer has no access to the master password. A newly created empty
directory may remain after a valid attempt fails. It is unsafe to remove a
directory another process might now use. Before publication, clean up only
a temporary name still belonging to this attempt. A process crash can leave an
encrypted staging file. No startup sweep of other files is authorized.

## Deterministic publication tests

Keep the public `WriteInitial` signature and the zero-value `Desktop` unchanged.
In `internal/pkg/filestore/initial_darwin.go`, put the publication sequence in
one package-private implementation taking a per-call set of filesystem operations.
Production supplies the real write, sync, close, exclusive move and readback
operations. Same-package Darwin tests copy that set and override one operation
per case. Keep all fault behavior in test files. No mutable global hooks, production
environment switches, timing sleeps or second implementation of publication.

- T007 can return a short write or an error at a specific step. To replace the
  parent or staging file, intervene after staging closes and before the identity
  checks. To test a late collision, create the competing name inside the move
  operation, then call the real exclusive move. Check cleanup and the final bytes.
- T009 runs the same writer in a child test process on a disposable Mac home.
  Use the encrypted bytes of `testdata/vault-v3.sandi` as input. Exit with
  distinct test-only statuses immediately before the real move and immediately
  after it succeeds, before directory sync. An unexpected error must fail the
  test. The parent checks the exact exit status, unchanged siblings and either
  an absent target before the move or a byte-identical target after it.
  The repository fixture test independently verifies that these bytes unlock.

## Failure boundaries

Use stable [application errors](../../../internal/pkg/apperror/apperror.go).
Proposed codes below are local additions. Keep existing messages for existing codes.

| Condition | Result and recovery |
| --- | --- |
| Unknown home or invalid editable name | Keep selection in the UI. Request a folder or valid name before the write. |
| Default occupied by a non-directory or link, custom parent missing or changed | Proposed `VAULT_FOLDER_UNAVAILABLE`. “This folder is unavailable. Choose another folder.” |
| Access denied or read-only filesystem | `VAULT_NO_WRITE_PERMISSION`. Allow another parent. |
| Destination exists at publication | `VAULT_EXISTS`. Keep the other file, offer Change. |
| Filesystem cannot guarantee an exclusive move | Proposed `VAULT_CREATE_UNSUPPORTED`. “This folder can’t safely create a vault. Choose another folder.” |
| Write, flush or close fails before publication | Proposed `VAULT_CREATE_FAILED`. “Could not create the vault. Check the folder and available space.” |
| Publication may have occurred, but sync, identity or verification fails | Proposed `VAULT_CREATE_UNCONFIRMED`. “The file may have been created. Check the selected folder before trying again.” No new remembered location. |
| Open or unlock fails | Preserve the current unreadable, unsupported format and wrong-password-or-damage behavior. Never create, substitute or migrate a file. |

Do not expose raw operating system errors, full paths or secrets in diagnostic
output. The form and Unlock screen still show the intended location.

## Compatibility

`Inspect` still performs a bounded read and header check. `Open` still validates
and unlocks the selected file with the master password. Versions 1, 2 and 3
keep the same read rules, and new files use version 3. No change to key
derivation, authenticated encryption, header, backup layout, cloud interaction
or vault-internal folder identifiers. An existing vault of any valid filename
is recognized by its contents.
