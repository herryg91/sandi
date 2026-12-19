# Vault Backup research

[Plan](plan.md) · [Requirements](spec.md) · 2026-12-19

These are design decisions based on the existing code and platform documentation.
The [validation guide](quickstart.md) separates evidence still needed on devices.

## R1. What is a backup?

**Decision.** Copy the exact saved ciphertext after a bounded, read-only snapshot
matches the repository session fingerprint. Do this after local destination selection
or immediately on Share. Define the snapshot time as that read. Only those bytes
can be published. An external edit after that read cannot enter the copy.

**Reason.** [Open](../../internal/domain/vault/repository/vault_repository/open.go)
records SHA-256 after authenticated open. [Save](../../internal/domain/vault/repository/vault_repository/save.go)
updates it after writing. This establishes equality to the known version without
opening a secret, calling a KDF, changing the format, writing the vault or rotating
its previous version. The hash serves as a change check only. Ordinary Open vault
still authenticates any copy. Identical ciphertext reveals that two files match.

**Alternatives.** Re-encoding would handle keys unnecessarily. The existing
[conflict copy](../../internal/domain/vault/conflict.go) switches the active path.
The ordinary [Android read](../../internal/pkg/filestore/android.go) can complete a
journal recovery, so add a read with no recovery or write side effects on this path.

## R2. When is the saved version safe to offer?

**Decision.** Track retained unsaved changes in the domain and pass the Settings
form's draft status to the backup usecase. Accept a single request bound to the
unlocked session and saved revision. Cancel on mutation, session transition, lock
or dismissal. Check the request again when a picker returns and before publishing.

**Reason.** [Domain save](../../internal/domain/vault/helpers.go) may retain edits in
memory after a failed write while reporting an unlocked state. [Settings](../../internal/ui/settings.go)
also has controls that have yet to be submitted. [Access](../../internal/usecase/access/usecase.go)
continues to apply its 30-second Android background limit.

**Alternatives.** Testing only the path misses reopening the same file. Checking a
UI banner misses retained changes. Holding a session mutex during external I/O
could prevent timely locking. Use a cancellable request and a short commit decision.

## R3. Local publication on desktop

**Decision.** Use the folder picker pattern in [Create](../../internal/ui/create.go)
and show the generated name before confirmation. Stage in an exclusively created,
owner-only, random temporary file in that directory. Flush and close before a
same-directory no-replace move. Retry only confirmed collisions under the
[operation rules](data-model.md#operation-lifetime). Sync the directory where supported.
Use the pinned x/sys bindings for
[Linux RENAME_NOREPLACE](https://man7.org/linux/man-pages/man2/rename.2.html),
[macOS RENAME_EXCL](https://raw.githubusercontent.com/apple-oss-distributions/xnu/main/bsd/man/man2/rename.2)
and [Windows MoveFileExW](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-movefileexw)
with write-through and without copy or replacement flags.

**Reason.** The [existing writer](../../internal/pkg/filestore/desktop.go) reserves a
final name before replacing it. A crash could expose an empty backup. A picker that
opens the destination for writing can truncate an existing file before validation.

**Alternatives.** An existence check followed by a replacing rename races another
writer. If the selected volume lacks safe publication, offer a different local folder.
There is no Drive location detection. Explain [browser upload](https://support.google.com/drive/answer/2424368?hl=en&co=GENIE.Platform%3DDesktop)
and checking the sync client as user choices.

## R4. Android local storage

**Decision.** Use Android 10+ MediaStore Downloads to publish one new backup in
Downloads → Sandi. Insert an app-owned pending item, write and flush the data,
check the bytes, then publish that item and query its actual name. MediaStore
handles name collisions. Never open an existing destination for writing.
Delete only this action's pending item on failure before publication. Preserve
the existing SAF grants and use them to read the working vault without recovery.

**Reason.** The
[Android file provider](https://android.googlesource.com/platform/frameworks/base/+/5d8e1b2adf0a8d59ea51eadc8d7f2e2ca093a204/core/java/com/android/internal/content/FileSystemProvider.java)
selects a unique filename before calling rename. That sequence cannot guarantee
an exclusive move against a competing creator.
[MediaStore pending items](https://developer.android.com/reference/android/provider/MediaStore.MediaColumns#IS_PENDING)
give the OS responsibility for allocating the output and keep unfinished data
out of normal views. A predictable folder works offline without another grant.

**Alternatives.** A SAF folder or writable document cannot meet the publication
contract across providers. The ordinary journal can replace sibling files.
Cloud destinations remain available via Share and through the user's file manager.

## R5. Android sharing

**Decision.** Stage one independent encrypted file in app-private cache. Use the
[Android Sharesheet](https://developer.android.com/develop/ui/compose/sharing/send)
and a [temporary URI read grant](https://developer.android.com/training/secure-file-sharing/share-file).
The provider can serve that file even when the vault is locked. Its [contract](contracts/android-share.md)
limits names, access, retention and cleanup. Bound new opens to one hour of
elapsed time on the same boot. Persist those readings beside the private copy
so clock changes and process restarts cannot renew access.

**Reason.** The [manifest](../../AndroidManifest.xml) has no sharing provider.
The local [androidx package](../../internal/pkg/androidx/androidx.go) provides JNI
access to Android. It does not bundle Jetpack. Add a minimal platform
[ContentProvider](https://developer.android.com/guide/topics/manifest/provider-element)
class with no vault logic. Compile it with javac against android.jar, merge it with
the Fyne DEX via [SDK d8](https://developer.android.com/tools/d8) at the existing min SDK
in [apk-relink.sh](../../scripts/apk-relink.sh), before alignment and signing. Use the
same path for debug and release. Verify class inclusion, manifest and launch on-device.

**Alternatives.** Passing the live file grants access to future edits. Placing the
share in public storage leaves an unwanted copy. Jetpack FileProvider would need
additional Android packaging and dependencies and still needs expiry management.
The narrow provider adds review work, particularly for URI validation and lifecycle.
A chooser launch proves neither receipt nor upload. Never poll Drive.

## R6. Toolchain and scope

**Decision.** Retain the [pinned modules](../../go.mod) and the [owner's Go version
decision](../001-vault-basics/research.md#r1-go-version). Keep product and cryptographic
logic in Go. Use Android SDK glue only at the OS boundary. Add no service, library,
database, backup index, preferences or new file format.

**Reason.** This preserves the current build and the supported platforms. Go 1.26.5
is the checked local version. The [stable downloads](https://go.dev/dl/) list
Go 1.27.5 at planning time. The existing deviation is recorded in the plan.

**Alternatives.** Updating the compiler and changing platform targets belong in a
separate compatibility review. A Drive client or SDK inside Sandi would conflict
with the offline requirement.
