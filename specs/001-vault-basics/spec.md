# Feature Specification: Vault Basics (MVP)

**Feature Branch**: `feat/vault-basics`

**Created**: 2026-12-15

**Status**: Draft

**Input**: User description: "I have too many passwords to remember. Build the MVP of an offline
password manager: create a new vault (choose the file location and set a master password; warn
that forgetting the master password means losing the vault); open an existing vault from any path
(including Google Drive); add, edit, delete entries (title, URL, username, password, notes); search
entries quickly and copy username/password to the clipboard (auto-clear); generate strong random
passwords; settings; lock manually and auto-lock when idle. Out of scope for the MVP: browser
autofill, import/export, automatic sync-conflict merge." Interface changed from CLI to a desktop
and Android app (Constitution v1.2.0).

**Visuals** (Constitution X):

| What | File |
|---|---|
| Requirements page: stories, screens (desktop + phone), acceptance criteria | [mockups/requirements.html](mockups/requirements.html) |
| Screen flow: how the user moves between screens | [diagrams/screen-flow.html](diagrams/screen-flow.html) |
| User flows, one per user story | [diagrams/user-flows.html](diagrams/user-flows.html) |
| Vault states: no vault → locked → unlocked → conflict | [diagrams/vault-states.html](diagrams/vault-states.html) |

## User Scenarios & Testing *(mandatory)*

The user has too many passwords to remember. With Sandi they remember **one master password**;
every other password lives in **one encrypted vault file** that they put wherever they like (a
local folder, a Google Drive or Dropbox folder, a Syncthing folder, a USB drive). Syncing that file
between laptop and phone is done by those separate apps, never by Sandi (Constitution I, II).

### User Story 1 - Create a vault and save passwords (Priority: P1)

A first-time user creates a vault: they pick where the vault file goes, choose a master password,
and confirm they understand that forgetting it means losing everything. They then add their first
entries (title, URL, username, password, notes). Every change is saved to the vault file at once.

**Why this priority**: Without a vault and entries nothing else works. This alone already solves
"I can't remember my passwords" on one device.

**Independent Test**: On a fresh install, create a vault in a temporary folder, add two entries,
close the app, reopen it, unlock with the master password, and see both entries unchanged.

**Acceptance Scenarios**:

1. **Given** the app is opened for the first time, **When** the user chooses "Create new vault",
   **Then** they are asked for a file location, a master password, the same password again, and
   to tick "I understand that if I forget my master password, my vault cannot be recovered"
   before the vault can be created.
2. **Given** the user types a master password that is too weak, **When** they try to continue,
   **Then** they see a strength meter rated weak and the reason, and cannot create the vault.
3. **Given** the two master password fields differ, **When** the user tries to continue,
   **Then** they see "Passwords do not match" and cannot create the vault.
4. **Given** the chosen location already holds a file with the same name, **When** the user
   creates the vault, **Then** the app refuses to overwrite it and asks for another name.
5. **Given** an unlocked vault, **When** the user adds an entry with a title and any of URL,
   username, password, notes, **Then** the entry appears in the list and the vault file is saved.
6. **Given** the user leaves the title empty, **When** they try to save the entry, **Then** they
   see "Title is required" and nothing is saved.

---

### User Story 2 - Open the vault on any device and copy a password (Priority: P1)

The user opens an existing vault file from any location, on the laptop or the Android phone
(for example from a Google Drive folder on the laptop, or a folder on the phone), unlocks it with
the master password, finds an entry by typing part of its name, and copies the username or
password. The clipboard is cleared automatically after a short time.

**Why this priority**: This is the daily use: "what's my password for X?" It is also what makes
the vault portable between laptop and phone.

**Independent Test**: Copy a vault file made in Story 1 to another device (or folder), open it,
unlock it, search for an entry, copy its password, paste it somewhere, and check the clipboard is
empty after the timeout.

**Acceptance Scenarios**:

1. **Given** the app has no open vault, **When** the user chooses "Open vault" and picks a vault
   file through the system file picker, **Then** the unlock screen appears for that file.
