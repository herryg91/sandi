# Contract: Error Codes

Every error the user can see is an `apperror` value with a stable `code`, shown as the plain
message below. Codes never change meaning once released. None of them carries a secret, an
entry title or a file's contents.

| Code | Message shown | When | Spec |
|---|---|---|---|
| `VAULT_NOT_SANDI` | This file is not a Sandi vault | wrong signature, or the file is too short | Story 2 #5 |
| `VAULT_WRONG_PASSWORD_OR_DAMAGED` | Wrong master password or damaged vault file | AEAD failure, a header out of bounds, or a payload that breaks its rules | FR-008 |
| `VAULT_NEWER_VERSION` | This vault needs a newer version of Sandi | format version greater than supported | Edge cases |
| `VAULT_NOT_FOUND` | Vault file not found | the last vault or the picked file is missing | Edge cases |
| `VAULT_UNREADABLE` | Could not read the vault file | an I/O error, or a cloud file not yet downloaded | Edge cases |
| `VAULT_EXISTS` | A file with this name already exists. Choose another name | create onto an existing file | Story 1 #4 |
| `VAULT_NO_WRITE_PERMISSION` | Can't save: Sandi has no permission to write to this folder | any save in a read-only folder | Edge cases |
| `VAULT_FOLDER_NOT_LOCAL` | On Android, Sandi saves to this device only. Choose a folder on the device, then copy the file to Google Drive or Dropbox yourself. | on Android, a folder picked from another provider, such as Dropbox | FR-002a |
| `VAULT_CHANGED_ON_DISK` | This vault was changed on another device | the fingerprint differs on save; opens the three-choice dialog | Story 6, FR-023 |
| `VAULT_SAVE_FAILED` | Could not save the vault. Your change is kept until the vault locks | any other write error | FR-024 |
| `VAULT_LOCKED` | The vault is locked | a call that needs Unlocked (e.g. a timer racing a lock) | — |
| `MASTER_PASSWORD_WEAK` | Master password is too weak: `<reason>` | strength level Weak | Story 1 #2 |
| `MASTER_PASSWORD_MISMATCH` | Passwords do not match | confirm ≠ master | Story 1 #3 |
| `MASTER_PASSWORD_NOT_ACKNOWLEDGED` | Tick the box to confirm you understand the master password cannot be recovered | box not ticked | Story 1 #1 |
| `ENTRY_TITLE_REQUIRED` | Title is required | empty title after trimming | Story 1 #6 |
| `ENTRY_FIELD_TOO_LONG` | `<Field>` can be at most `<n>` characters | a field over its limit | Edge cases |
| `ENTRY_NOT_FOUND` | This entry no longer exists | the ID is gone (e.g. after Reload theirs) | — |
| `GENERATOR_NO_CHARSET` | Choose at least one character type | every type off | Story 4 #3 |
| `GENERATOR_LENGTH_RANGE` | Length must be between 8 and 128 | length out of range | FR-017 |
| `SETTINGS_OUT_OF_RANGE` | `<Setting>` must be between `<min>` and `<max>` | a setting out of range | Story 7 #3 |
| `CLIPBOARD_UNAVAILABLE` | Could not use the clipboard | the platform clipboard failed | — |

Rules:

- `VAULT_WRONG_PASSWORD_OR_DAMAGED` is produced in exactly one place, the repository's open
  path. Every cause in its row maps to it, so an attacker cannot tell them apart. A test asserts
  that every tamper case gives the same code and message.
- Wrapped Go errors are kept for logs in development builds only, and never include a path in
  release builds. Development logs never include secrets: `forbidigo` bans logging in the domain
  and repository packages.
