# Research for typed vault entries

**Phase 0** · 2026-12-30 · Baseline `9ed3b41` · [Requirements](spec.md)

This is design research from source and platform contracts. Device acceptance
and performance measurements belong to implementation. The terms Upload and
Download describe transfers between a local device and an unlocked vault.

## R1 · Version policy and capacity

**Decision** Keep version 1 readable and writable for existing login-only vaults.
Create new vaults in version 2. Upgrade an existing vault on its first accepted
save requiring a non-login entry. Never downgrade after removal. Keep the existing
authenticated 80-byte envelope, fresh salt and nonce, Argon2id and XChaCha20-Poly1305.
Match header and payload versions after authentication. Split the codec by version.

**Rationale** [ReadHeader](../../internal/pkg/cryptobox/header.go) already
distinguishes newer formats, but [Seal](../../internal/pkg/cryptobox/cryptobox.go)
writes a constant version. [The v1 codec](../../internal/domain/vault/repository/vault_repository/codec.go)
has no type discriminator. A blank username is valid. Use a one-byte tag and
a two-byte title length in v2 (200 Unicode code points require at most 800 bytes).
Each migrated login costs one byte less than in v1. Preserve old bytes, settings
and timestamps, including passwords that are not UTF-8. For both writers compute
the padded size in checked 64-bit arithmetic before allocation. Bound file reads
before decryption. Reject at the writer too. The 64 MiB cap includes header and tag.

**Alternatives considered** Inferring a type from empty fields changes valid
logins. Hiding file bytes inside Notes changes search and reveal semantics.
Upgrading on open or the next settings save unnecessarily removes older app access.

## R2 · Upgrade safety and conflicts

**Decision** Retain an independently named, verified, encrypted copy of the exact
v1 source beside the vault before replacement. Keep normal rotating backups.
Require a one-use approval for the frozen candidate and exact source revision.
Re-read after preparing the recovery copy and just before publishing. Save a
new v2 conflict copy only on explicit selection. A new copy leaves its source
untouched. Never replace a v1 target on a conflict path without the same protection.