2. **Given** the app was used before, **When** it starts, **Then** it shows the unlock screen for
   the last opened vault, with an option to open a different one.
3. **Given** the unlock screen, **When** the user enters the correct master password, **Then**
   the entry list appears.
4. **Given** the unlock screen, **When** the user enters a wrong master password, or the file is
   damaged or tampered with, **Then** they see the same message "Wrong master password or
   damaged vault file" and no entry data is shown.
5. **Given** the file picked is not a Sandi vault, **When** the user opens it, **Then** they see
   "This file is not a Sandi vault".
6. **Given** an unlocked vault, **When** the user types in the search box, **Then** the list
   shows only entries whose title, URL, or username contains the text (case-insensitive), as
   they type.
7. **Given** an entry, **When** the user taps "Copy password" (or "Copy username"), **Then** the
   value is on the clipboard, a notice says "Password copied. Clears in 30 s", and after 30
   seconds the clipboard is cleared if it still holds that value.
8. **Given** the user copied something else after Sandi, **When** the timeout passes, **Then**
   Sandi leaves the clipboard alone.

---

### User Story 3 - Edit and delete entries (Priority: P2)

The user views an entry's details (password hidden until they choose to reveal it), changes any
field, or deletes the entry after confirming.

**Why this priority**: Passwords change; old accounts go away. Needed soon after first use, but
the vault is already useful without it.

**Independent Test**: In an unlocked vault, edit an entry's password, delete another entry,
lock, unlock, and check both changes were kept.

**Acceptance Scenarios**:

1. **Given** an entry's detail view, **When** it opens, **Then** the password is shown masked,
   with a "Reveal" action that shows it until the user hides it, leaves the entry, or the vault
   locks.
2. **Given** an entry, **When** the user edits fields and saves, **Then** the changes appear in
   the list and the vault file is saved; **When** they cancel instead, **Then** nothing changes.
3. **Given** an entry, **When** the user chooses "Delete" and confirms, **Then** the entry is
   gone and the vault file is saved; **When** they cancel the confirmation, **Then** nothing
   changes.

---

### User Story 4 - Generate strong passwords (Priority: P2)

While adding or editing an entry, the user generates a random password instead of inventing one,
adjusting length and character types if a site has rules.

**Why this priority**: The point of a password manager is unique, strong passwords per site; a
generator makes that effortless. The vault works without it, so it follows Stories 1–2.

**Independent Test**: Open the generator from the entry form, generate passwords with different
settings, insert one into the entry, save, and check the saved password matches.

**Acceptance Scenarios**:

1. **Given** the entry form, **When** the user opens the generator, **Then** a password is
   generated using the default settings (20 characters, upper- and lowercase letters, digits,
   symbols).
2. **Given** the generator, **When** the user changes the length (8 to 128) or turns character
   types on or off, **Then** a new password is generated that follows the settings and contains
   at least one character of every type that is on.
3. **Given** the user turns every character type off, **When** they try to generate, **Then**
   they see "Choose at least one character type".
4. **Given** a generated password, **When** the user chooses "Use password", **Then** it fills the
   entry's password field (still masked); **When** they choose "Copy", **Then** it is copied with
   the same auto-clear as Story 2.

---

### User Story 5 - Lock manually and auto-lock (Priority: P2)

The user locks the vault with one action when stepping away. The vault also locks by itself after
a period without use, when the computer sleeps or its screen locks, and on the phone shortly after
the app goes to the background.

**Why this priority**: Protects the open vault on a shared or lost device (Constitution VI).

**Independent Test**: Unlock a vault, wait past the idle timeout without touching the app, and
check the unlock screen is shown and no entry data is visible; repeat with the lock action and
with the phone app sent to the background.

**Acceptance Scenarios**:

1. **Given** an unlocked vault, **When** the user chooses "Lock", **Then** the unlock screen is
   shown immediately and no entry data remains visible.
2. **Given** an unlocked vault, **When** there has been no interaction for the auto-lock time
   (default 5 minutes), **Then** the vault locks.
