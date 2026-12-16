# Feature Specification: Rebrand OnePass to Sandi, and Relicense under GPL-3.0

**Feature Branch**: `feat/rebrand-sandi` (not created yet)

**Created**: 2026-12-16

**Status**: Draft

**Input**: User description: "Rebranding name sebelumnya onepass -> sandi... + licensenya review
oke Apache atau mending mit / gnu" (Rename the product from OnePass to Sandi, and review whether
Apache-2.0 is the right license or whether MIT or GNU GPL would be better.)

## Clarifications

### Session 2026-12-16

- Q: Keep Apache-2.0, switch to MIT, or switch to GPL-3.0-or-later? → A: **GPL-3.0-or-later**.
  Anyone who distributes Sandi or a modified Sandi must publish its source; closed-source forks
  and the Apple App Store are given up on purpose (License review).
- Q: Does the vault's internal file signature stay "ONEPASS", change with old files still
  readable, or change with no compatibility? → A: **Change it, with no compatibility.** Nothing
  has been released, so no user holds a OnePass vault. Sandi does not open OnePass files; the
  OnePass test vault is replaced by a Sandi one.
- Q: What must README explain? → A: How the password manager works, how it keeps passwords
  safe, and which cases are covered and which are not (FR-019).
- Q: What else must README do, as the page outside readers see first? → A: Sell the features,
  and carry a disclaimer (FR-020, FR-021).
- Q: Add SECURITY.md and CONTRIBUTING.md? → A: Yes (FR-022).
- Q: May the rebrand itself be visible in public? → A: **No.** Spec 002 stays in this private
  repository only; README, docs, the constitution and spec 001 never mention another name; the
  public repository starts with a fresh history (FR-012, FR-023).
- Q: May "onepass" stay anywhere in the code? → A: **No.** Not in the module path
  (`github.com/herryg91/onepass`), imports, identifiers, strings, comments, tests, test data or
  build files (FR-012).

## Why

- **Name**: "Sandi" is Indonesian for *password* (from *kata sandi*). It is short, easy to say and
  says what the app is for. "OnePass" sounds close to an existing commercial password manager,
  which invites confusion and trademark trouble once the repository is public (Constitution XI).
- **Timing**: Nothing has been released yet (version 0.1.0, no tags) and the repository is
  already called `sandi`. Renaming is cheapest now: no installed users, no vaults in the wild, no
  published links, no outside contributors. The same is true of the license change: with one
  copyright holder and no outside contributions, the license can be changed today without asking
  anyone.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The user sees one name: Sandi (Priority: P1)

A person installs and runs the app. Everywhere they look, the app calls itself **Sandi**: the
window title, the app name in the dock, taskbar or launcher, the welcome and unlock screens,
dialogs, error messages, the Android app label, and the installer or package file name. Nothing
on screen still says "OnePass".

**Why this priority**: This is the rebrand itself. Two names in one product looks unfinished and
makes people wonder whether they downloaded the right thing, which is a trust problem for a
password manager.

**Independent Test**: Build and run the desktop app and the Android build; walk through every
screen in the screen flow (welcome, create, open, unlock, list, details, form, generator,
settings, conflict, lock) and check that each shows "Sandi" and none shows "OnePass".

**Acceptance Scenarios**:

1. **Given** a fresh install, **When** the user launches the app, **Then** the window title,
   app menu and launcher label read "Sandi".
2. **Given** any screen or dialog in the app, **When** it is shown, **Then** no text on it
   contains "OnePass".
3. **Given** the user picks a file that is not a vault, **When** they try to open it, **Then**
   the message says the file is not a Sandi vault.
4. **Given** a release build, **When** the user looks at the downloaded file or installed app,
   **Then** its name is "Sandi" (for example `Sandi.app`, `Sandi.apk`, `sandi` binary).

---

### User Story 2 - Vaults are Sandi vaults (Priority: P1)

