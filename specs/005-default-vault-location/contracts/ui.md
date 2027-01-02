# UI contract · Create and Open on macOS

[Requirements](../spec.md) · [Mockups](../mockups/requirements.html) · [Location states](../data-model.md)

## Create a vault · FR-001 to FR-005

| Action | Required result |
| --- | --- |
| **Create new vault** | Show `~/.sandi/Passwords.sandi` in the wrapped **Vault file** well. If home is unavailable, show **Choose a folder**. Displaying the form has no filesystem side effects. |
| **Change** | Open **Vault file** with the confirmed folder and name, including a proposed missing folder. Focus and select the stem. The initial selection is `Passwords`. No folder picker yet. |
| Edit **File name** | Render a separate muted `.sandi` label outside the input border. Selection, typing and deletion affect the stem only. Follow [validation](../data-model.md#validation). |
| **Choose folder** | Use the existing folder picker and its normal starting order. Preserve text and selection on dismissal. A returned directory changes only the draft folder and the existing in-session picker history. |
| **Use default folder** | Show only with a known home and a selected nondefault folder. One click restores `~/.sandi`, keeps the edited stem, hides this button, and leaves the dialog open. No listing or creation is required. |
| **Use this file** | Require a parent and valid stem. Confirm the pair, show the complete resulting path on Create, and close the dialog. |
| **Cancel** | Drop the entire draft, including a reset. Restore the exact previous path. |
| **Create vault** | Keep password strength, confirmation and acknowledgment checks. Snapshot the confirmed pair and prevent duplicate submits or destination changes while the request runs. |
| Failure | Show the [specific reason](operations.md#failure-boundaries) on the form. Re-enable **Change** and retry when appropriate. No automatic renaming, fallback or replacement. |
| Success | Show the item list. Relaunch offers Unlock for exactly that path. |

Use the Mac create mode explicitly. `VaultFile` also serves **Save as a copy**,
which keeps its existing naming rules. The new suffix and reset controls apply
only to creation. Keep the master password fields masked and preserve existing
wipe behavior. Do not change shared clipboard or password input behavior to
strip a pasted suffix. Keep normal Tab, selection, paste and keyboard dismissal.

## Open vault · FR-005 and FR-006

1. Resolve the first listable location in the existing order. Try the session's
   last picked folder, then the current or last vault's parent, then home.
   Unavailable locations are skipped. Never prefer `~/.sandi` solely because
   the directory exists.
2. When the default is a readable directory, show a Mac chooser with the
   starting directory, its entries, **Sandi folder**, **Browse…** and **Cancel**.
   The mockup's Documents is an example of the starting location. If the
   shortcut is unavailable, go straight to the existing full picker.
3. **Sandi folder** lists `~/.sandi` in one action. A folder row navigates.
   Show the new path and clear the old selection together. Never auto-select
   or open even a single file. An empty directory shows an empty state with
   **Browse…** available. A stale shortcut leaves the last usable view intact
   and explains that the folder is unavailable. Treat a link occupying the
   default folder as unavailable for this shortcut, consistent with creation.
4. Show regular files without filtering by extension. Keep renamed vaults
   reachable. For an ordinary folder, keep hidden entries out of the initial
   listing as in the stock picker. Provide access through **Browse…** and
   its hidden-files control. Entering the hidden default directly requires no
   settings change. Avoid reading contents or inspecting headers on listing.
5. **Browse…** starts the stock file dialog in the directory being viewed for
   full navigation, including mounted storage. Dismissal returns to that view.
   Close any returned reader. Either route passes exactly one selected URI to
   the same `OpenPicker` callback. Preserve the existing file selection update
   to `lastFolder`. A shortcut click alone never updates picker history.
6. Cancel closes without an Access call. Ignore late listing or picker results
   after cancellation, navigation or screen replacement. Disable repeated
   selection while opening. Inspection errors return the existing message.
   Only a valid header reaches Unlock. Only successful unlock remembers it.

Use Sandi kit controls and a scrollable or virtualized listing. Keep the last
usable location visible on a list error. File listing belongs off the UI thread.
Apply one result for the current view on the UI thread. No file content should
enter a label, title, error, preference or log.

## Behavior outside these actions

Leave ordinary backup and secret file pickers, Save as a copy and other
platforms unchanged. The backup picker can naturally start in `~/.sandi` when
the current vault is there. A secret file picker still starts at home.
Windows compatibility fixes may preserve the existing UI. Automated Windows
checks are optional. Defer manual Windows review and testing. Dedicated
assistive technology work remains out of scope.
