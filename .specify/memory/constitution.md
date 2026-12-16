# Sandi Constitution

**Purpose**: People have too many passwords to remember. Sandi (Indonesian for "password")
lets the user remember exactly one master password and keep every other password in a single
encrypted file that they store wherever they want. Every principle below serves that goal: one
password to remember, one file to carry, and nothing that can leak it.

## Core Principles

### I. Offline-Only, Zero Network (NON-NEGOTIABLE)

Sandi is a fully offline password manager.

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
  it with Sandi plus the master password, MUST restore the full vault.
- A vault file is identified by the Sandi signature at its start, never by its file name or
  extension. New vaults get the default extension `.sandi`.
- The app MUST let the user choose where the vault file is stored and MUST work with any
  ordinary filesystem path, including folders synced by cloud storage clients.
- The app accesses the vault only through the OS filesystem or the system file picker (on
  Android, the Storage Access Framework). Cloud storage and sync (Google Drive, Dropbox,
  OneDrive, Syncthing, git) are done by separate apps outside Sandi; Sandi MUST NOT contain
  any built-in integration with them.
- On Android the app MUST ask for access to the folder that holds the vault, not only the file,
  so it can write the backup and save safely (Principle V).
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
- Newer app versions MUST be able to open every released vault format version. Upgrading the
  format on save MUST be explicit and MUST keep a backup of the old-format file.
- Export to an unencrypted format, if offered, MUST require re-entering the master password and
  MUST show a clear warning.

**Rationale**: A password manager that loses or corrupts data is as harmful as one that leaks it,
and cloud sync clients make concurrent edits a real scenario.

### VI. Secret Hygiene at Runtime

- Plaintext secrets and keys MUST be held in memory for the shortest practical time and zeroed
  after use where the language and runtime allow it.
- Secrets MUST NOT appear in logs, error messages, crash dumps, temp files, or debug output.
- The vault MUST auto-lock after a configurable idle period (default no longer than 5 minutes),
  on OS sleep or screen lock where the platform exposes it, and on mobile when the app goes to
  the background (after a grace period of at most 30 seconds). Locking MUST discard derived keys
  and decrypted content and clear any revealed secret from the screen.
- Passwords copied to the clipboard MUST be cleared automatically after a timeout (default 30
  seconds or less), and only if the clipboard still holds the copied value. On Android the clip
  MUST be marked sensitive so the system does not show it in clipboard previews.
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
- Beyond crypto, every layer is tested:
  - Domain and usecase code MUST have table-driven unit tests using in-memory fakes of the
    interfaces they depend on (no real file, UI, or clipboard).
  - Each UI flow MUST have an integration test that drives the UI through the toolkit's headless
    test driver against a vault in a temporary directory and checks what the user sees.

**Rationale**: Security properties that are not tested regress silently. Fixtures and tamper
tests make the guarantees in Principles III–V enforceable.

### VIII. Clean Architecture

Sandi follows clean architecture, in the same shape as the owner's reservin backend. Because
reservin is private and Sandi will be public (Principle XI), every rule MUST be written out in
this repository; nothing may depend on reading reservin. All application logic lives under
`internal/`; `main.go` only wires the layers together and runs.

```text
main.go                        wiring only: repositories → domains → usecases → ui → run
internal/ui/                   delivery: one screen or action = read input → one usecase
                               call → render result. No business rules.
internal/usecase/<case>/       one business case per package, one flow per method
internal/domain/<name>/        business rules of one domain (e.g. vault: entries and their
                               rules), behind an I<Name> interface; pure, no I/O
  repository/<x>_repository/   storage of the domain's data. There is no database: the
                               repository reads and writes the encrypted vault file
                               (format, encrypt/decrypt, atomic save)
internal/pkg/                  infrastructure with no Sandi business knowledge
                               (e.g. cryptobox, atomicfile, clipboard, passgen, apperror)
```

- Dependencies point inward: `ui` → `usecase` → `domain`. A domain defines its repository
  interface; the repository package imports the domain, never the reverse.
- Domain and usecase code MUST NOT import UI toolkit, clipboard, filesystem, or crypto
  packages directly. They depend on interfaces, and MUST be testable with in-memory fakes, no
  real file or UI.