A user creates a vault. The suggested file name ends in `.sandi`, and the file itself identifies
as a Sandi vault. Opening, unlocking, saving, backups and conflict handling work exactly as they
did before the rename. A file made by a pre-release OnePass build is not a Sandi vault and is
refused like any other foreign file.

**Why this priority**: The vault file is the product (Constitution II). Its name and identity
must match the app, and the rename must not weaken anything about how it is kept safe.

**Independent Test**: In a fresh Sandi install, create a vault, add entries, lock, unlock, edit,
force a save conflict, and reopen. Then open the committed Sandi test vault with its test-only
master password, and try to open a file with the old OnePass signature.

**Acceptance Scenarios**:

1. **Given** the user creates a new vault, **When** the save dialog appears, **Then** the
   suggested file name ends in `.sandi`.
2. **Given** a vault created by Sandi, **When** someone looks at its raw header, **Then** it
   starts with the Sandi signature described in the vault format document.
3. **Given** a Sandi vault, **When** the user unlocks, edits, saves and reopens it, **Then**
   every entry is intact and a backup is kept, as before the rename.
4. **Given** a save conflict on `x.sandi`, **When** the user saves theirs as a copy, **Then** the
   copy is named like `x (conflict YYYY-MM-DD HHMM).sandi`.
5. **Given** a file made by a OnePass build, **When** the user tries to open it, **Then** Sandi
   refuses it with the "not a Sandi vault" message, and the file is not changed.

---

### User Story 3 - The repository reads as Sandi to an outside reader (Priority: P2)

A developer finds the repository on GitHub. The README, the docs, the build commands, the source
module path, the constitution, the agent notes and the design system all say Sandi. Nothing
outside this private spec says the product ever had another name.

**Why this priority**: The repository will be public (Constitution XI). Leftover names in docs
and code confuse contributors and reviewers, but they do not hurt users, so P2.

**Independent Test**: Search the repository for "onepass" (any case) and for words that reveal a
rename. Nothing is found outside `specs/002-rebrand-sandi/` (FR-012). All tests and checks pass.

**Acceptance Scenarios**:

1. **Given** the repository, **When** a reader opens README.md, **Then** it introduces Sandi,
   never mentions another name, and its build commands produce `sandi`.
2. **Given** README.md, **When** a non-technical reader reads it, **Then** they can say how
   Sandi protects a leaked vault file, and name at least three situations it does not cover
   (FR-019).
3. **Given** the docs index, **When** a reader follows any page, **Then** it describes Sandi.
4. **Given** a case-insensitive search for "onepass", **When** it runs over the repository,
   **Then** every match is on the allowed list, and none is in the code.
5. **Given** the source module path and every import, **When** a reader looks at them, **Then**
   they use `github.com/herryg91/sandi`.

---

### User Story 4 - Sandi is published under GPL-3.0-or-later (Priority: P2)

Anyone who reads the repository, contributes, or wants to reuse the code sees one license,
GPL-3.0-or-later, and why it was chosen. Anyone who ships Sandi, or a changed Sandi, has to
publish its source, so every Sandi in circulation can be audited.

**Why this priority**: The license must be settled before the repository goes public, and
changing it later needs every contributor's consent. It does not change the app's behaviour.

**Independent Test**: Read LICENSE, NOTICE, README and the constitution; they all name
GPL-3.0-or-later, and every dependency and bundled asset has a recorded compatibility result.

**Acceptance Scenarios**:

1. **Given** the repository, **When** a reader opens LICENSE, **Then** it holds the full,
   unmodified text of the GNU General Public License version 3.
2. **Given** README, NOTICE, the constitution and the app's About or Settings screen (if it shows
   a license), **When** they mention the license, **Then** they all say GPL-3.0-or-later.
3. **Given** every dependency and bundled asset (UI toolkit, system libraries, fonts, the
   common-password list), **When** checked against GPL-3.0-or-later, **Then** each is
   compatible and keeps its own required notice in NOTICE.