3. **Given** an unlocked vault on Android, **When** the app has been in the background for more
   than 30 seconds, **Then** the vault is locked when the user returns.
4. **Given** an unlocked vault on a laptop, **When** the computer sleeps or its screen locks,
   **Then** the vault locks.
5. **Given** the user was editing an entry when the vault auto-locks, **When** it locks, **Then**
   unsaved edits are discarded and the user is told so after unlocking.

---

### User Story 6 - Don't lose changes made on another device (Priority: P2)

The vault file may be changed by the cloud sync app while Sandi has it open (for example, the
user added an entry on the phone and Google Drive synced it to the laptop). Sandi notices before
saving and lets the user decide, so nothing is overwritten silently (Constitution V).

**Why this priority**: Using the same vault on laptop and phone is a core goal; silent data loss
would break trust. Automatic merge is out of scope; detection and a clear choice are not.

**Independent Test**: Open the same vault file in two app instances (or replace the file on disk
while it is open), save in one, then save in the other, and check the second save asks the user
what to do.

**Acceptance Scenarios**:

1. **Given** an unlocked vault whose file has changed on disk since it was opened or last saved,
   **When** the user saves a change, **Then** Sandi does not save and shows "This vault was
   changed on another device" with three choices.
2. **Given** that conflict, **When** the user chooses "Reload theirs", **Then** the vault is
   reloaded from disk and the unsaved change is discarded (the user is told which change).
3. **Given** that conflict, **When** the user chooses "Keep mine", **Then** their version is
   saved over the file, and the replaced version is kept as the backup copy.
4. **Given** that conflict, **When** the user chooses "Save mine as a copy", **Then** their
   version is saved as a new vault file next to the original and the original is not touched.

---

### User Story 7 - Adjust settings (Priority: P3)

The user changes how long until auto-lock, how long until the clipboard clears, and the password
generator's default length and character types. Settings are stored inside the encrypted vault,
so they are the same on every device that opens it.

**Why this priority**: Defaults are safe and usable; adjusting them is a convenience.

**Independent Test**: Change the auto-lock time to 1 minute and the clipboard time to 10 seconds,
lock and unlock on another device, and check both apply there.

**Acceptance Scenarios**:

1. **Given** an unlocked vault, **When** the user opens Settings, **Then** they see auto-lock time
   (1–60 minutes, default 5), clipboard clear time (10–30 seconds, default 30), and generator
   defaults (length 8–128, default 20; character types).
2. **Given** Settings, **When** the user changes a value and saves, **Then** it takes effect at
   once and the vault file is saved.
3. **Given** the user enters a value outside its range, **When** they try to save, **Then** they
   see the allowed range and nothing is saved.

---

### Edge Cases

- **Forgotten master password**: there is no recovery. The app says so at creation (Story 1) and
  on the unlock screen's help; it never offers a reset.
- **Interrupted save** (app killed, battery dies, phone storage full): the vault file is either
  the old version or the new one, never a damaged mix; the backup copy from the previous save
  is still there (Constitution V).
- **Vault file missing or moved** since last use: the app says "Vault file not found" and offers
  "Open vault" and "Create new vault".
- **Vault file not yet downloaded** by the cloud app on the phone: the system file picker handles
  the download; if the file cannot be read, the app shows "Could not read the vault file" and
  does not create or change anything.
- **Vault in Google Drive or Dropbox on Android**: not opened directly for now (FR-002a). The
  user copies the file into a folder on the phone, and copies it back after changes; the two
  copies can differ until they do.
- **No write permission** to the vault's folder: unlocking works read-only; any change shows
  "Can't save: Sandi has no permission to write to this folder" and offers to pick the folder
  again.
- **Vault from a newer Sandi version**: the app says "This vault needs a newer version of
  Sandi" and does not open or change it.
- **Very large vault**: search stays instant up to at least 1,000 entries.
- **Duplicate titles** are allowed; entries are told apart by their username and URL in the list.
- **Empty vault**: the list shows a short "No entries yet" hint with an "Add entry" action.
- **Very long fields**: title up to 200 characters, URL up to 2,048, username up to 200, password
  up to 1,024, notes up to 10,000.