- **A domain is one business thing; a usecase is one business case.** A usecase MUST NOT be
  named after a domain. Usecases never call other usecases; two domains never import each other.
- `ui` code MUST NOT call domains or repositories directly; each user action calls exactly one
  usecase method.
- These boundaries MUST be enforced by `golangci-lint` `depguard` rules, so `make lint` fails on
  a violation.
- File layout, naming, and style details are recorded in `docs/CONVENTIONS.md`, written with the
  first feature and modeled on reservin's backend conventions, adapted for a GUI app with no
  database. Changing it is not an amendment as long as this principle holds.

**Rationale**: Keeping crypto and file handling behind the repository, and business rules in a
pure domain, makes the security-critical code small, testable in isolation, and the same on
every platform.

### IX. Purposeful Functions, No Nested Calls

This is the owner's rule, carried over from reservin. It applies to usecase, domain, repository,
and ui code.

- A public method writes its logic in its own body, top to bottom.
- It MAY call: another layer's interface (usecase → domain → repository), `internal/pkg` or a
  library, and **at most one level** of a private helper that several methods reuse, kept in
  its own file (e.g. `helpers.go`). That helper MUST NOT call another private helper.
- Call chains like A → B → C within one layer are forbidden. A private function used by only
  one caller MUST be written inline instead.
- A function MUST earn its existence: it either implements a layer's interface or is reused.
  Functions that only wrap one call or one assignment (forwarders, trivial getters or mutators,
  closure helpers, injected `now func()`) are forbidden.

```go
// not this: Unlock → u.open → u.decrypt
func (u *usecase) Unlock(ctx context.Context, path string, pw []byte) error { return u.open(ctx, path, pw) }

// this
func (u *usecase) Unlock(ctx context.Context, path string, pw []byte) error {
	v, err := u.vaultDomain.Open(ctx, path, pw) // another layer's interface
	if err != nil {
		return err
	}
	// … the rest of the flow written here, step by step
}
```

**Rationale**: Code that reads top to bottom is easier to review, and in a password manager
every hidden hop is a place where a secret can be copied, logged, or left un-zeroed.

### X. Visual-First Documentation

Specs and plans show rather than tell: a diagram, table, or mockup is preferred over long prose.

| Stage | Plays the role of | MUST include | Tools |
|---|---|---|---|
| `/speckit-specify` | PRD: product requirements | archify user-flow diagram of each user story, archify vault state diagram (locked/unlocked) when it changes, and a Claude Artifact page presenting the requirements visually (stories, flows, acceptance criteria, screen mockups at desktop and phone size) | archify, Claude Artifact |
| `/speckit-plan` | TRD: technical design | archify diagrams of the layer architecture (Principle VIII), sequence diagrams of each crypto/file flow it adds or changes (create, unlock, save, sync conflict), and the vault file format layout when it changes. Changes to existing architecture are shown **before and after** | archify |

- Diagrams are saved as standalone HTML in `specs/###-feature/diagrams/`; requirement pages and
  mockups in `specs/###-feature/mockups/`. A published Artifact is also linked from `spec.md` or
  `plan.md` by URL: the HTML in the repo is the record, the link is for viewing.
- A spec that adds or changes a screen MUST include a mockup of it at desktop and Android phone
  size, and an archify screen flow showing how the user moves between screens.
- Visuals MUST NOT contain real secrets; use obviously fake sample data.
- Prose explains what a picture cannot (the why, edge cases, rules); it does not repeat it.

**Rationale**: A picture of a flow or a file format is reviewed in seconds; the same thing in
paragraphs is skimmed, and mistakes slip through.

### XI. Open-Source Ready

The repository is private for now but will be published. Everything is written as if it were
already public.

- Sandi is licensed under the **GNU General Public License, version 3 or later**
  (GPL-3.0-or-later). `LICENSE` at the repository root holds the full GPL-3.0 text, and README
  and NOTICE name the same license. Contributions are accepted under the same license.
- Every dependency MUST be compatible with GPL-3.0-or-later (e.g. MIT, BSD, ISC, Apache-2.0,
  LGPL, GPL-3.0). GPL-2.0-only and proprietary licenses are forbidden. Bundled assets that are
  not code (fonts, word lists) MAY use another free license (e.g. SIL OFL) if they ship as
  separate data. Every plan that adds a dependency or asset MUST record its license check.