4. **Given** the constitution, **When** a reader checks the dependency rule, **Then** it allows
   only licenses compatible with GPL-3.0-or-later.

---

### Edge Cases

- **App identity changes**: The app's identifier changes with the name, so the OS treats Sandi
  as a new app. Remembered settings (last opened vault, auto-lock time, clipboard timeout) are
  not carried over from OnePass. On Android, a OnePass build already installed sits next to
  Sandi instead of being upgraded and must be uninstalled by hand.
- **A OnePass vault on the owner's machine**: Refused (User Story 2, scenario 5). There is no
  import and no converter. The owner has confirmed no OnePass vault holds real data.
- **A OnePass vault named `x.sandi`, or a Sandi vault renamed to `x.onepass`**: The extension
  does not decide anything; the signature inside the file does. The first is refused, the second
  opens.
- **A file named `.sandi` that is not a vault**: refused with the "not a Sandi vault" message,
  exactly as before.
- **Backup and temporary files**: The backup (`<name>.bak`) and temporary save files keep the
  vault's own file name.
- **Screen readers**: The app name read aloud by accessibility tools is "Sandi".
- **History**: The 001 spec, plan, research, tasks, contracts, diagrams and mockups are rewritten
  to say Sandi, with the Sandi signature and `.sandi` names, as if the product had always been
  called Sandi. Diagrams are rendered again from their sources.

## Requirements *(mandatory)*

### Functional Requirements

**Name in the product**

- **FR-001**: Every user-visible text (window titles, app and launcher names, screens, dialogs,
  messages, notifications, accessibility labels) MUST say "Sandi" and never "OnePass".
- **FR-002**: Built artifacts MUST be named after Sandi: the desktop binary `sandi`, the macOS
  app `Sandi.app`, the Android package `Sandi.apk`, with the app identifier
  `io.github.herryg91.sandi` on every platform.
- **FR-003**: Error codes, environment variables and other names that a user, tester or log
  reader can see MUST use the Sandi name (for example the "not a vault" error code).

**Vault files**

- **FR-004**: A vault file MUST begin with a Sandi signature in place of the OnePass one. The
  signature keeps its length and position, so the rest of the header is unchanged.
- **FR-005**: The vault format version number MUST stay 1: format version 1 with the OnePass
  signature was never released, so the Sandi signature defines format version 1 from now on.
- **FR-006**: A file whose signature is not the Sandi signature, including every OnePass vault,
  MUST be refused with the "not a Sandi vault" error, without reading further and without
  changing the file.
- **FR-007**: A new vault MUST get the default file name ending `.sandi`, and the file picker
  MUST offer `.sandi` files. Saving an existing vault MUST keep its current file name.
- **FR-008**: Backups, temporary files and conflict copies MUST keep the name and extension of
  the vault they belong to.
- **FR-009**: The rename MUST NOT change the encryption, key derivation, their parameters, the
  header binding, or any other security property of the vault. Only the signature bytes change.
- **FR-010**: The vault format document MUST describe the Sandi signature, and the committed
  OnePass test vault MUST be replaced by a Sandi test vault (test-only master password), which
  every later version MUST keep opening (Constitution VII).

**Repository**

- **FR-011**: README, NOTICE, `docs/`, the agent notes, the design system, `specs/001-vault-basics/`
  (text, diagram sources and rendered diagrams, mockups), the build files, the source module path,
  the comments and the tests MUST use the Sandi name.
- **FR-012**: After the change, the code MUST NOT contain "onepass" in any case: no source file,
  test, test data file name, module or import path (`github.com/herryg91/onepass` becomes
  `github.com/herryg91/sandi`), identifier, error code, environment variable, string, comment,
  build file, app manifest, lint config or ignore rule. Outside the code, the old name MUST NOT
  appear either: not in README, `docs/`, the constitution, the design system or
  `specs/001-vault-basics/`, and nothing may say the product was renamed. The only exception is this feature's own folder,
  `specs/002-rebrand-sandi/`, which stays in the private repository and is left out of the public
  one (FR-023). Anything else is a defect.