**Rationale** [Save and SaveOver](../../internal/domain/vault/repository/vault_repository/save.go)
differ in fingerprint checks. [SaveCopy and Reload](../../internal/domain/vault/repository/vault_repository/conflict.go)
also encode or decode. A routine [backup](../../internal/domain/vault/repository/vault_repository/backup.go)
copies the saved ciphertext unchanged. It cannot stand in for format negotiation.
[Android Journal](../../internal/pkg/filestore/journal.go) has an in-place fallback.
Remove this fallback for v1 edits, settings, conflict saves, upgrades and v2.
Require rename support and exact returned names. The existing conflict copy
uses a sibling. For unsafe storage use [SaveAsCopy](contracts/operations.md#save-as-a-copy)
to select a supported location without requiring a conflict. Keep the source intact.

**Alternatives considered** A rotating `.bak` alone disappears on the next save.
The Android backup action targets a different location. Rewriting in place can
destroy the only usable original during interruption.

## R3 · Sealed draft and typed access

**Decision** Stage one bounded file snapshot in memory, sealed to a reserved
entry ID and distinct filename and file-body owners. Expose only a draft handle
and display metadata. Keep a previous selection until a replacement succeeds.
Require an explicit field allowlist in the domain and usecase. File bytes can
leave the repository only through a confirmed download.

**Rationale** [Reveal](../../internal/domain/vault/entry.go) and
[Copy](../../internal/usecase/safekeeping/copy.go) currently fall through to
Password. [memseal](../../internal/pkg/memseal/memseal.go) already binds values
to an owner and wipes temporary buffers even when page locking is unavailable.
Summary filtering needs only title and, for logins, URL and username.

**Alternatives considered** Retaining a source URI until Save allows the bytes
to change. A sidecar breaks portability. Encoding binary as text wastes space
and exposes it to copy actions.

## R4 · Local selection and exclusive output

**Decision** On desktop use local file selection for input, a chosen directory
and editable basename for output. Anchor writes in the chosen directory and
create the final name exclusively with restricted permissions. On Android use a
private result activity with temporary grants, a single openable document for
input and a local tree for output. Create the document only after confirmation.
Use the existing local provider allowlist and separate single-document parsing.
Release handles promptly. No persistent transfer permission or path history.

**Rationale** [Go os](https://pkg.go.dev/os#Root.OpenFile) supplies rooted opens
and exclusive creation. [Android SAF](https://developer.android.com/training/data-storage/shared/documents-files)
restricts tree roots and can rename duplicates in its create picker.
[DocumentsContract](https://developer.android.com/reference/android/provider/DocumentsContract#createDocument(android.content.ContentResolver,%20android.net.Uri,%20java.lang.String,%20java.lang.String))
allows deferred creation in the selected tree. Verify the actual new document
identity and name before writing. The [current parser](../../internal/pkg/saf/location.go)
expects a tree. Fyne v2.8.4's `GoNativeActivity.java` persists picker permissions.
Use the [existing relink process](../../scripts/apk-relink.sh) for repository-owned
Android code. Validate device grants, collisions and cleanup on real storage.

**Alternatives considered** A save dialog yielding an open writer may already
have created or truncated a file before authorization. Backup staging, sharing,
MediaStore publication and plaintext temporary files are unsuitable. Trusting a
reported size lets a provider bypass a limit. Read through EOF with one extra byte.

## R5 · Fresh proof and race boundaries

**Decision** Compare freshly entered bytes to the sealed session master inside
`Box.Use` using `subtle.ConstantTimeCompare`. Clear candidate bytes on every exit.
Issue a volatile, single-use request bound to entry, vault generation, revision
and screen lifetime. Verify again that the request is live at exclusive creation.
Separate the short creation gate from blocking reads and writes. No credentials
survive a cancelled destination, navigation, mutation or lock.

**Rationale** The [repository session](../../internal/domain/vault/repository/vault_repository/repository.go)
already owns a sealed master. [Backup requests](../../internal/domain/vault/backup.go)
demonstrate one-time handles. The [lock path](../../internal/usecase/access/lock.go)
must also invalidate late picker results. New code must avoid callbacks into
the domain while holding the repository mutex or a live box lease.

**Alternatives considered** Unlocking again can replace the current session.
A cached confirmation interval authorizes more than one download. A check only
when the picker opens misses a subsequent lock.

## R6 · Text input, accessibility and clipboard

**Decision** Keep exact UTF-8 bytes, including final breaks and tabs. Use a
masked multiline editor with explicit controlled paste and a separate scrollable
reveal. Disable widget copy and cut shortcuts even during Show. Keep input under
password keyboard rules throughout. Use a repository-owned Android input bridge
for secure multiline flags and lossless UTF-8 byte transfer. Provide accessible
row and icon actions, including virtualized rows. Test actual native trees.

**Rationale** [Widgets](../../internal/ui/widgets.go) and [text rendering](../../internal/ui/text.go)
target short logins. In pinned Fyne `widget/entry.go`, multiline keyboard selection
precedes password selection. Default masked UI alone does not enforce
[no personalized learning](https://developer.android.com/reference/android/view/inputmethod/EditorInfo#IME_FLAG_NO_PERSONALIZED_LEARNING).
The tagged Fyne accessibility collectors need reachable nodes. Confirm driver
coverage on each OS, including a Linux AT-SPI bridge if needed. No secret value
belongs in an accessible label.

**Decision** Guard clipboard clearing by ownership and deadline on all platforms.
Android must stop clearing blindly. Use sensitive ClipData with a unique per-copy
identifier and generation. Verify unchanged content before clearing. Test
feasibility before implementing Secret Text copy. Treat overdue cleanup on
return as recovery after a failed check. After lock retain only non-secret
ownership and expiry metadata. Never clear on a marker alone.

**Rationale** [Android Clear](../../internal/pkg/clipboard/android.go) currently
clears unconditionally. [Android 10 clipboard restrictions](https://developer.android.com/about/versions/10/privacy/changes#clipboard-data)
can prevent checking another app's replacement. Never promise exact background
expiry when access is denied. Test foreground, background, lock and replacement
separately. A strict timeout that cannot be proven remains a release gate.

**Alternatives considered** Notes are visible and separately editable. Trimming,
splitting lines or allowing default copy bypasses fidelity or expiry. Clearing
on every app switch prevents normal cross-app paste.

## R7 · Integration and verification

**Decision** Retain the [module pins](../../go.mod) and [Go 1.27.5](https://go.dev/dl/).
Extend safekeeping for entry changes and add a transfer usecase for staged
file selection and retrieval. Use the existing vault domain, repository,
platform adapters, Go tests and Fyne test driver. No new runtime modules.
Record any required platform build flags in development and release builds.

**Rationale** The [architecture checks](../../internal/usecase/cases_test.go)
and [depguard](../../.golangci.yml) require inward calls. The
[v1 fixture test](../../internal/domain/vault/repository/vault_repository/fixture_test.go)
currently uses Create when regenerating. Freeze v1 before changing the default
writer. Use a separate fixture and generator for v2.

**Alternatives considered** A new domain for attachments or a network file
service would split entry ownership. Editing the installed toolkit would make
the build unreproducible. Use project-owned glue and existing licenses.
