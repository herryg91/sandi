# Feature Specification: Vault Backup

**Branch** `feat/drive-backup` · **Created** 2026-12-19 · **Status** Planned

From Settings, save a dated, encrypted copy of the unlocked vault. Keep that copy in
a location you control, including Google Drive. To use it later, open a separate
working copy through the existing **Open vault** action.

[Visual requirements](mockups/overview.html) · [Interactive mockup](mockups/requirements.html) · [User flows](diagrams/user-flows.html) ·
[Screen flow](diagrams/screen-flow.html) · [Vault states](diagrams/vault-states.html) · [Plan](plan.md)

## Clarifications

### Session 2026-12-19

- **What does a backup contain?** One portable `.sandi` file with the saved entries
  and vault settings. It opens with the master password in effect at backup time.
- **How does it reach Drive?** Android offers Share first. Desktop offers Save backup
  as… first. The user finishes the transfer in the receiving app, sync client or browser.
  Sandi never needs a Google account. There is no promise of a one-click upload.
- **How do I go back to a saved version?** Keep the archive safe and open a working
  copy. This decision supersedes the earlier proposal to replace the current vault
  from Settings. There is no comparison, merge or in-place replacement in this release.

## User Scenarios & Testing

| Platform | From Settings | To use a backup later |
| --- | --- | --- |
| macOS, Windows, Linux | **Save backup as…** to a supported local or synced folder | Download or copy the file, then select the working copy in **Open vault**. |
| Android | **Share backup** to Drive or another app, or **Save to device** to Downloads → Sandi | Put a copy in a local folder, then choose that folder in **Open vault**. |

### User Story 1 — Save a copy on desktop (P1)

I want a file I can keep locally or upload to Drive, even on a laptop without a Drive client.

**Priority and independent test** — This is the complete desktop backup path. On a
computer without Drive installed, save offline and open a duplicate on another computer.

