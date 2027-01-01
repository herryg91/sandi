# Feature Specification: Default vault folder on macOS

**Feature Branch** `feat/macos-vault-folder` · **Created** 2027-01-01 · **Status** Draft

**Input** On a Mac, suggest `~/.sandi` for new vaults. Windows compatibility
work is welcome. Defer manual Windows testing and keep dedicated voice and screen
reader work outside the current product scope.

[Desktop and phone mockups](mockups/requirements.html) · [User flows](diagrams/user-flows.html) · [Screen flow](diagrams/screen-flow.html)

## Clarifications

### Session 2027-01-01

- Q: How can Mac users find the hidden default folder in Open vault? → A: Keep the usual starting location and add a **Sandi folder** shortcut to `~/.sandi`.
- Q: How can users return to the default folder after choosing another one in Change? → A: Show **Use default folder** only for a different folder. Restore `~/.sandi` and keep the edited name.

## User Scenarios & Testing

### User Story 1 - Create a vault in my home folder (Priority: P1)

I want Sandi to put my vault in a dedicated folder on my Mac without making me find or
create a hidden folder first. I want to see where the file will go before I confirm.

**Why this priority** This is the default path for a first-time user.

**Independent Test** With no `.sandi` folder in the current account's home, create a vault
offline, quit and reopen Sandi. Unlock the file offered on launch.

**Acceptance Scenarios**

1. **Given** a Mac account with a home folder, **When** I choose **Create new vault**,
   **Then** I see `~/.sandi/Passwords.sandi` under **Vault file**, even if the folder is missing.
2. **Given** that suggestion, **When** I go back or my passwords do not match, **Then** no
   folder or vault is created.
3. **Given** valid details and an unused destination, **When** I choose **Create vault**,
   **Then** Sandi creates the missing folder or reuses it, opens the new vault and offers
   that same file for unlock on the next launch.

### User Story 2 - Choose another destination (Priority: P1)

I want to pick a different folder or name, including when the suggestion is unavailable.

**Why this priority** A blocked default must leave a usable way to create a vault and
protect files already on the Mac.

**Independent Test** Start with an existing file at the suggested location. Try to create
there, then use **Change** to save in a different folder. Compare the original file.

**Acceptance Scenarios**

1. **Given** the suggested path, **When** I click **Change**, **Then** the **Vault file**
   dialog shows `~/.sandi` and an editable **File name** containing only `Passwords`.
   The fixed `.sandi` extension appears next to the field, outside the editable area.
   No folder picker opens, even if the folder does not exist yet.
2. **Given** that dialog, **When** I enter `Personal` and select **Use this file**,
   **Then** the form shows `~/.sandi/Personal.sandi`. The folder is created only when
   I create the vault.
3. **Given** an edited name, **When** I select **Choose folder**, **Then** I can pick
   another folder without losing the name. Dismissing the picker keeps both fields.
   **Use this file** confirms both fields. **Cancel** discards the dialog's edits.
4. **Given** an existing destination file or a blocked folder, **When** I try to create,
   **Then** Sandi explains the problem, leaves existing files intact and lets me use
   **Change** and retry without starting over.
5. **Given** no known home folder, **When** I start creation, **Then** I see **Choose a
   folder** and can select a writable destination before creating the vault.
6. **Given** a selected folder, **When** I paste `Personal.sandi` and confirm,
   **Then** the file name is `Personal.sandi` with exactly one extension.
7. **Given** `~/Documents` and the name `Personal` in **Vault file**, **When** I click
   **Use default folder**, **Then** the folder becomes `~/.sandi`, the name stays `Personal`
   and the button disappears. **Use this file** confirms `~/.sandi/Personal.sandi`.
   **Cancel** instead restores the path from before I opened the dialog.

### User Story 3 - Keep using my existing vault (Priority: P2)

I want to keep opening the same vault after an update, even if another vault has the same name.

**Why this priority** The new suggestion applies only when I choose to create a vault.

**Independent Test** With different vaults at `~/Passwords.sandi` and
`~/.sandi/Passwords.sandi`, start Sandi with the former remembered as the last vault.

**Acceptance Scenarios**

1. **Given** a remembered vault outside `~/.sandi`, **When** I launch Sandi, **Then** Unlock
   shows the original path. I can unlock it in place without moving or copying either file.
2. **Given** I last picked a file in an available folder outside `~/.sandi`, **When** I
   choose **Open vault**, **Then** the picker starts in that folder. Selecting **Sandi folder**
   takes me directly to `~/.sandi`, where I can choose the vault to unlock without changing
   system settings.
3. **Given** a previously used vault, **When** I cancel or fail to create another,
   **Then** the previous vault remains the one offered on the next launch.

### Edge Cases

