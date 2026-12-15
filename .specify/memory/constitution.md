# OnePass Constitution

**Purpose**: People have too many passwords to remember. OnePass lets the user remember exactly
one master password and keep every other password in a single encrypted file that they store
wherever they want. Every principle below serves that goal: one password to remember, one file
to carry, and nothing that can leak it.

## Core Principles

### I. Offline-Only, Zero Network (NON-NEGOTIABLE)

OnePass is a fully offline password manager.

- The application MUST NOT open any network connection: no accounts, no servers, no sync APIs,
  no telemetry, no analytics, no crash reporting, no remote update checks, no favicon fetching.
- Syncing across devices is the user's responsibility and happens outside the app, by placing
  the vault file in any folder they choose (for example a Google Drive, Dropbox, iCloud or
  OneDrive folder, a USB drive, or an email attachment).
- Every feature MUST work with networking disabled at the OS level.
- Adding any dependency or code path capable of network I/O is a constitutional violation and
  MUST be rejected in review.

**Rationale**: No network means no remote attack surface, no vendor that can be breached, and
no way for secrets to leave the device except as the encrypted file the user moves themselves.

### II. No Database: One Portable Encrypted Vault File

- All user data MUST live in a single self-contained, encrypted vault file. No database engine
  (SQLite, IndexedDB, embedded KV stores, etc.), no server, and no hidden side files holding
  secrets or metadata.
- The vault file MUST be portable: copying that one file to any location or device, and opening
  it with OnePass plus the master password, MUST restore the full vault.
- The app MUST let the user choose where the vault file is stored and MUST work with any
  ordinary filesystem path, including folders synced by cloud storage clients.
- The vault file format MUST be versioned and documented in the repository (a format
  specification), so that it can be read by future versions and audited independently.
- Non-secret app preferences (e.g. recently opened vault paths, UI settings) MAY be stored
  locally, but MUST NOT contain any vault content, entry names, or key material.

**Rationale**: A single file is the simplest thing to back up, sync, and reason about, and it
lets the user keep full control of where their data lives.

### III. Zero-Knowledge on Untrusted Storage (NON-NEGOTIABLE)

The threat model assumes the vault file WILL end up in an attacker's hands (a compromised cloud
account, a lost USB drive, a leaked backup).

- The entire vault payload MUST be encrypted, including metadata: entry titles, URLs, usernames,
  notes, tags, folder structure, and timestamps. Only the minimum header needed to decrypt
  (format version, KDF parameters, salt, nonce) MAY be stored in plaintext.
- The master password and derived keys MUST never be written to disk in any form.
- There MUST be no recovery backdoor, escrow key, or "forgot password" bypass. Losing the
  master password means losing the vault, and the UI MUST state this clearly at vault creation.
- Opening a vault with a wrong password or a tampered file MUST fail without revealing any
  plaintext or partial contents.

**Rationale**: Users are invited to put the vault on third-party storage, so the file alone
must be safe against an offline attacker with unlimited time.

### IV. Proven Cryptography Only (NON-NEGOTIABLE)

- Key derivation MUST use Argon2id with parameters stored in the vault header. Defaults MUST be
  at least 64 MiB memory, 3 iterations, parallelism 1–4, with a 16-byte (or larger) random
  salt. Parameters MAY be raised but never lowered below this floor.
- Vault encryption MUST use an authenticated cipher: AES-256-GCM or XChaCha20-Poly1305. The
  plaintext header MUST be bound as associated data (AAD) so any header tampering is detected.
- A fresh random salt and nonce MUST be generated from the OS CSPRNG on every vault save. Nonce
  reuse under the same key is forbidden.
- Password generation MUST use the OS CSPRNG with unbiased selection (no modulo bias).
- Cryptographic primitives MUST come from well-maintained, widely reviewed libraries.
  Hand-written cipher, KDF, or random-number code is forbidden.
- Changing any algorithm or minimum parameter requires a constitution amendment and a vault
  format version bump with a migration path.

**Rationale**: Home-made crypto is the most common way password managers fail. Proven,
authenticated constructions with a memory-hard KDF make offline brute force impractical.

### V. Vault Integrity & Data Durability

- Saving MUST be atomic: write to a temporary file in the same directory, flush to disk, then
  rename over the original. A crash or power loss mid-save MUST leave either the old or the new
  vault fully intact, never a corrupted file.
- The app MUST keep at least one previous encrypted version (e.g. `vault.bak`) next to the vault
  so the last good state can be restored.
- Before saving, the app MUST detect whether the vault file changed on disk since it was opened
  (e.g. updated by a cloud sync client from another device) and MUST NOT silently overwrite
  those changes. The user MUST be offered a merge or a choice of which copy to keep.
- Newer app versions MUST be able to open every older vault format version. Upgrading the
  format on save MUST be explicit and MUST keep a backup of the old-format file.