1. **Given** a saved, unlocked vault, **when** I choose a supported local folder and
   save, **then** I see the actual filename, location and instructions for
   [uploading in a browser](https://support.google.com/drive/answer/2424368?hl=en&co=GENIE.Platform%3DDesktop).
2. **Given** a supported synced folder, **when** the file is saved there, **then**
   I can check the sync client for transfer status. Sandi confirms only the file save.
3. **Given** no client, a signed-out client or an unavailable folder, **when** I
   choose another local folder, **then** I can complete the backup without signing in.
4. **Given** a writable folder that cannot safely create a complete new file,
   **when** I try to save there, **then** Sandi preserves existing files, explains
   the limitation and lets me pick another folder. I can still upload through a browser.

### User Story 2 — Share or save on Android (P1)

I want to send a copy directly from Sandi without finding the vault in a file manager.

**Priority and independent test** — This is the primary mobile path. On a physical
phone, send a sample to Drive and retrieve it elsewhere. Repeat in airplane mode using
**Save to device** without any receiving app.

1. **Given** Drive accepts the file, **when** I select it in the system share menu,
   **then** I choose the destination in Drive. I can check the upload there. Later
   changes to the working vault do not change the shared copy.
2. **Given** the share menu, **when** I dismiss it or cancel in the receiving app,
   **then** Sandi makes no success claim. I can retry or save locally.
3. **Given** no compatible receiver or no connection, **when** I choose **Save to
   device**, **then** I can save to Downloads → Sandi and see the actual name and location.
   Neither route requires granting Sandi access to a Drive folder.

### User Story 3 — Use a saved version with Open vault (P2)

I want to use my backup on this device or another device, even if the original is missing.

**Priority and independent test** — This checks portability using the existing
[Open vault flow](../../docs/features/open-vault.md). Start with a sample backup alone.

1. **Given** a backup with entries A and B and a custom lock timeout, **when** I
   copy it to a separate working location and unlock that copy offline, **then**
   I see A, B and the saved timeout, even if the original later lost B and gained C.
2. **Given** the opened copy, **when** I edit and restart, **then** the copy is the
   last-used vault. Neither the archived backup nor the original has changed.
3. **Given** a wrong password or damaged file, **when** I try to unlock the copy,
   **then** the usual unlock error reveals no entries and the last successful choice remains.

### Edge cases

| Situation | Expected result |
| --- | --- |
| Unsaved form, failed save retained in memory, or conflict | Explain what needs saving or resolving. Never silently omit edits. |
| Working file changed elsewhere, missing or unreadable | Stop and explain how to check the file. No backup from unverified data. |
| Name already taken, including two saves in one minute | Keep both files and show the new name. Never overwrite the original or another file. |
| Cannot tell whether the new file was created | Stop, show the folder to check and let the user decide whether to try again. Never automatically create a second copy. |
| Cancel, lost access, full disk, interrupted write | No false success. Preserve existing files. Any incomplete staging file must be distinguishable from a finished backup. |
| Lock or switch vault before the request is committed | Cancel pending work and ignore stale responses, even after unlocking the same vault again. |
| Lock after handing off to Android | Normal lock rules apply. Sandi cannot recall a shared copy or infer what the receiver did. |

## Requirements

### Functional requirements

- **FR-001** — Offer backup in Settings for the unlocked vault. Require saved changes,
  a readable current version and no pending conflict before creating a copy.
- **FR-002** — Produce one independent, encrypted `.sandi` file containing all saved
  entries and vault settings. Preserve compatibility with ordinary Open vault.
- **FR-003** — Suggest a non-sensitive local date and time name such as
  `Sandi-2026-12-19-1430.sandi`. For local collisions choose another name, such
  as `Sandi-2026-12-19-1430 (2).sandi`. Never include the vault or entry names.
- **FR-004** — Desktop must support local and synced folders that can make a
  complete file available under a new name without replacing any existing file.
  If a folder cannot guarantee this, explain why and offer another local folder.
  Make browser upload guidance available without installing Drive.
- **FR-005** — Android must offer the system share menu with temporary, read-only
  access to just one encrypted copy for the selected recipient. Never share the
  working file, its folder, or future versions.
- **FR-006** — Android must also support saving to Downloads → Sandi independently
  of sharing. All platforms must support offline local backup.
- **FR-007** — Confirm only a completed file save with the actual filename and
  location. For sharing, direct the user to check the receiving app. Never claim
  upload completion, including after app selection, cancellation or return.
- **FR-008** — Backup must leave the working vault, automatic previous version
  (`.bak`), existing backups and last-used vault unchanged. A failed operation
  must allow retry without silently replacing a file.
- **FR-009** — Apply the usual [locking rules](../../docs/features/locking.md).
  Keep Sandi offline. Expose no plaintext secrets in staging files, names, messages
  or logs. Ignore late results from a cancelled or expired session.
- **FR-010** — Explain how to use **Open vault** on a separate copy, including
  folder selection on Android. The existing unlock and subsequent save behavior applies.

### Key entities

| Item | Meaning |
| --- | --- |
| Working vault | The file the user currently edits. Its automatic previous version stays beside it. |
| Backup | A dated, independent copy of the encrypted file as saved. |
| Working copy | A duplicate the user chooses to open and edit, preserving the archive. |

## Success Criteria

- **SC-001** — On each OS, at least 9 of 10 first-time testers save a local backup
  unaided within one minute from the entry list and can explain how to upload or
  check it. With Drive available on Android, at least 9 of 10 also reach their
  chosen Drive destination within one minute, excluding transfer time.
- **SC-002** — In all six directions between Android and the three desktop systems,
  a working copy opens offline and matches every saved field and vault setting.
  Subsequent edits affect only that copy.
- **SC-003** — Across the edge-case tests, zero existing files overwritten, zero
  partial files presented as complete, zero plaintext leaks and zero false upload claims.
- **SC-004** — On each platform, at least 9 of 10 testers can open a working copy
  unaided within two minutes with the backup password, excluding download time.

## Assumptions and limits

- A transfer requires a suitable receiver or a separate browser. Drive controls
  remote retention, naming and availability. Verify actual Drive compatibility
  separately from local file tests on every supported OS.
- Manual whole-vault backups only. Scheduling, background sync, Drive sign-in or
  service integration, import/export conversions and a dedicated Restore action
  are outside scope.
- The [constitution](../../.specify/memory/constitution.md), existing file format
  and ordinary open, lock and save behavior remain in force.