- **FR-013**: All existing tests, the no-network check and the release checks MUST pass after the
  change, plus tests that a Sandi vault opens and that a file with any other signature is
  refused. Those tests MUST NOT spell out the old name, not even as signature text.

**License**

- **FR-014**: Sandi MUST be licensed under **GPL-3.0-or-later**. LICENSE MUST hold the full GPL-3.0
  text; README, NOTICE and the constitution MUST name GPL-3.0-or-later.
- **FR-015**: NOTICE MUST keep the copyright and license notices of every bundled third-party
  component (fonts, common-password list) that its own license requires.
- **FR-016**: Every dependency and bundled asset MUST be checked against GPL-3.0-or-later and
  the result recorded in the plan; an incompatible one blocks the change.
- **FR-017**: The constitution MUST be amended through the project's amendment process to: use
  the Sandi name; state GPL-3.0-or-later as the license (Principle XI); replace the rule "copyleft
  dependencies are forbidden" with "every dependency MUST be compatible with GPL-3.0-or-later";
  and allow a never-released format to change in place, without naming the old product or
  recording that a rename happened (Principles II, V).
- **FR-018**: The license decision and its reason MUST be recorded in this spec (License review).

**README**

- **FR-019**: README MUST explain, for a non-technical reader: how Sandi works (create, unlock,
  while unlocked, save, lock, other devices); how it keeps passwords safe (each protection, why
  it matters, and what a leaked file costs an attacker); which situations are covered and which
  are not, consistent with `docs/threat-model.md`; and what the user should do.
- **FR-020**: Because README is the first page an outside reader sees, it MUST also present
  Sandi's value: a one-line pitch, the reasons to choose it, an honest comparison with typical
  cloud and browser password managers (including what Sandi does not do), and the feature list.
  Every claim MUST be true of the built app and backed by the threat model or the docs.
- **FR-021**: README MUST carry a short notice near the top that Sandi is pre-release and not
  independently audited, and a Disclaimer section: no warranty (GPL-3.0 sections 15 and 16), no
  audit, pre-release status, no master-password recovery, the user's responsibility for backups,
  a cryptography-law notice, and third-party trademarks.
- **FR-022**: The repository MUST have `SECURITY.md` (private reporting through GitHub, what to
  include, response goals, supported versions, scope consistent with the threat model, safe
  harbour) and `CONTRIBUTING.md` (pointing to the constitution and `docs/CONVENTIONS.md`, the
  spec-driven flow, required checks, commit sign-off, and the license of contributions), as
  constitution XI requires before the repository goes public. README MUST link both.