- Export to an unencrypted format, if offered, MUST require re-entering the master password and
  MUST show a clear warning.

**Rationale**: A password manager that loses or corrupts data is as harmful as one that leaks it,
and cloud sync clients make concurrent edits a real scenario.

### VI. Secret Hygiene at Runtime

- Plaintext secrets and keys MUST be held in memory for the shortest practical time and zeroed
  after use where the language and runtime allow it.
- Secrets MUST NOT appear in logs, error messages, crash dumps, temp files, or debug output.
- The vault MUST auto-lock after a configurable idle period (default no longer than 5 minutes)
  and on OS sleep or screen lock where the platform exposes it. Locking MUST discard derived
  keys and decrypted content.
- Passwords copied to the clipboard MUST be cleared automatically after a timeout (default 30
  seconds or less), and only if the clipboard still holds the copied value.
- Passwords MUST be masked in the UI by default, with an explicit reveal action.

**Rationale**: Encryption at rest is wasted if secrets leak through memory, logs, or the
clipboard while the vault is open.

### VII. Security Verified by Tests

- Crypto and vault-format code MUST be developed test-first: the tests are written and seen to
  fail before the implementation.
- Required tests, all of which MUST pass before any merge:
  - Encrypt/decrypt round-trip for every supported format version.
  - Known-answer tests against published test vectors for the KDF and cipher.
  - Wrong-password rejection and tamper detection (flip a bit in the header, in the ciphertext,
    and in the auth tag; each MUST fail closed).
  - Format compatibility fixtures: committed sample vaults from each released format version
    MUST continue to open.
  - Atomic-save tests that simulate interruption and confirm the vault is not corrupted.
  - A check that the built app makes no network calls (Principle I).

**Rationale**: Security properties that are not tested regress silently. Fixtures and tamper
tests make the guarantees in Principles III–V enforceable.

## Security Requirements & Constraints

- **Dependencies**: Keep third-party dependencies to the minimum. Each new dependency MUST be
  justified in its plan, pinned to an exact version, and checked for network capability,
  maintenance status, and known vulnerabilities. Lockfiles MUST be committed.
- **Platform and stack**: The language, UI toolkit, and target platforms are chosen per feature
  in `/speckit-plan`, but every choice MUST satisfy Principles I–VII. A stack that cannot zero
  memory, reach the OS CSPRNG, or perform atomic renames MUST document how it compensates.
- **Format specification**: The vault format specification (header layout, KDF and cipher
  identifiers, versioning rules) MUST be kept in the repository and updated in the same change
  as any format change.
- **Threat model**: A written threat model MUST exist in the repository and state what OnePass
  protects against (offline attacker holding the vault file, file tampering, sync conflicts) and
  what it does not (a compromised OS, keyloggers, an attacker with access to the unlocked
  session).
- **Password policy**: Master password creation MUST show a strength estimate and reject
  trivially weak passwords. The password generator MUST support configurable length (default at
  least 20 characters) and character sets.

## Development Workflow & Quality Gates

- Every plan produced by `/speckit-plan` MUST pass a Constitution Check against Principles
  I–VII before research and again after design. Any deviation MUST be recorded in the plan's
  Complexity Tracking table with a justification; deviations from NON-NEGOTIABLE principles are
  not permitted.
- Every change touching cryptography, the vault format, key handling, or file saving MUST be
  reviewed specifically for constitutional compliance, and the review MUST name which
  principles were checked.
- A change that alters the vault format MUST include: a format version bump, an updated format
  specification, a new compatibility fixture, and a migration test from the previous version.
- CI (or the local pre-merge check) MUST run the full test suite from Principle VII,
  dependency vulnerability scanning, and a scan for accidental secret or plaintext logging.
- Releases MUST state the vault format version they read and write.

## Governance

- This constitution supersedes all other project practices, guides, and conventions. Where a
  spec, plan, or task conflicts with it, the constitution wins and the artifact MUST be fixed.
- **Amendments**: Proposed by changing this file through `/speckit-constitution`, with a Sync
  Impact Report describing the change. An amendment that weakens a security guarantee MUST
  explain the threat-model impact and include a migration plan for existing vaults.
- **Versioning policy** (semantic versioning of this document):
  - MAJOR: a principle is removed or redefined in a backward-incompatible way, or a security
    guarantee is weakened.
  - MINOR: a principle or section is added, or guidance is materially expanded.
  - PATCH: clarifications, wording, and typo fixes with no change in meaning.
- **Compliance review**: Every spec, plan, task list, and code review MUST verify compliance with
  this document. `/speckit-analyze` findings that conflict with a principle are treated as
  CRITICAL. Any added complexity MUST be justified against Principle II's single-file model and
  the minimal-dependency rule.

**Version**: 1.0.0 | **Ratified**: 2026-12-15 | **Last Amended**: 2026-12-15