- `NOTICE` MUST keep every copyright and license notice that a bundled third-party component's
  license requires.
- The repository MUST NOT contain secrets, real vaults, personal data, internal URLs, or
  references that only make sense with access to private repositories. Test fixtures use
  throwaway master passwords that are clearly marked as test-only.
- Specs, plans, conventions, the vault format specification, and the threat model MUST be
  understandable by an outside reader with only this repository.
- Before the repository goes public it MUST have a `README.md` (what it is, install, usage),
  a `SECURITY.md` (how to report a vulnerability privately), and a `CONTRIBUTING.md` pointing to
  this constitution and `docs/CONVENTIONS.md`.

**Rationale**: A password manager earns trust by being auditable. The GPL makes every
distributed copy of Sandi, including someone else's modified build, come with source anyone can
audit, so a closed fork cannot legally hide what it does. Writing for an outside reader from day
one avoids a painful cleanup, and accidental leaks, on the day it goes public.

## Security Requirements & Constraints

- **Dependencies**: Keep third-party dependencies to the minimum. Each new dependency MUST be
  justified in its plan, pinned to an exact version, and checked for network capability,
  maintenance status, and known vulnerabilities. Lockfiles MUST be committed.
- **Platform and stack**: Fixed by the Technology Stack & Architecture section below. Plans MAY
  choose libraries within it, but every choice MUST satisfy Principles I–XI.
- **Format specification**: The vault format specification (header layout, KDF and cipher
  identifiers, versioning rules) MUST be kept in the repository and updated in the same change
  as any format change.
- **Threat model**: A written threat model MUST exist in the repository and state what Sandi
  protects against (offline attacker holding the vault file, file tampering, sync conflicts) and
  what it does not (a compromised OS, keyloggers, an attacker with access to the unlocked
  session).
- **Password policy**: Master password creation MUST show a strength estimate and reject
  trivially weak passwords. The password generator MUST support configurable length (default at
  least 20 characters) and character sets.
- **Release integrity**: Every release MUST publish SHA-256 checksums for all binaries and APKs, and
  builds MUST be reproducible (`-trimpath`, pinned Go version, no build-time timestamps) so
  anyone can rebuild from the tag and get identical binaries. Signing the checksums (e.g.
  cosign or minisign) MUST be added before the first public release.

## Technology Stack & Architecture

- **Language**: Sandi MUST be written in Go (latest stable release at the time of each plan),
  using Go modules with `go.mod` and `go.sum` committed.
- **Cryptography sources**: Crypto MUST come from the Go standard library (`crypto/aes`,
  `crypto/cipher`, `crypto/rand`, `crypto/subtle`) or the Go team's `golang.org/x/crypto`
  (`argon2`, `chacha20poly1305`). Other crypto libraries require a constitution amendment.
- **Interface**: A graphical app built with **Fyne**, from one Go codebase, for desktop (macOS,
  Windows, Linux) and **Android**. iOS is a planned later target; its plan MUST re-check
  Principles I and VI against iOS limits, and how iOS builds can be distributed under
  GPL-3.0-or-later. There is no CLI in the current phase.
- **Layered architecture**: As defined in Principle VIII. The vault format, cryptography, and file
  I/O sit behind the repository and `internal/pkg`, so another interface can be added later
  without changing crypto code.
- **Distribution**: One release artifact per platform (desktop binaries and a signed Android
  APK), built from a tagged commit, through channels whose terms allow GPL-3.0 (direct download,
  Google Play, F-Droid; not the Apple App Store). CGO is allowed because the UI toolkit
  requires it; builds MUST still be reproducible as far as each platform's toolchain allows, and
  the plan MUST document any platform where they are not.
- **Go-specific secret handling** (applies Principle VI):
  - Master passwords, keys, and decrypted secrets MUST be held in `[]byte`, never in `string`,
    and zeroed with an explicit loop or `clear()` immediately after use.
  - Converting a secret to `string` is allowed only where an external API requires it, and the
    plan MUST name each such place.
  - Comparisons involving secrets or MACs MUST use `crypto/subtle.ConstantTimeCompare`.