**Going public (decided now, done at launch, not part of this feature's implementation)**

- **FR-023**: The public repository MUST start with a fresh history: a new repository whose first
  commit is a snapshot of the finished code, without `specs/002-rebrand-sandi/`. This private
  repository keeps its full history and spec 002. Because the public module path is
  `github.com/herryg91/sandi`, this private repository is renamed first (for example
  `sandi-private`) so the public one can take the name. The license reasoning that outside readers
  need lives in `docs/system/licensing.md`, which does not mention the old name.

### Key Entities

- **Product name**: "Sandi". One spelling, capital S in prose and on screen, lower case in file
  names, the binary and identifiers.
- **Vault file**: The single encrypted file of Constitution II. Default extension `.sandi`.
  Identified by the Sandi signature at its start, not by its extension. Format version 1.
- **App identity**: The identifier the OS uses for the app (`io.github.herryg91.sandi`).
  Remembered settings are stored under it.
- **License**: GPL-3.0-or-later, in LICENSE, named in NOTICE, README and the constitution.

## License review

The question was: keep **Apache-2.0**, or switch to **MIT** or the **GNU GPL**? What matters for
Sandi: it is an offline password manager meant to earn trust by being auditable; it is written
in Go with a BSD-licensed UI toolkit; it bundles OFL fonts and an MIT word list; it targets
desktop and Android (Google Play allows GPL; the Apple App Store does not fit the GPL well).

| | Apache-2.0 (before) | MIT | GPL-3.0-or-later (chosen) |
|---|---|---|---|
| Others may ship a closed-source fork | Yes | Yes | No: whoever distributes a modified Sandi must publish its source under the GPL |
| Patent grant from contributors | Yes, explicit, with patent retaliation | No | Yes, explicit |
| What a reuser must do | Keep LICENSE and NOTICE, mark changed files | Keep the copyright notice | Publish full source of what they distribute, same license |
| Fits current dependencies and assets | Yes | Yes | Yes for code; the OFL fonts are fine as bundled data, to be confirmed in the plan |
| Apple App Store | Fine | Fine | Known conflict (store terms add restrictions the GPL forbids) |
| Used by similar projects | age (BSD), many Go tools | gopass | KeePassXC, Bitwarden clients |
| Can be relicensed later | Easily towards GPL-3 (one-way compatible) | Easily to anything | Only with every contributor's consent |

**Decision**: **GPL-3.0-or-later** (owner, 2026-12-16).

- **Why**: Every distributed Sandi, including someone else's rebrand, must come with public
  source that anyone can audit. For a password manager that is the point: a closed fork could
  hide a backdoor, and the GPL keeps that from being legal to ship. It also keeps the patent
  grant Apache-2.0 had.
- **Given up, on purpose**: reuse of the code in closed-source products, and distribution through
  the Apple App Store. Neither is a goal: Sandi targets desktop downloads and Android.
- **"or later"**: lets the project move to a future GPL version without asking every contributor.
- **Not chosen**: MIT gives nothing Apache-2.0 did not and has no patent grant. AGPL adds nothing:
  Sandi has no network service.
- **Contributions**: From now on, contributions are accepted under GPL-3.0-or-later. Changing the
  license again later would need every contributor's consent.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On every screen of the screen flow, on desktop and Android, 0 occurrences of
  "OnePass" are visible.
- **SC-002**: 100% of vaults created by Sandi carry the Sandi signature and open again in Sandi
  with all entries intact; 100% of files with the OnePass signature are refused without being
  changed.
- **SC-003**: A case-insensitive search for "onepass", and for words that reveal a rename
  ("formerly", "former name", "rebrand"), over the whole repository except
  `specs/002-rebrand-sandi/` returns 0 matches.
- **SC-004**: 100% of existing tests and release checks pass after the change, with no change to
  the time it takes to unlock a vault.
- **SC-005**: LICENSE, NOTICE, README and the constitution all name GPL-3.0-or-later, and 100% of
  dependencies and bundled assets have a recorded compatibility result.

## Assumptions

- Nothing has been released and there are no users besides the owner, who confirmed that no
  OnePass vault holds real data. So the app identifier and the vault signature can change with
  no migration and no import.
- The GitHub repository is already named `sandi`, so the source module path becomes
  `github.com/herryg91/sandi`.
- The exact bytes of the Sandi signature are chosen in the plan; they keep the 8-byte length.
- The owner has checked, or will check, that "Sandi" is free to use as an app name in the stores
  they target; this spec does not cover trademark search.
- The product name stays "Sandi" in every language; there is no localised name.
- The look of the app (colours, fonts, layout) does not change; only the name and any wordmark
  showing it. A new logo or icon, if wanted, is a separate change.
- Whether each source file carries a short license header (for example an SPDX line) is decided
  in the plan; the GPL does not require it.
- The constitution amendment (FR-017) is done with `/speckit-constitution` as part of this
  feature, before the plan.