| Situation | Expected outcome |
| --- | --- |
| Home has spaces, a different name or a nonstandard location | The suggestion follows that account's actual home. |
| A regular file named `.sandi` occupies the folder path, or the folder is read-only | Explain why saving failed and allow a different folder. Never save silently in the home folder. |
| Another file appears at the chosen path before creation finishes | Keep that file intact and offer a different name or folder. |
| Only the file name changes while the default folder is missing | **Use this file** updates the preview only. **Create vault** creates `~/.sandi` and saves the chosen name there after validation. |
| The user clears the name or enters only `.sandi` | Keep the fixed suffix visible and disable **Use this file** until the user supplies a name. |
| The name contains a dot, as in `Work.2027` | Keep the dot in the name and show `Work.2027.sandi` on confirmation. |
| A custom folder is confirmed before first use | Leave the missing default folder absent. |
| The default folder does not exist yet | **Use default folder** can still select the proposed path. Neither selecting it nor browsing in **Open vault** creates the folder. |

## Requirements

### Functional Requirements

- **FR-001** On macOS, when the current account's home is known, every new **Create
  a vault** form MUST show `~/.sandi/Passwords.sandi` regardless of the last folder visited.
  The tilde represents that home folder.
- **FR-002** Sandi MUST create the missing `.sandi` folder only when the user confirms
  valid creation details targeting it. It MUST reuse an existing folder without disturbing
  other files.
- **FR-003** **Change** MUST open **Vault file** with the current folder and editable
  file name. Only **Choose folder** opens the picker. Changing either field MUST keep
  the other intact. **Use this file** MUST show the revised path on the creation form.
  **Cancel** MUST keep the previously confirmed path.
- **FR-003a** For new macOS vaults, only the name before `.sandi` MUST be editable.
  Sandi MUST display the extension separately, require a nonblank name and append
  exactly one `.sandi` suffix even if the user supplies it. Existing vaults keep their names.
- **FR-003b** In **Vault file**, Sandi MUST show **Use default folder** only when the
  home is known and a different folder is selected. One click MUST restore `~/.sandi`
  without opening the picker, changing the name or confirming the dialog.
- **FR-004** If the home is unknown, Sandi MUST request a folder. If the destination
  is blocked, unwritable or already occupied, Sandi MUST explain the specific problem,
  preserve existing files and allow another selection. It MUST never choose a substitute
  destination silently.
- **FR-005** Sandi MUST remember the successfully created vault for the next unlock.
  A failed or cancelled creation MUST preserve the previous selection for unlock.
- **FR-006** Existing vaults MUST remain available in place, including at the former
  default `~/Passwords.sandi`. On macOS, **Open vault** MUST keep its usual starting
  location and offer a **Sandi folder** shortcut when the folder is available.
  Selecting it MUST navigate directly
  to `~/.sandi` without automatically opening a file.

### Key Entities

- **Suggested destination** combines the current Mac account's hidden `.sandi` folder
  and the usual file name `Passwords.sandi`. The folder and the encrypted file are distinct.
- **Last vault** is the file most recently created or unlocked successfully on this device.

## Success Criteria

### Measurable Outcomes

- **SC-001** In both first-use cases (folder absent or already present with the name free),
  creating a vault takes zero folder selections and produces one vault at the displayed path.
- **SC-002** In all three override cases (name, folder, both), the saved path matches the
  confirmed path exactly. A name-only edit takes zero folder selections and opens
  zero folder pickers. Every confirmed file name ends with exactly one `.sandi` suffix.
  Returning to the default folder takes one click and preserves the edited name.
  Cancelling a change leaves the confirmed path unchanged.
- **SC-003** Across missing-home, blocked-folder, read-only and name-conflict cases, users
  can finish by selecting an available destination without restarting Sandi. Zero existing
  files are overwritten and zero vaults appear in an unselected location.
- **SC-004** Users can identify and unlock the intended vault in all three cases (new
  default, former default and custom folder) after relaunch or switching vaults, with
  zero manual moves or copies. From another folder in **Open vault**, one click on
  **Sandi folder** reaches the available default folder.

## Assumptions

- The new default concerns **Create new vault** on macOS only. Linux and Android keep
  their current behavior. Android still asks for a folder. No migration is requested.
- Creation depends on a writable destination and the existing master password and
  acknowledgment rules. The vault format, offline use, adjacent backup and lock behavior
  stay the same.
- [Where pickers start](../../docs/howitwork/file-picker.md) stays unchanged for opening,
  choosing folders, saving backups and transferring secret files. The last vault’s folder
  can still be `~/.sandi` when a vault lives there.

### Current product scope

macOS is the priority. Windows compatibility changes are allowed. Use lightweight
automated Windows checks when available. Defer all manual Windows testing and
review until a device is available. This feature requires no Windows sign-off.

Dedicated voice control, spoken feedback and screen reader support and testing
are out of scope. Preserve existing platform support, ordinary keyboard use,
security checks and already implemented features.