- **UI-specific secret handling** (applies Principle VI):
  - Password fields MUST be masked and MUST tell the keyboard not to learn or suggest their
    input (no autocorrect, no personalized learning).
  - Secrets MUST NOT appear in window titles, notifications, or recent-apps previews. On Android
    the app MUST block screenshots and screen recording of its windows (secure window flag).
  - Secrets MUST NOT be accepted as command-line arguments or environment variables.
- **Errors**: Errors are `apperror` values with a stable, documented `code`, shown to the user
  as a plain-language message. A wrong master password and a tampered or corrupted ciphertext
  MUST produce the same error, so an attacker learns nothing from the difference.
- **Performance budgets**: Unlocking a vault SHOULD take 0.5–1 second on a typical laptop and
  at most 2 seconds on a mid-range Android phone; Argon2id parameters are tuned to that target
  but MUST NOT go below Principle IV's floor. Searching entries MUST return in under 100 ms for a
  vault with 1,000 entries on both. Plans MUST
  state how each budget is measured.
- **No-network enforcement** (applies Principle I):
  - CI MUST fail if the application's import graph (`go list -deps ./...`) includes `net`,
    `net/http`, or any other networking package, except where the Go standard library or the
    UI toolkit requires it without opening connections and the plan documents why.
  - The Android app MUST NOT declare the `INTERNET` permission, so the OS itself blocks network
    access. CI MUST check the built APK's manifest for it.

## Code & Collaboration Conventions

- **Language**: English everywhere in the repository: UI text (labels, messages, help),
  code, identifiers, comments, commit messages, specs, plans, and docs.
- **Comments**: A comment is one line, or there is none. If it needs more, the name or code is
  not clear enough, or the reason belongs in the spec: cite it instead (`// research R2`). No
  comment at the end of a code line. Inside a function body, comment only a step that is not
  obvious, on the line above it. A doc comment on an exported name is one line, and only when
  the name does not already say it.
- **Branches**: `<type>/<short-name>` in kebab-case, where the type matches the commit type:
  `feat/` (a feature), `fix/` (a bug fix), `docs/` (docs only), `refactor/` (no behaviour
  change), `chore/` (tooling, config, dependencies). A Spec Kit feature branch drops the number:
  the spec lives in `specs/001-vault-basics/` and the branch is `feat/vault-basics`.
- **Commits**: Conventional Commits, `<type>: <summary>` in lowercase imperative, with the same
  types as branches. Spec Kit work names the spec number (`docs: 001 plan`,
  `feat: 001 vault basics`). Constitution changes read
  `docs: amend constitution to vX.Y.Z (<what changed>)`.

## Development Workflow & Quality Gates

- Features follow Spec Kit: `/speckit-specify` (PRD) → `/speckit-clarify` (as needed) →
  `/speckit-plan` (TRD) → `/speckit-tasks` → `/speckit-implement`. Specs are committed under
  `specs/`, with the visuals Principle X requires. Work never happens on `main`.
- Every plan produced by `/speckit-plan` MUST pass a Constitution Check against Principles
  I–XI before research and again after design. Any deviation MUST be recorded in the plan's
  Complexity Tracking table with a justification; deviations from NON-NEGOTIABLE principles are
  not permitted.
- Every change touching cryptography, the vault format, key handling, or file saving MUST be
  reviewed specifically for constitutional compliance, and the review MUST name which
  principles were checked.
- A change that alters a released vault format MUST include: a format version bump, an updated
  format specification, a new compatibility fixture, and a migration test from the previous
  version.
- A format version that has never been released MAY change in place, with no version bump and
  no migration, because no user holds such a vault. The change MUST still update the format
  specification and replace the compatibility fixture. Feature 002 used this rule to replace the
  pre-release signature, made under the product's former name, with the Sandi signature; Sandi
  does not open files that carry the old signature.
- CI (or the local pre-merge check) MUST run the full test suite from Principle VII,
  `golangci-lint` with the layer rules from Principle VIII, dependency vulnerability scanning,
  and a scan for accidental secret or plaintext logging.
- Code review MUST reject nested private call chains and wrapper-only functions (Principle IX).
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

**Version**: 2.0.0 | **Ratified**: 2026-12-15 | **Last Amended**: 2026-12-16
