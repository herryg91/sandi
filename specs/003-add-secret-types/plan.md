# Implementation Plan: Login, Secret Text and Secret File

**Branch** `feat/add-secret-types` · **Date** 2026-12-30 · **Spec Kit feature** `003-add-secret-types`

**Input** [Approved requirements](spec.md) · [Desktop and Android preview](mockups/requirements.html)

## Summary

Keep Login as the default, with an optional website and username. Add a masked
multiline Secret Text value and a snapshot of one local Secret File. Store all
three in one portable encrypted vault. New vaults use v2. Preserve v1 for
existing Login-only vaults until the user chooses to save the first new kind.

| Decision | User-visible result | Design |
| --- | --- | --- |
| Typed entries | Title comes first. An icon identifies each type. Only relevant actions appear. | [UI contract](contracts/ui.md) and [data model](data-model.md) |
| Versioned save | Reading an old vault never upgrades it. Approval creates a separate encrypted recovery copy before replacement. | [Format contract](contracts/vault-format.md) |
| Save as a copy | When safe saving is unavailable, choose a different folder. Only a verified encrypted copy becomes active. | [Copy operation](contracts/operations.md#save-as-a-copy) |
| Upload file | A validated local snapshot survives removal of the original. | [Transfer operations](contracts/operations.md) |
| Download | Each new copy needs a warning, fresh master password and confirmed unused destination. | [Download sequence](diagrams/seq-download.html) |

### Design views

| Area | Before | Proposed |
| --- | --- | --- |
| Entry layers | [Vault basics](../001-vault-basics/diagrams/architecture.html) and [backup](../002-drive-backup/diagrams/architecture.html) | [Entry and transfer paths](diagrams/architecture.html) |
| File layout | [v1](../001-vault-basics/diagrams/vault-format.html) | [v2 envelope and records](diagrams/vault-format.html) |
| Access | [Create](../001-vault-basics/diagrams/seq-create.html) and [unlock](../001-vault-basics/diagrams/seq-unlock.html) | [Create v2 or open either version](diagrams/seq-open.html) |
| Mutation | [Save](../001-vault-basics/diagrams/seq-save.html) and [conflicts](../001-vault-basics/diagrams/seq-conflict.html) | [Save and upgrade](diagrams/seq-save.html) and [conflicts](diagrams/seq-conflict.html) |
| Disclosure | [Reveal and copy](../001-vault-basics/diagrams/seq-reveal-copy.html) | [Allowed text fields](diagrams/seq-reveal.html) |
| Local files | No file entries | [Upload](diagrams/seq-upload.html) and [download](diagrams/seq-download.html) |

The sequence diagrams show alternative paths with their conditions. A stop
ends the current attempt. Create and Open are independent, as are the three
conflict choices. Dated backup still copies the exact saved ciphertext through
the [existing path](../002-drive-backup/diagrams/seq-save.html).

## Technical Context

| Topic | Decision |
| --- | --- |
| Language and project | Go 1.27.5, single GUI module. English code, UI and documentation. |
| Platforms | macOS, Windows, Linux and Android. Fyne v2.8.4 and project-owned Android glue via the existing JNI and APK relink process. |
| Dependencies | Keep pinned x/crypto v0.61.0, x/sys v0.51.0 and godbus/dbus v5.2.2. Use Go standard library, existing Fyne, platform SDKs and project-owned icons. No new runtime modules, remote services or network permissions. |
| Storage | One encrypted vault with existing settings, atomic save and rotating backup. Independent pre-upgrade ciphertext copy. Only an explicitly authorized download writes plaintext. |
| Scale | 10,000 entries and 64 MiB including envelope and padding. Password up to 1,024 bytes, Secret Text 65,536 bytes, one file 262,144 bytes. Display KB in entry UI. |
| Performance | Target 0.5–1 s typical laptop unlock, ≤2 s mid-range Android unlock and <100 ms search for 1,000 entries on both. Measure with `make bench` and [device checks](quickstart.md#5-record-outcomes). Keep file operations off the UI thread. |
| Testing | Go table tests, v1/v2 fixtures, fuzzing, known answers, crash and race runs, Fyne headless flows, desktop and Android device tests, offline and leak checks. |
| Constraints | No new vault sidecar index, no network sync, no multi-attachment or type conversion, no file preview. Preserve lock, conflict resolution, exact text and binary fidelity. |

### Phase 0 · Decisions

[Research](research.md) resolves the version policy, capacity, backup retention,
text input, accessibility, local file operations and one-use authorization.
The current session already seals the master password. Verify the fresh
input against that value inside the repository. Keep file content inaccessible
to generic reveal and copy. Guard every asynchronous result by session and
editor lifetime. Use existing cryptographic primitives and parameters unchanged.

### Phase 1 · Integration order

1. **Check platform support and protect existing vaults.** Run the early
   [Android clipboard checks](quickstart.md#android-clipboard-feasibility).
   Freeze the v1 fixture, prepare a separate old-app sample, write failing compatibility
   and codec tests, add strict v1/v2 dispatch, bounded reads and size preflight.
   Introduce explicit type and owner checks before enabling any new form.
2. **Make the transition recoverable.** Connect version selection to normal
   saves, settings, conflict handling and recovery. Require atomic publication
   for v1 and v2. Exercise decline, interrupted publication, failed backup
   and Save as a copy without a conflict before enabling replacement.
3. **Connect the editor.** Bind the list, detail and form projections. Preserve
   login actions, add Secret Text and protect IME, clipboard and accessibility
   boundaries. Validate Unicode and long-line behavior on native platforms.
4. **Connect file transfer.** Stage sealed uploads, add fresh download verification,
   exclusive device output, failure cleanup and cancellation. Reuse the current
   lock lifecycle without a second unlocked session.
5. **Verify release behavior.** Test all three stories offline, retain a new
   mixed fixture and migration evidence, update user and format documentation,
   and record the supported read and write versions in release notes.

## Constitution Check

[Constitution v2.0.1](../../.specify/memory/constitution.md) · Both reviews
evaluate design choices. Device results and implementation checks remain
required before release. No exceptions requested.

| Principle | Before research | After design |
| --- | --- | --- |
| I · Offline | Local transfers only | Pass. No network dependency or permission. Check Go imports, native code, APK and offline behavior. |
| II · One file | Portable contents | Pass. Names, bytes and types travel inside one versioned vault. Backups remain independent. |
| III · Untrusted storage | Encrypt all metadata | Pass. No new public header fields. Authenticate before exposing records. No side files holding decrypted data. |
| IV · Cryptography | Keep approved suite | Pass. Existing Argon2id, XChaCha20-Poly1305, bound header, fresh random salt and nonce and sealed field owners. |
| V · Durability | Explicit upgrade and download | Pass by design. Exact size preflight, independent verified v1 recovery, conflict recheck, atomic publication, fresh proof and no overwrite. |
| VI · Runtime | Mask, wipe and lock | Require the [string register](contracts/ui.md#unavoidable-string-boundaries), immediate invalidation, sensitive clips and ownership checks. Android clipboard feasibility is pending device evidence. |
| VII · Tests | Test-first format work | Pass. [Validation guide](quickstart.md) requires failures first, compatibility, tamper, crash, race, fake and headless cases. |
| VIII · Layers | One usecase per action | Pass. Transfer and safekeeping share the vault domain. Repository and adapters own secret I/O. Extend the usecase map and guard rules. |
| IX · Purposeful functions | No private call chains | Pass. Inline single-use steps. Shared helpers only one level deep. Check during review. |
| X · Visuals | Before and after required | Pass. Linked architecture, format and six sequence views cover changed flows. |
| XI · Open source | Reuse licensed assets | Pass. English artifacts, synthetic samples and no new shipped dependency. Run license and notice checks. |

### Release risks to verify

- Before implementing Secret Text copy, test expiry, lock, quit and replacement
  protection on supported Android versions. Use synthetic clips and an isolated
  probe if needed. A delayed cleanup when focus returns fails the deadline.
  Block the copy path and release until all guarantees have device evidence.
  Other independent work can continue. Repeat on the integrated build.
- Verify multiline IME, accessibility tree exposure, transient local grants,
  process death and exact-name creation on real devices. Fail closed if an
  adapter cannot guarantee safe output. A simulated picker is insufficient.
- Near the size ceiling, an old ciphertext, candidate payload, new ciphertext,
  sealed fields and KDF workspace can coexist. Bound allocations, release
  buffers promptly and measure peak memory. Do not lower cryptographic costs.
- Specifically review III–VII for every codec, key, transfer and save change.
  Confirm prior release access, recovery and exit behavior before shipping.

## Project Structure

### Documentation (this feature)

| Artifact | Scope |
| --- | --- |
| [Research](research.md) | Decisions, evidence and rejected alternatives |
| [Data model](data-model.md) | Entities, ownership, limits and transitions |
| [UI](contracts/ui.md) · [Operations](contracts/operations.md) · [Vault format](contracts/vault-format.md) | User, layer and interoperability contracts |
| [Quickstart](quickstart.md) | Baseline, synthetic inputs, execution and acceptance |
| `diagrams/` and `diagrams/src/` | Standalone visual designs and editable sources |

### Source Code (repository root)

| Planned change area | Responsibility |
| --- | --- |
| `main.go`, `platform_desktop.go`, `platform_android.go` | Wire the transfer case and appropriate adapters. |
| `internal/ui/` | Form, list, widgets, details, dialogs, masked text, accessibility, lifecycle cleanup and platform picker presentation. |
| `internal/usecase/{access,safekeeping,setting,backup}/` and new `transfer/` | Session lifecycle, typed actions, version prompts, clean-snapshot gate and local file operations. |
| `internal/domain/vault/` | Kind invariants, draft ownership, state, allowed fields, pending decisions and invalidation. |
| `internal/domain/vault/repository/vault_repository/` | Version-specific codecs, envelope dispatch, verification, save and conflict policy enforcement. |
| `internal/pkg/{cryptobox,memseal,filestore,clipboard,apperror}/` | Versioned envelope, existing sealed memory, bounded storage, owned clipboard and stable errors. |
| `internal/pkg/{androidx,saf}/`, `scripts/android/`, `scripts/apk-relink.sh`, `AndroidManifest.xml` | Temporary picker, secure input, local documents and APK verification. |
| `testdata/`, package tests, `tests/`, `tests/android/` | Preserve v1, add v2 and migration, platform, lock and regression coverage. |
| `docs/`, `.golangci.yml`, `Makefile`, `.github/workflows/ci.yml` | Update usecase map, format, threat model, feature pages, glossary, build tags, no-network and release gates alongside implementation. |

Add `transfer` to the **Usecase map** in [CONVENTIONS](../../docs/CONVENTIONS.md)
with the new package. Run `TestUsecasesAreBusinessCases` in the same change.
Keep the existing layer import prohibitions and cover new adapter paths.
Keep the v1 fixture immutable and add `testdata/vault-v2.sandi` with synthetic
entries only. Document v1 and v2 reader and writer behavior in
[the format guide](../../docs/vault-format.md), the plaintext download boundary
in [the threat model](../../docs/threat-model.md) and user actions in
[the entries guide](../../docs/features/entries.md) when implemented.

**Structure decision** Keep the existing application and one vault domain.
A separate transfer usecase owns picker lifetimes and one-use downloads.
The ordinary entry save still commits the draft. No independent attachment
store, alternate unlocking path or service is introduced.