- **Clipboard on Android 13+**: copied passwords are marked sensitive so the system's clipboard
  preview does not show them.
- **Screenshots on Android**: the app blocks screenshots and screen recording, and its preview in
  the recent-apps list is blank.

## Requirements *(mandatory)*

### Functional Requirements

**Vault file and location**

- **FR-001**: Users MUST be able to create a new vault file at a location they choose, on desktop
  through the system save dialog and on Android through the system file picker (folder access).
- **FR-002**: Users MUST be able to open an existing vault file from any location the system file
  picker can reach, including folders synced by Google Drive, Dropbox, OneDrive, or Syncthing.
- **FR-002a**: On Android, for now, vaults MUST be created and opened only in folders on the
  device's own storage (internal storage or an SD card). A folder from another provider, such as
  Dropbox, is refused with: "On Android, Sandi saves to this device only. Choose a folder on the
  device, then copy the file to Google Drive or Dropbox yourself." (research R8)
- **FR-003**: The app MUST remember the location of the last opened vault (location only, no vault
  content) and offer it at start-up.
- **FR-003a**: The app MUST show where the vault file is, as a path the user can find again in a
  file manager (for example "Internal storage › Documents › passwords.sandi"): when the vault is
  created, on the unlock screen, and in Settings.
- **FR-004**: The app MUST NOT refuse (except as FR-002a states for Android) or alter a vault
  because of where it is stored, and MUST NOT connect to any network or cloud service
  (Constitution I).
- **FR-005**: All entries and settings MUST live in the single vault file, encrypted, including
  titles, URLs, usernames, and notes (Constitution II, III).

**Master password**

- **FR-006**: Creating a vault MUST require the master password twice, a strength check that
  rejects weak passwords with a reason, and an explicit acknowledgement that a forgotten master
  password cannot be recovered.
- **FR-007**: The master password MUST NOT be stored anywhere, and there MUST be no reset or
  recovery path.
- **FR-008**: A wrong master password and a damaged or tampered file MUST produce the same
  message, and no entry data may be shown in either case.

**Entries**

- **FR-009**: Users MUST be able to add an entry with a required title and optional URL, username,
  password, and notes, within the field limits in Edge Cases.
- **FR-010**: Users MUST be able to view, edit, and delete (with confirmation) any entry.
- **FR-011**: Passwords MUST be masked by default everywhere and shown only after an explicit
  "Reveal" action.
- **FR-012**: Every add, edit, delete, and settings change MUST be saved to the vault file
  immediately; there is no separate "save vault" step.

**Search and copy**

- **FR-013**: Users MUST be able to filter entries by typing; the list MUST show entries whose
  title, URL, or username contains the text, case-insensitive, updating as they type.
- **FR-014**: Users MUST be able to copy an entry's username or password to the clipboard with one
  action, and see a notice with the clearing time.
- **FR-015**: The app MUST clear a copied value from the clipboard after the clipboard clear time,
  only if the clipboard still holds that value, and MUST also clear it when the vault locks or
  the app quits.
- **FR-016**: On Android, copied values MUST be marked sensitive to the system.

**Password generator**

- **FR-017**: Users MUST be able to generate a random password from the entry form, with length
  8–128 (default 20) and character types: uppercase, lowercase, digits, symbols (default all on).
- **FR-018**: A generated password MUST contain at least one character from each enabled type,
  and generation MUST be refused when no type is enabled.
- **FR-019**: Users MUST be able to put a generated password into the entry or copy it.

**Locking**

- **FR-020**: Users MUST be able to lock the vault with one action from any screen of an unlocked
  vault.
- **FR-021**: The vault MUST lock after the auto-lock time without interaction (default 5
  minutes), when the computer sleeps or its screen locks, and on Android after 30 seconds in the
  background.
- **FR-022**: Locking MUST remove all entry data from the screen and memory, discard unsaved
  edits (telling the user after the next unlock), and clear any copied value from the clipboard.

**Changes on another device**

