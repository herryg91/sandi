# Feature Specification: Login, Secret Text and Secret File entries

**Feature Branch** `feat/add-secret-types` (proposed) · **Created** 2026-12-29 · **Status** Draft

**Input** Keep username and password entries, support long passwords with multiple
lines and no username, and let users store a small file as a secret.

[Desktop and Android mockups](mockups/requirements.html) · [User flows](diagrams/user-flows.html) · [Screen flow](diagrams/screen-flow.html)

## User Scenarios & Testing

**Add entry** starts with **Title**, then **Type**, then the fields for that
type. Optional **Notes** come last. Users can name an app, website or device
before deciding what to store. Switching types keeps the title and notes.

| Type | What the user supplies | How the user retrieves it |
| --- | --- | --- |
| Login (default) | Optional Website / Application, Username / ID and Password (up to 1 KB) | Reveal or copy a saved password |
| Secret Text | One required text value, including line breaks, up to 64 KB | Reveal or copy the entire value |
| Secret File | Upload one local file from 1 byte through 256 KB | Download a copy after confirming the master password |

### User Story 1 - Keep a long password intact (Priority: P1)

I want to paste a block of recovery codes or type a long passphrase and use it
later with all the spaces and line breaks in place.

**Why this priority** Current logins already allow a blank username, but the
1,024-byte password limit and single-line field get in the way.

**Independent Test** Save a 4,096-byte sample with blank lines, indentation and a
final line break. Close the vault, reopen it and compare the copied text to the input.

**Acceptance Scenarios**

1. **Given** a new Secret Text entry, **when** I press Enter in the text
   field, **then** a new line starts and the form stays open. I can paste several
   lines, check them with Show, hide them again and save without a username.
2. **Given** a saved entry, **when** I find it by title, **then** its type is
   visible and its content is masked. Copy from the list or details includes
   every line without requiring Reveal. Leaving the details hides revealed text.
3. **Given** a saved password, **when** I edit only the title, **then** the old
   password remains. A replacement starts masked, Show displays only my new
   input, and Cancel leaves the old value intact. Saving replaces it in full.
4. **Given** a new entry with a valid title and room in the vault, **when** I
   save 65,536 bytes of text, **then** all of it is available after reopening.
   Empty input or 65,537 bytes keeps the form open with a correction message.
5. **Given** a copied password, **when** the timer expires or the vault locks,
   **then** an unchanged copy clears. If I copied something else in the meantime,
   that newer clipboard value stays intact.

---

### User Story 2 - Carry a small file with the vault (Priority: P1)

I want to keep a key file in the vault and retrieve it on another device even
when I no longer have the original.

**Why this priority** A file can contain data that cannot be pasted as a password.
The user needs a way to get the exact file back.

**Independent Test** Upload a 262,144-byte binary sample, move the source away and open
only a copy of the vault on another device. Download the sample and compare every byte.

**Acceptance Scenarios**

1. **Given** Secret File is selected, **when** I choose **Upload file**
   and select a local file, **then** I see
   its name and size before Save. Saving leaves the source untouched. The unlocked
   details show its name and size with Download, without a preview or Copy button.
2. **Given** a file entry, **when** I rename the entry without selecting a new
   file, **then** the file stays intact. A valid replacement changes the name,
   size and contents together only after Save.
3. **Given** a new entry or replacement, **when** I choose an empty, unreadable
   or oversized file, **then** I see why it failed and can choose again.
   Cancelling or rejecting a choice keeps the last valid selection available
   for Save. Without a valid selection, a new entry keeps Save disabled.
   On edit without a valid replacement, I can still save other changes
   and keep the stored file.
4. **Given** a saved file, **when** I choose Download, **then** I see a warning
   that the copy will be outside vault protection. After I re-enter the correct
   master password and confirm a new destination, I get the original bytes.
   I can cancel until I confirm the destination.
5. **Given** the download warning, **when** I cancel, enter a wrong password or
   the vault locks before file creation, **then** no copy is created. A later attempt
   requires a fresh confirmation.
6. **Given** a download has created an empty file, **when** the vault locks
   before the first byte, **then** that empty file must be removed. After
   writing starts, stop and clean up the incomplete copy. Warn me if any
   output may remain. Never report a failed cleanup as success.

---

### User Story 3 - Keep using existing logins (Priority: P1)

