# Backup actions and file contract

[Spec](../spec.md) · [Data model](../data-model.md) · [Android provider](android-share.md)

## User interface

The [preview](../mockups/requirements.html) isolates the backup section. Integrate it
into existing scrollable Settings without removing auto-lock, clipboard, generator,
Save or Cancel. Preserve the working path. Keep controls reachable by keyboard and
on a narrow phone. Disable repeated taps while the request is pending.

| Action | Proposed backup usecase method | Visible outcome |
| --- | --- | --- |
| Save backup as… (desktop) or Save to device (Android) | `BeginLocal(ctx, draftChanged)` | Return the name and request ID. Keep the request pending through desktop folder selection or Android local confirmation. |
| Confirm folder | `SaveLocal(ctx, id, folder)` | Actual saved path and optional upload guidance, or a safe retry. |
| Dismiss picker or leave the form | `Cancel(ctx, id)` | Invalidate only this request. No completion banner. |
| Share backup (Android) | `Share(ctx, draftChanged)` | Launch Android Share for one ciphertext file. Check the receiving app for upload status. |
| Use a backup later | Existing Welcome → Open vault | Select a separate working copy, or its containing folder on Android. |

Each user action calls one usecase method. Apply acknowledgments on the Fyne UI
thread only for the active screen and generation. Confirmed saves show the filename
and folder. Desktop help covers both a sync client and browser upload through
drive.google.com → New → File upload. The app does not probe for installed clients
or open a network connection. Android help offers **Save to device** if sharing
is unavailable. A lock takes precedence over any delayed dialog or result.

## Layer boundaries

| Boundary | Input | Obligation and output |
| --- | --- | --- |
| UI → backup | Draft state, route, opaque request ID or selected folder | Usecase manages action lifecycle, converts domain outcomes to display data and handles cancellation. No other usecases called. |
| Backup → IVault | Request intent or selected folder and ID | Authorize a saved session, manage mutation and lock invalidation, enforce name and single-use rules. |
| IVault → IRepositoryVault | Authorized operation, expected source, cancellation and commit guard | Capture matching repository session and fingerprint under its lock. Read once outside locks, reject any mismatch, send only those bytes to the requested adapter. |
| Repository → storage | Source location and byte cap, then approved encrypted bytes and destination | Read without recovery. Publish exclusively to a fresh file or stage and launch Android Share. Return the actual local location or launch outcome. |

Use a cancellation signal tied to the session, including while waiting on the
picker. A chooser dismissal before folder confirmation, picker failure or screen
exit cancels that request. Consume a valid confirmation once. Clear only the
matching request at a terminal state under the [operation rules](../data-model.md#operation-lifetime).
Snapshot authorization must remain bound to the original session across
the domain/repository boundary. No later session may satisfy an old token.
Use temporary storage only after a match. No backup path calls ordinary Save,
SaveCopy, Close or SetLastVault. No UI or usecase receives file contents.

## Local file contract

- Byte-for-byte equality with the verified version. Opening still uses the
  [standard vault format](../../../docs/vault-format.md), including its password
  and tamper checks. No conversion, manifest, adjacent backup or key file.
- Choose folders without acquiring writable handles to existing files. Stage
  exclusively under an unrelated temporary name, flush, close and publish as
  described in [R3](../research.md#r3-local-publication-on-desktop). A desktop folder is eligible only
  with same-folder, atomic, no-replace publication. On unsupported storage offer
  another local folder and browser upload guidance.
- Android confirms Downloads → Sandi. Insert an app-owned pending download, write
  and verify the complete bytes, and then publish that new item. Return the
  provider's filename. The working folder and its grant remain untouched.
  The provider resolves collisions on this route. See [R4](../research.md#r4-android-local-storage).
- Desktop retries only after confirmed non-publication due to an occupied name. Follow the
  [candidate limit](../data-model.md#naming) and reauthorize each attempt. Preserve
  source, siblings, links, previous versions and other writers' output. No fallback
  to overwrite. An interrupted operation may
  leave an identifiable encrypted temporary file. Never treat it as a completed copy.
- If completion is uncertain after a move, tell the user to check the folder before
  retrying. Do not delete a file based solely on its name.

## Failure contract

Use stable `apperror` codes and plain English. New codes below are proposed.
Map raw provider, path and platform exceptions at the adapter boundary.

| Code or outcome | User guidance |
| --- | --- |
| `VAULT_LOCKED` or stale request | Stay on the current screen or unlock screen. Never resume automatically. |
| `BACKUP_UNSAVED` | Save or discard pending edits first. |
| `BACKUP_CONFLICT` | Resolve the pending vault conflict first. |
| `BACKUP_SOURCE_CHANGED` | The vault file changed. Check the file and reopen it before trying again. |
| `VAULT_NOT_FOUND` or `VAULT_UNREADABLE` | Check file availability and access. |
| `VAULT_FOLDER_NOT_LOCAL` | Choose a device folder on Android. |
| `BACKUP_FOLDER_UNSUPPORTED` | This folder cannot safely create a new backup. Choose another local folder. |
| `BACKUP_SAVE_FAILED` | Could not save the backup. Check space and permissions or choose another folder. |
| `BACKUP_UNCONFIRMED` | Could not confirm the backup. Check the destination before retrying. |
| `BACKUP_SHARE_UNAVAILABLE` | Could not open Android Share. Try again or use Save to device. |
| User cancellation | Return quietly. No upload or save success. |

An external mismatch during backup does not create a pending vault edit. Avoid
the ordinary save-conflict dialog and its replacement actions.