- **FR-023**: Before every save, the app MUST check whether the vault file changed on disk since it
  was opened or last saved by this app, and if so MUST NOT save until the user chooses "Reload
  theirs", "Keep mine", or "Save mine as a copy".
- **FR-024**: Every save MUST keep the previous version of the vault file as a single backup copy
  next to it, and MUST never leave a partly written vault file.

**Settings**

- **FR-025**: Users MUST be able to change the auto-lock time (1–60 minutes), clipboard clear time
  (10–30 seconds), and generator defaults; settings are stored in the vault and apply on every
  device that opens it.

**Platforms and privacy**

- **FR-026**: The app MUST run on macOS, Windows, Linux, and Android with the same features.
- **FR-027**: On Android the app MUST block screenshots and screen recording and hide its content
  in the recent-apps preview.
- **FR-028**: Password fields MUST tell the keyboard not to learn or suggest their input.

### Key Entities

- **Vault**: The one encrypted file the user stores anywhere. Holds all entries and the vault's
  settings. Has a format version so later app versions can still open it. Unlocked only with the
  master password.
- **Entry**: One saved login. Title (required), URL, username, password, notes, and when it was
  created and last changed. Belongs to exactly one vault.
- **Vault settings**: Auto-lock time, clipboard clear time, generator defaults. Stored inside the
  vault, encrypted.
- **Backup copy**: The previous version of the vault file, kept next to it on each save.
- **Recent vault**: The location of the last opened vault, stored on the device outside the vault.
  Contains no vault content.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A first-time user creates a vault and saves their first password in under 3 minutes.
- **SC-002**: From an unlocked vault, a user finds an entry and copies its password in under 10
  seconds; search results appear as they type with no noticeable delay for 1,000 entries.
- **SC-003**: Unlocking takes at most 1 second on a typical laptop and at most 2 seconds on a
  mid-range Android phone.
- **SC-004**: A vault created on the laptop opens on the Android phone (and the reverse) after the
  user's cloud app syncs it, with 100% of entries and settings identical.
- **SC-005**: Zero network connections are made by the app during any test session, on every
  platform.
- **SC-006**: In 100 interrupted saves (app killed mid-save), the vault opens with either the old
  or the new contents every time.
- **SC-007**: In 100% of tests, a password copied by Sandi is gone from the clipboard within 1
  second after the clipboard clear time. Exception: on Android 12 and later, while Android has
  frozen Sandi in the background, the clear may come later (research R12, revisited 2026-12-16).
- **SC-008**: In 100% of tests where the file changed on another device, the user is asked before
  anything is overwritten; no change is lost silently.
- **SC-009**: Searching the raw vault file for a known entry title, username, URL, or password
  finds nothing.
- **SC-010**: 9 out of 10 test users can say, after creating a vault, that a forgotten master
  password cannot be recovered.

## Assumptions

- **Single user, one vault at a time**: the app opens one vault at a time; switching vaults means
  locking and opening another file. Sharing a vault between people is out of scope.
- **Sync is outside Sandi**: Google Drive, Dropbox, OneDrive, Syncthing, or git move the file;
  Sandi only reads and writes it through the system (Constitution II).
- **"Setting up" in the input** means user settings (Story 7): auto-lock time, clipboard clear
  time, and generator defaults. First-time setup is the vault creation flow in Story 1.
- **Platforms**: desktop (macOS, Windows, Linux) and Android in this feature; iOS later
  (Constitution, Technology Stack).
- **Out of scope for this feature**: browser autofill, import/export, automatic merge of
  conflicting changes, changing the master password, folders or tags, custom fields, attachments,
  password history, breach checks, biometric unlock, and iOS. Changing the master password is the
  most important follow-up, because it is the remedy if the master password is exposed.
- **Clipboard clear time** is capped at 30 seconds because the constitution requires a default of
  30 seconds or less and short exposure is the point of clearing (Constitution VI).
- **Master password strength**: "weak" means it fails the app's strength estimate (for example,
  too short, a common password, or a simple pattern); the exact rule is decided in the plan.
- **Search** covers title, URL, and username, not passwords or notes, so a secret is never matched
  or highlighted on screen.