I want to add new kinds of secrets without re-entering my logins or losing access
to an older vault.

**Why this priority** Existing vaults and backups are the user's only copy of
some credentials. Safe access is a release requirement.

**Independent Test** Open a previous release's vault containing a full login,
a login with no username and a title-only entry. Edit a login, reopen and compare
the other entries and settings with the originals.

**Acceptance Scenarios**

1. **Given** an older vault, **when** I unlock it, **then** every old entry
   appears as Login, including those with empty fields. Opening alone leaves
   the file unchanged. Add entry defaults to Login with Generate available.
2. **Given** a save that requires an upgrade, **when** I decline after seeing
   the older-app compatibility warning, **then** the original stays unchanged.
   If I accept, I can open the pre-upgrade backup in the older app and the
   updated vault in the new app.
3. **Given** one entry of each type, **when** I save an encrypted backup and
   open a working copy offline, **then** all three types, values and settings
   are available. Deleting one entry after confirmation changes only the working
   copy. Cancelling deletion changes nothing.
4. **Given** a unique word in each field of those entries, **when** I search
   one word at a time, **then** a title, login URL or username finds its entry.
   A word found only in a password, note, filename or file contents returns no
   matches. Locking removes the list, details and any revealed text.
5. **Given** Add entry on desktop or Android, **when** I type an app name
   in Title and switch Type, **then** the title stays in place and only the
   relevant fields appear below Type. For Login, I can leave Website / Application blank
   and use Show and Generate beside the password without leaving the field.
6. **Given** a mixed list, **when** I scan the rows, **then** each title
   has a type icon to its left and no second line repeating the type. I can
   confirm the type by opening details or using a screen reader.
7. **Given** my current folder cannot safely save the vault, **when** I
   choose **Save as a copy**, **then** I can select a different folder
   without a conflict. Sandi opens the new encrypted vault only after
   verification. Cancel or failure keeps the current location and my
   unlocked draft. The original stays untouched. A v1 original still opens
   in the old app.

### Edge Cases

| Situation | Expected result |
| --- | --- |
| Switch type in a new form with type-specific input | Ask before discarding that input. Declining keeps it. Confirming retains title and notes only. |
| A paste includes tabs, non-English text, blank lines or trailing spaces | Count the full input, including whitespace. A visual wrap adds no line break. Never silently shorten a paste. |
| A file has no extension, an unknown reported size or an inaccurate size | Apply the limit to the complete contents. Reject incomplete reads and anything beyond the limit. |
| A valid entry would push the saved vault above 64 MiB or 10,000 entries | Explain which vault limit applies. Preserve the last saved vault and let the user revise the entry. |
| Download destination exists, is the vault itself or cannot be written | Preserve existing files, report no success and offer another location. Warn if an interrupted write may have left a partial copy. |
| Vault locks during editing or while a picker is open | Discard pending input and confirmations. Ignore late selections. Show the existing discarded-change notice on unlock when applicable. |
| Another device changed the vault or saving fails | Use the existing [conflict choices](../../docs/features/conflicts.md) and [save failure rules](../../docs/howitwork/save.md). Never claim an unsaved change was saved. |

## Requirements

### Functional Requirements

- **FR-001** Sandi MUST offer exactly the three types in the table, default
  to Login and show Title before Type in Add entry. Only the selected
  type’s fields and actions appear between Type and Notes. A saved
  entry MUST retain its type during edits.
- **FR-002** All types MUST follow the [existing title, notes, save and delete
  rules](../../docs/features/entries.md). Login MUST retain its current optional
  fields, limits, generator and empty-password edit behavior. Label the URL
  and username fields **Website / Application** and **Username / ID**. Group Show and
  Generate together at the right edge of the password field.
- **FR-003** Secret Text MUST accept 1–65,536 bytes of text, including typed
  and pasted line breaks. Enter MUST insert a line break. Save, reveal and copy
  MUST preserve characters, spacing, blank lines and any final line break.
- **FR-004** Passwords MUST start masked in forms and details. Show or Reveal
  MUST be explicit. Hide, navigation and locking MUST remove revealed content.
  Copy MUST follow [existing clipboard protections](../../docs/features/search-and-copy.md),
  including clearing only an unchanged copy after the configured timeout.
- **FR-005** Editing either new type MUST keep the existing secret unless the
  user supplies and saves a valid replacement. Cancel MUST discard edits.
  Switching a new entry's type MUST follow the discard rule above.
- **FR-006** Secret File MUST accept one readable local file of 1–262,144 bytes
  regardless of extension. Label the action **Upload file**. Show the
  maximum before selection and the chosen
  name and actual size before saving. Keep the contents and filename inside
  the vault without retaining the source path or changing the source.
- **FR-007** Secret File retrieval MUST require **Download**, a warning and
  fresh master password verification for each copy. Suggest the original
  filename in a user-chosen location. Never overwrite an existing file,
  preview, execute or copy file contents to the clipboard.
- **FR-008** Lists MUST place an icon beside each title, using a key for Login,
  text lines for Secret Text and a folded page for Secret File. Omit type
  subtitles, secret values and filenames. Show the type in details and
  include it in the accessible name of each row. Icon actions MUST have
  accessible names and show their labels on hover or keyboard focus.
  Search MUST match title for all types and URL and username for
  Login only. Notes, filenames and secret contents MUST never contribute matches.
- **FR-009** Sandi MUST use **KB** in entry size labels, hints and error
  messages. For display, Sandi counts 1,024 bytes per KB. Enforce the exact
  byte limits before rounding any displayed size, along with the vault limits above.
  Failures MUST identify the problem and a corrective action without echoing secrets. No truncated or partial entry may be saved.
- **FR-010** All types MUST work offline on desktop and Android. One encrypted
  vault or encrypted backup MUST carry all saved contents, types and metadata.
  Sandi MUST leave no separate plaintext files except an explicit download.
- **FR-011** Locking MUST clear displayed secrets, pending input, download
  approvals and Sandi's unchanged clipboard copy. No secret or filename may
  appear in logs, errors, notifications, window titles or recent-app previews.
- **FR-012** Every released vault MUST open with its entries treated as Login
  when no type was recorded. A required upgrade MUST explain older app access,
  require consent on save and preserve an encrypted pre-upgrade backup. If the
  backup cannot be kept, the upgrade MUST stop without replacing the original.
  Every version MUST be saved atomically. If the current location cannot
  support a safe save, offer **Save as a copy** in another folder. Explain
  older app access before creating an upgraded copy. A separate copy MUST
  use a new file. Switch vaults only after verifying the copy.

### Key Entities

| Entity | Meaning |
| --- | --- |
| Vault entry | A titled item with optional notes and exactly one type. Its type determines the available fields and retrieval actions. |
| Secret Text value | The complete private text of one entry. Notes are separate and never included in Copy. |
| Stored file | One snapshot with its original filename, size and contents. Changes to the source or a downloaded copy do not affect it. |

## Success Criteria

### Measurable Outcomes

- **SC-001** In a walkthrough on each platform, a first-time user can choose
  the right type for a login, recovery codes and a key file and save all three
  without help or invented usernames.
- **SC-002** All text samples at 1, 1,024, 1,025 and 65,536 bytes match after
  reopening and copying, including a multiline sample with a trailing newline.
  All file samples at 1 byte and 262,144 bytes match byte for byte after transfer from
  desktop to Android and back using only an encrypted vault copy.
- **SC-003** Across all empty, one-byte-over-limit, over-capacity and failed
  replacement tests, zero entries are partially saved or lost. Every download
  cancelled before destination confirmation, denied authorization or locked
  before the first byte leaves zero files. An unverified cleanup fails this check.
- **SC-004** Every previous-release sample opens with all original fields and
  settings intact. In every upgrade test, the old app can open the retained
  original or backup. A mixed vault of 1,000 entries returns search results in
  under 100 ms on a typical laptop and a mid-range Android phone.

## Assumptions

- These are vault entries. The master password and the way users unlock Sandi
  stay the same. The feature uses the existing lock, backup and conflict flows.
- The limits of 64 KB for text and 256 KB per file allow long blocks
  of text and small key files while keeping the [64 MiB vault limit](../../docs/vault-format.md).
  Text size counts UTF-8 bytes. A whitespace-only password is nonempty.
- **Upload file** selects a local file for the vault. **Download** saves a
  copy to the device. Both actions work offline without contacting a service.
  Each file stands alone. Multiple attachments, type conversion, bulk upload
  and in-app file viewing are outside this release.
