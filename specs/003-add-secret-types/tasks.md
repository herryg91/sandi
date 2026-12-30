---
description: "Implementation tasks for Login, Secret Text and Secret File in Sandi"
---

# Tasks: Login, Secret Text and Secret File

**Branch** `feat/add-secret-types` · [Specification](spec.md) · [Plan](plan.md) · [Research](research.md) · [Data model](data-model.md) · [Quickstart](quickstart.md)

**Contracts** [Vault format](contracts/vault-format.md) · [Operations](contracts/operations.md) · [Desktop and Android UI](contracts/ui.md) · [Mockup](mockups/requirements.html)

## Format and paths

Each checkbox describes one implementation or verification deliverable. Paths in
backticks start at the repository root. Links are relative to this file. Create
named files that do not yet exist. Field links refer to the named rows and
attributes in the data model. The Go field spelling may differ from the English
attribute name. Keep limits in the model and format contract.

Follow the [constitution](../../.specify/memory/constitution.md) and [plan gates](plan.md#constitution-check).
Use synthetic inputs only. Write the specified tests first and observe the expected
failure for new behavior before changing production code. Preserve passing legacy
tests. Use table-driven fakes in domain and usecase tests, temporary stores in
repository tests and Fyne headless tests for screen flows. Update affected docs
in the same change. Record actual device results separately from simulated ones.

Run tasks in order within a phase except for the parallel groups listed below.
`[P]` means independent files within that group after its prerequisites.
`[US1]`, `[US2]` and `[US3]` match the three P1 stories in the specification.

## Phase 1 — Setup

**Goal** Establish the baseline, available device coverage and reproducible test inputs.

- [ ] T001 Check the pins in `go.mod`, run the [baseline commands](quickstart.md#1-prepare-the-baseline) and `make test nonet`, and record the revision, results and available desktop and Android targets in `specs/003-add-secret-types/validation/baseline.md`.
- [ ] T002 [P] Protect `testdata/vault-v1.sandi` from the default writer and the legacy update flag in `internal/domain/vault/repository/vault_repository/fixture_test.go`. Verify its current bytes and field expectations without rewriting it.
- [ ] T003 [P] Prepare reusable synthetic text and binary samples in `tests/typed_samples_test.go` following `specs/003-add-secret-types/quickstart.md`. Include boundary pairs, whitespace, supplementary Unicode and binary zero bytes. Keep data in test-owned directories. Create the [previous-release sample](quickstart.md#previous-release-sample) in a separate temporary folder with the old app. Keep it outside Git.
- [ ] T004 [P] Inventory the pinned Fyne input, clipboard and accessibility paths and the Android relink hooks from research R4 and R6. Run the [clipboard feasibility checks](quickstart.md#android-clipboard-feasibility) on supported Android versions. Record expiry, lock, quit, replacement protection, denied access and available assistive tools in `specs/003-add-secret-types/validation/platforms.md`.

**Checkpoint** The existing vault opens unchanged. Record missing device evidence explicitly. T004 must prove timely cleanup and ownership before implementing Secret Text copy in T038–T040 or enabling it in T043. Continue independent tasks if blocked.

## Phase 2 — Foundation for all stories

**Goal** Read and write both formats safely before offering any new entry kind.
This phase owns the shared version transition, state handling and form shell.

### Write the failing contract and integration tests

- [ ] T005 [P] Exercise version dispatch, size rejection before expensive work, fresh salt and nonce, authenticated header, wrong password and header, ciphertext and tag damage in `internal/pkg/cryptobox/header_test.go` and `internal/pkg/cryptobox/cryptobox_test.go`. Keep known-answer coverage.
- [ ] T006 [P] Cover the [wire grammar](contracts/vault-format.md) in `internal/domain/vault/repository/vault_repository/codec_test.go`. Round-trip each kind and legacy opaque passwords. Exercise malformed lengths, version disagreement, invalid UTF-8, tags, timestamps, IDs, padding, exact capacity and overflow through both decoder fuzz paths.
- [ ] T007 [P] Test kind/body mismatches, required fields, immutable identity, keep/replace intent, count and update boundaries, owner swaps and unsupported disclosure in `internal/domain/vault/typed_entry_test.go` with fake repository calls.
- [ ] T008 [P] Specify the [migration matrix](contracts/vault-format.md#version-selection-and-migration) in `internal/domain/vault/repository/vault_repository/migration_test.go`. Include unchanged v1 reads, compatible saves, independent backup survival, denied retention, changed source, capacity and no downgrade.
- [ ] T009 [P] Inject competing creation, backup interruption, unsupported rename, provider renaming and interrupted publication into `internal/pkg/filestore/journal_test.go` and `internal/domain/vault/repository/vault_repository/crash_test.go`. Cover v1 Login and settings saves, Keep mine, upgrades and v2. Require a recoverable authenticated revision and zero in-place rewrites.
- [ ] T010 [P] Add request and state tests for approval refusal, duplicate decisions, stale generation, retained edits, blocked backup and all conflict choices in `internal/domain/vault/upgrade_test.go` and `internal/usecase/safekeeping/upgrade_test.go`. Test SaveAsCopy outside Conflict, cancellation, source changes, replay and location updates only after verification.
- [ ] T011 [P] Drive Title before Type, changing or discarding a draft, upgrade prompt, cancel, confirm, save failure, lock and stale UI results in `tests/entry_form_test.go` and `tests/upgrade_test.go`. Use a synthetic proposed entry to isolate the shell. Exercise a blocked save with no conflict, folder cancellation, write failure, preserved draft, lock and opening the verified copy.

### Implement the shared model and file contract

- [ ] T012 Implement stable codes and redacted English recovery messages from the [error contract](contracts/operations.md#error-contract) in `internal/pkg/apperror/apperror.go` and `internal/ui/helpers.go`. Exercise mapping and absence of OS errors or secret data in `internal/pkg/apperror/apperror_test.go`.
- [ ] T013 Introduce explicit kinds, validated bodies and field owners in `internal/domain/vault/entity.go`. Apply [`Vault.Entries`](data-model.md#persisted-values), [`Vault.Settings`](data-model.md#persisted-values), [`Entry.ID`](data-model.md#persisted-values), [`Entry.created`](data-model.md#persisted-values), [`Entry.updated`](data-model.md#persisted-values), [`Entry.Kind`](data-model.md#persisted-values), [`Entry.Title`](data-model.md#persisted-values), [`Entry.Notes`](data-model.md#persisted-values), [`Entry.body`](data-model.md#persisted-values). Preserve the distinction between form submission and reading old titles.
- [ ] T014 Implement body and settings validation in `internal/domain/vault/entity.go` and `internal/domain/vault/settings.go` against [`Login.URL`](data-model.md#persisted-values), [`Login.username`](data-model.md#persisted-values), [`Login.password`](data-model.md#persisted-values), [`Secret Text.value`](data-model.md#persisted-values), [`Secret File.original leaf name`](data-model.md#persisted-values), [`Secret File.bytes`](data-model.md#persisted-values), [`Secret File.size`](data-model.md#persisted-values), [`Settings.auto-lock`](data-model.md#persisted-values), [`Settings.clear timeout`](data-model.md#persisted-values), [`Settings.generator length`](data-model.md#persisted-values), [`Settings.enabled sets`](data-model.md#persisted-values). Update existing Login input builders to pass an explicit kind.
- [ ] T015 Add typed submission and sealing rules to `internal/domain/vault/entry.go` and `internal/domain/vault/repository/vault_repository/seal.go`. Bind [`vault.Entry.password`](data-model.md#memory-and-projections), [`vault.Entry.notes`](data-model.md#memory-and-projections), [`vault.Entry.text`](data-model.md#memory-and-projections), [`vault.Entry.filename`](data-model.md#memory-and-projections), [`vault.Entry.file data`](data-model.md#memory-and-projections) to distinct owners. Validate [`EntryInput.common fields`](data-model.md#memory-and-projections), [`EntryInput.kind`](data-model.md#memory-and-projections), [`EntryInput.keep/replace intent`](data-model.md#memory-and-projections), [`EntryInput.text`](data-model.md#memory-and-projections), [`EntryInput.password`](data-model.md#memory-and-projections), [`EntryInput.file draft ID`](data-model.md#memory-and-projections) before mutation. Reject unresolved draft handles and enforce the allowed kind and field pairs in Reveal before any repository call.
- [ ] T016 [P] Make `internal/pkg/cryptobox/header.go` and `internal/pkg/cryptobox/cryptobox.go` accept supported versions, take an explicit writer version and enforce the complete-file budget. Preserve the approved algorithms and reader errors. Extend `internal/pkg/cryptobox/fuzz_test.go`.
- [ ] T017 [P] Bound vault and recovery reads, including the overflow sentinel, in `internal/pkg/filestore/desktop.go`, `internal/pkg/filestore/android.go` and `internal/pkg/saf/saf_android.go`. Preserve missing-file, permission and damaged-file distinctions for Inspect, Open, Reload and save prechecks.
- [ ] T018 Split v1 and v2 payload handling in `internal/domain/vault/repository/vault_repository/codec.go` and `internal/domain/vault/repository/vault_repository/codec_v2.go`. Match authenticated versions, preserve record order, bound all lengths before indexing, seal fields promptly and preflight the [padded byte budget](contracts/vault-format.md#byte-budget) using sealed lengths before allocation.
- [ ] T019 Install and clear [`Repository session.location`](data-model.md#memory-and-projections), [`Repository session.active format`](data-model.md#memory-and-projections), [`Repository session.saved ciphertext fingerprint`](data-model.md#memory-and-projections), [`Repository session.sealed master`](data-model.md#memory-and-projections), [`Repository session.session box`](data-model.md#memory-and-projections) together in `internal/domain/vault/repository/vault_repository/repository.go`, `internal/domain/vault/repository/vault_repository/open.go`, `internal/domain/vault/repository/vault_repository/create.go` and `internal/domain/vault/repository/vault_repository/seal.go`. Create new vaults exclusively in v2. Preserve the old session on failure.
- [ ] T020 Add a separately generated mixed fixture at `testdata/vault-v2.sandi` and exact expected records in `internal/domain/vault/repository/vault_repository/fixture_v2_test.go`. Update `docs/vault-format.md` with both layouts and the version matrix. Keep the version bump, documentation, fixture and passing migration tests together in the foundation change through T033.

### Protect saves and upgrades

- [ ] T021 Extend `internal/pkg/filestore/store.go` with verified exclusive encrypted creation for siblings and user-selected destinations, with publication capability checks. Update storage fakes in `internal/domain/vault/repository/vault_repository/helpers_test.go` for denial, read-back mismatch and interrupted publication.
- [ ] T022 [P] Implement independent recovery copy creation, collision handling, sync, verified read-back and atomic working-file replacement in `internal/pkg/filestore/upgrade_desktop.go` and `internal/pkg/filestore/desktop.go`. Keep the normal rotating backup.
- [ ] T023 [P] Implement exact-name sibling creation and safe rename recovery for v1 Login edits, settings, Keep mine, upgrades and v2 saves in `internal/pkg/filestore/upgrade_android.go`, `internal/pkg/filestore/android.go`, `internal/pkg/filestore/journal.go` and `platform_android.go`. Refuse unsafe in-place fallback and protect existing files from create races.
- [ ] T024 Apply target selection, preflight, fingerprint comparison, verified retention and final revision recheck to Save, SaveOver, SaveCopy, SaveAsCopy and Reload in `internal/domain/vault/repository/vault_repository/save.go` and `internal/domain/vault/repository/vault_repository/conflict.go`. Reauthenticate competing targets when needed. Follow the [separate copy contract](contracts/operations.md#save-as-a-copy) for a new destination. Check exclusive creation and read-back before switching.
- [ ] T025 Model pending decisions and extend the domain ports and fakes in `internal/domain/vault/domain.go`, `internal/domain/vault/repository.go` and `internal/domain/vault/fakes_test.go` using [`UpgradeRequest.candidate`](data-model.md#memory-and-projections), [`UpgradeRequest.triggering action`](data-model.md#memory-and-projections), [`UpgradeRequest.source version`](data-model.md#memory-and-projections), [`UpgradeRequest.target version`](data-model.md#memory-and-projections), [`UpgradeRequest.source fingerprint`](data-model.md#memory-and-projections), [`UpgradeRequest.generation`](data-model.md#memory-and-projections), [`UpgradeRequest.revision`](data-model.md#memory-and-projections), [`UpgradeRequest.choice`](data-model.md#memory-and-projections), [`UpgradeRequest.observed competing fingerprint`](data-model.md#memory-and-projections).
- [ ] T026 Implement candidate freeze, single-use approval, decline, correction, replay rejection and retained-edit handling in `internal/domain/vault/upgrade.go`, `internal/domain/vault/helpers.go` and `internal/domain/vault/conflict.go`. Apply the [state transitions](data-model.md#state-transitions) on every mutation, including settings and conflict retries. Allow SaveAsCopy outside Conflict and restore the live draft on cancellation or failure.
- [ ] T027 Coordinate generation invalidation, lock, save publication and backup exclusion in `internal/domain/vault/vault.go`, `internal/domain/vault/backup.go` and `internal/domain/vault/settings.go`. Test lock during uncommitted and already publishing saves in `internal/domain/vault/save_lock_test.go`. Prevent late results from reinstalling a session.
- [ ] T028 Surface typed save results, DecideUpgrade, SaveAsCopy and conflict continuation in `internal/usecase/safekeeping/usecase.go`, `internal/usecase/safekeeping/entry.go` and `internal/usecase/safekeeping/conflict.go`. Route settings changes through the same save policy in `internal/usecase/setting/setting.go`. Change the remembered vault only after success.
- [ ] T029 Drive the [confirmation contract](contracts/ui.md#confirmations) from `internal/ui/upgrade.go`, `internal/ui/conflict.go` and `internal/ui/settings.go`. Run expensive work off the UI thread. Offer Save as a copy on unsafe storage even without conflict. Use the folder and name selection from `internal/ui/create.go`. Prevent duplicate submissions and show verified locations only while unlocked.

### Share the entry screens

- [ ] T030 Project [`EntrySummary.ID`](data-model.md#memory-and-projections), [`EntrySummary.kind`](data-model.md#memory-and-projections), [`EntrySummary.title`](data-model.md#memory-and-projections), [`EntrySummary.login URL`](data-model.md#memory-and-projections), [`EntrySummary.username`](data-model.md#memory-and-projections) in `internal/domain/vault/entry.go` and [`EntryView.Summary`](data-model.md#memory-and-projections), [`EntryView.timestamps`](data-model.md#memory-and-projections), [`EntryView.notes`](data-model.md#memory-and-projections), [`EntryView.action availability`](data-model.md#memory-and-projections), [`EntryView.display name`](data-model.md#memory-and-projections), [`EntryView.actual size`](data-model.md#memory-and-projections) in `internal/usecase/safekeeping/entry.go` and `internal/usecase/safekeeping/usecase.go`. Restrict search, sorting and disclosure to the permitted fields. Never decrypt bodies to render the list.
- [ ] T031 Build the common Title → Type → applicable fields → Notes form in `internal/ui/form.go` and lifecycle cleanup in `internal/ui/helpers.go`. Keep Login default, preserve shared values on confirmed changes, keep the existing draft on decline and submit through T028. Expose each new kind only when its actions are connected.
- [ ] T032 Bind row icons, names, detail slots, edit and confirmed delete to the selected kind in `internal/ui/list.go`, `internal/ui/widgets.go` and `internal/ui/details.go`. Add keyboard and hover labels to shared actions, reset recycled state, hide unsupported actions and never expose a file body through a generic password action.
- [ ] T033 Run T005–T011, both fixture readers, `make test-crypto test-crash` and the existing Login flows. Record pass/fail and explicit review of principles III–VII in `specs/003-add-secret-types/validation/foundation.md`. Update `docs/howitwork/save.md` and `docs/features/conflicts.md` with actual recovery behavior.

**Checkpoint** Both codecs, migration, cancellation and recovery pass before any new UI path is enabled. A v1 Login edit still works with an older app.

## Phase 3 — User Story 1 · Keep a long password intact (P1, MVP)

**Goal** Enter, save, reopen and copy a masked multiline Secret Text without a username.

**Independent test** In a new vault save the 4,096-byte sample with indentation,
blank lines and a final line break. Reopen offline, compare Copy from both list and
details against the original, then verify replacement, Cancel and lock.

### Tests for User Story 1

- [ ] T034 [P] [US1] Cover whitespace-only input, exact and over-limit text, malformed UTF-8, title-only edits and replacement intent with table tests in `internal/domain/vault/text_test.go`.
- [ ] T035 [P] [US1] Exercise Reveal and Copy field allowlists, clipboard errors and expired or replaced values using fakes in `internal/usecase/safekeeping/text_test.go` and `internal/pkg/clipboard/ownership_test.go`. Test stale timers, lock and focus changes, including `internal/usecase/access/background_internal_test.go`.
- [ ] T036 [P] [US1] Drive multiline paste, Enter, tabs, CRLF, wrapping, supplementary characters, trailing breaks, masking, invalid replacement, navigation and shortcut handling in `tests/secret_text_test.go`. Check hover and keyboard labels and both copy routes.

### Implementation for User Story 1

- [ ] T037 [US1] Connect the typed text field to add, update, keep, replace and explicit reveal in `internal/domain/vault/entry.go` and `internal/usecase/safekeeping/entry.go` using [`Secret Text.value`](data-model.md#persisted-values) and [`EntryInput.text`](data-model.md#memory-and-projections), [`EntryInput.keep/replace intent`](data-model.md#memory-and-projections). Preserve exact bytes and wipe borrowed buffers on errors too.
- [ ] T038 [US1] Replace fallback password handling with explicit allowed kind/field pairs in `internal/usecase/safekeeping/copy.go` and `internal/usecase/safekeeping/usecase.go`. Apply [`Settings.clear timeout`](data-model.md#persisted-values). Return the correct deadline and label only after an exact copy succeeds.
- [ ] T039 [P] [US1] Guard desktop clipboard timers, lock and quit by ownership and generation in `internal/pkg/clipboard/desktop.go` and `internal/pkg/clipboard/desktop_test.go`. Detect unrepresentable text, preserve replacement content and wipe comparison buffers.
- [ ] T040 [P] [US1] Implement the T004-verified sensitive ClipData, ownership, deadline, lock and quit behavior in `internal/pkg/clipboard/android.go`, `internal/pkg/clipboard/helpers_android.go`, `internal/pkg/clipboard/clipboard.go` and `internal/usecase/access/lock.go`. Wipe comparison data on lock. Never clear on a marker alone. Record denied checks and treat late cleanup as a failed deadline.
- [ ] T041 [P] [US1] Implement secure Android multiline input and lossless byte handoff in `scripts/android/SecureInput.java` and `internal/pkg/androidx/input_android.go`. Integrate into `scripts/apk-relink.sh`. Keep keyboard protections during Show and request newline input instead of submission.
- [ ] T042 [US1] Build a masked multiline editor with controlled paste, no uncontrolled cut/copy, safe disposal of undo state and bounded scrollable reveal in `internal/ui/secret_text.go` and `internal/ui/text.go`. Connect Android input through `internal/ui/platform_android.go`. Follow the [string register](contracts/ui.md#unavoidable-string-boundaries).
- [ ] T043 [US1] Enable Secret Text in `internal/ui/form.go`, `internal/ui/list.go`, `internal/ui/details.go` and `internal/ui/toast.go`. Show KB hints, preserve blank lines, copy without Reveal and reset exposed content on Hide, leave or lock. Connect foreground cleanup in `internal/ui/app.go`.
- [ ] T044 [US1] Run the independent text scenario and [clipboard failure cases](quickstart.md#4-exercise-controlled-failures) on desktop and Android. Repeat the T004 matrix on the integrated build. Record IME, replacement and background deadline results in `specs/003-add-secret-types/validation/text.md`. Update `docs/features/entries.md`, `docs/features/search-and-copy.md` and `docs/howitwork/clipboard.md`.

**Checkpoint** Compare every valid sample byte for byte. Record a missed expiry or accidental clipboard clear as a failed gate. This increment can be demonstrated independently of file transfer.

## Phase 4 — User Story 2 · Carry a small file with the vault (P1)

**Goal** Upload one local snapshot and download an identical copy with fresh authorization.

**Independent test** Upload the maximum valid binary sample to a new vault,
move the source away, transfer only the encrypted vault and Download on the
other platform. Compare bytes. Repeat the reverse direction. A wrong password,
cancelled picker or lock before writing must create no output.

### Tests for User Story 2

- [ ] T045 [P] [US2] Exercise selection sequence, reserved IDs, failed replacement, draft swap and disposal, duplicate callbacks and single-use authorization in `internal/domain/vault/transfer_test.go`. Include lock, mutation, stale sessions and retained edits. Verify rejection keeps the exact prior draft usable for Save, or the stored file if no draft exists on edit.
- [ ] T046 [P] [US2] Test BeginUpload, FinishUpload, BeginDownload, FinishDownload and Cancel against in-memory fakes in `internal/usecase/transfer/transfer_test.go`. Verify rejected attempts cannot write output and no body leaks into results. Land this new package with the usecase map in T060.
- [ ] T047 [P] [US2] Cover short reads, false size hints, incomplete content, close errors, empty and oversized files, safe leaf validation, links, collisions, competing creators and interrupted writes in `internal/pkg/filestore/transfer_test.go` and `internal/pkg/filestore/transfer_desktop_test.go`.
- [ ] T048 [P] [US2] Check session-master proof, failed verification, field ownership, pre-creation and pre-write cancellation, short writes and uncertain cleanup in `internal/domain/vault/repository/vault_repository/transfer_test.go`. Use synthetic data and instrumented sinks. Lock after creation before the first byte and during a partial write. Check verified removal, denied cleanup and changed identity. A remaining or unverified empty output fails acceptance.
- [ ] T049 [P] [US2] Specify single-document versus tree URI parsing, local authority, provider renaming, lost grants and process death in `internal/pkg/saf/transfer_test.go` and `tests/android/transfer.md`. Include revocation without losing the vault grant.
- [ ] T050 [P] [US2] Drive the [file UI](contracts/ui.md#form-and-retrieval) with fake pickers in `tests/secret_file_test.go`. Cover Upload file, Upload new file, title-only edit, cancellation, warning, fresh proof, destination confirmation, no file copy/preview and lock while away. Check Save disabled on invalid first upload and enabled with the prior valid selection after rejection. Save, reopen and compare.

### Implementation for User Story 2

- [ ] T051 [US2] Add typed transfer requests, outcomes and cancellable domain/repository operations in `internal/domain/vault/domain.go`, `internal/domain/vault/repository.go` and `internal/domain/vault/fakes_test.go`. Define a dedicated transfer I/O interface in `internal/pkg/filestore/transfer.go` separate from backup and ordinary vault writes.
- [ ] T052 [US2] Reserve and recheck the entry ID, invalidate older selections and atomically exchange valid staged pairs in `internal/domain/vault/upload.go` and `internal/domain/vault/entry.go`. Apply [`FileDraft.session generation`](data-model.md#memory-and-projections), [`FileDraft.revision`](data-model.md#memory-and-projections), [`FileDraft.editor ID`](data-model.md#memory-and-projections), [`FileDraft.selected entry ID`](data-model.md#memory-and-projections), [`FileDraft.request sequence`](data-model.md#memory-and-projections), [`FileDraft.sealed name`](data-model.md#memory-and-projections), [`FileDraft.sealed body`](data-model.md#memory-and-projections), [`FileDraft.byte count`](data-model.md#memory-and-projections), [`FileDraft.opaque ID`](data-model.md#memory-and-projections), [`EntryInput.file draft ID`](data-model.md#memory-and-projections).
- [ ] T053 [US2] Enforce clean-session authorization, consumption, cancellation and revision checks in `internal/domain/vault/download.go`, `internal/domain/vault/vault.go` and `internal/domain/vault/backup.go` using [`DownloadRequest.generation`](data-model.md#memory-and-projections), [`DownloadRequest.revision`](data-model.md#memory-and-projections), [`DownloadRequest.entry ID`](data-model.md#memory-and-projections), [`DownloadRequest.cancellation context`](data-model.md#memory-and-projections), [`DownloadRequest.unique request ID`](data-model.md#memory-and-projections). Invalidate pending work before dispatching late results.
- [ ] T054 [US2] Implement bounded snapshot reads, true EOF, safe leaf checks and short-write, sync, close and ownership-aware cleanup in `internal/pkg/filestore/transfer.go` per the [storage contract](contracts/operations.md#repository-and-local-io). Validate [`Secret File.original leaf name`](data-model.md#persisted-values), [`Secret File.bytes`](data-model.md#persisted-values), [`Secret File.size`](data-model.md#persisted-values) against actual content.
- [ ] T055 [P] [US2] Implement local regular-file input and rooted exclusive output with restricted permissions in `internal/pkg/filestore/transfer_desktop.go`. Reject device names, links to existing targets, reserved vault paths and unsafe aliases.
- [ ] T056 [P] [US2] Implement transient single-document reads and tree-based exact-name creation in `internal/pkg/saf/transfer_android.go`, `internal/pkg/saf/location.go` and `internal/pkg/filestore/transfer_android.go`. Require a fresh identity before writing, refuse provider substitutions and release only transfer resources.
- [ ] T057 [P] [US2] Add the private local picker result activity in `scripts/android/TransferPicker.java`, `AndroidManifest.xml` and `scripts/apk-relink.sh`. Bridge temporary results in `internal/pkg/androidx/transfer_android.go`. Verify component visibility, no network permission and existing backup functionality via `scripts/check-android-backup.sh`.
- [ ] T058 [US2] Stage complete sealed snapshots under distinct owners in `internal/domain/vault/repository/vault_repository/upload.go`. Check [`FileDraft.sealed name`](data-model.md#memory-and-projections), [`FileDraft.sealed body`](data-model.md#memory-and-projections), [`FileDraft.byte count`](data-model.md#memory-and-projections) against owner and envelope size. Return metadata only, wipe scratch storage and release transient sources on every path.
- [ ] T059 [US2] Verify each fresh master inside the existing sealed session with constant-time comparison in `internal/domain/vault/repository/vault_repository/download.go`. Consume a live authorization at exclusive creation, recheck before writing, release locks and box leases before blocking I/O and wipe all buffers per [lock rules](contracts/operations.md#lock-and-concurrency). On lock, stop writes and verify removal of the owned empty or partial result. Return an uncertain outcome if verification fails.
- [ ] T060 [US2] Implement the transfer usecase and typed results in `internal/usecase/transfer/usecase.go`, `internal/usecase/transfer/upload.go` and `internal/usecase/transfer/download.go`. Map cancellation and uncertain outcomes. Update the usecase map in `docs/CONVENTIONS.md` and layer checks in `.golangci.yml`. Run `TestUsecasesAreBusinessCases`.
- [ ] T061 [US2] Wire the shared vault, transfer case and adapters in `main.go`, `platform_desktop.go`, `platform_android.go`, `internal/domain/vault/repository/vault_repository/repository.go` and `internal/ui/app.go`. Update `tests/helpers_test.go` for injectable transfer and separate picker lifetimes.
- [ ] T062 [P] [US2] Connect local desktop file and folder selection in `internal/ui/transfer_desktop.go`. Close unused chooser handles, warn about synced destinations and leave last-used vault preferences unchanged.
- [ ] T063 [P] [US2] Connect Android picker callbacks in `internal/ui/transfer_android.go`. Apply the foreground grace check before accepting a result, reject unsupported roots and late callbacks, and keep confirmation inside the secure window.
- [ ] T064 [US2] Enable Secret File in `internal/ui/form.go`, `internal/ui/details.go` and `internal/ui/transfer.go`. Show KB sizes. After rejection allow Save with the prior draft or stored file. Disable Save for an add with no valid upload. Require warning, fresh password, editable safe name and final Download confirmation. Warn about uncertain output without identifiers at the next safe foreground opportunity and cancel outstanding work in `internal/ui/helpers.go`.
- [ ] T065 [US2] Run T045–T050 and desktop ↔ Android binary comparisons. Record outcomes, collision recovery and grant checks in `specs/003-add-secret-types/validation/files.md`. Update `docs/features/entries.md`, `docs/howitwork/file-picker.md` and `docs/threat-model.md` with the explicit plaintext boundary.

**Checkpoint** The saved snapshot works offline after source removal. Rejected replacements preserve the earlier file. No unauthorized, overwritten or silently partial output is accepted.

## Phase 5 — User Story 3 · Keep using existing logins (P1)

**Goal** Keep older logins usable, make entry types easy to distinguish and verify upgrades, search and backup portability.

**Independent test** Use a synthetic v1 vault containing a full Login, a blank
username and a title-only entry. Edit one Login, reopen in the older app and
compare every field and setting. Use the mixed v2 fixture to exercise list,
search, backup, deletion and restore without creating Text or File entries in the UI.

### Tests for User Story 3

- [ ] T066 [P] [US3] Exercise blank and optional fields, generator behavior, owner isolation, title-only edits and deletion in `internal/domain/vault/login_test.go` and `internal/usecase/safekeeping/login_test.go`. Use unique search terms in both eligible and excluded fields.
- [ ] T067 [P] [US3] Test default Login, optional Website, Username / ID, adjacent Show and Generate, keyboard focus, type icons, accessible names and recycled rows in `tests/login_compatibility_test.go`. Confirm editing never exposes the stored password.
- [ ] T068 [P] [US3] Exercise v1 settings and empty fields, mixed-fixture dated backup, retained-edit refusal and independent changes to a reopened copy in `tests/typed_backup_test.go` and `internal/domain/vault/repository/vault_repository/backup_test.go`. Compare saved ciphertext before reopening. Use test-owned data in CI and repeat the v1 checks locally with a duplicate of the T003 sample.
- [ ] T069 [P] [US3] Drive conflict, rejected upgrade, recovery copy, later save and confirmed versus cancelled deletion in `tests/typed_conflict_test.go`. Inject typed candidates through the foundation harness so the exercise does not depend on either new editor.

### Implementation for User Story 3

- [ ] T070 [US3] Apply [`Login.URL`](data-model.md#persisted-values), [`Login.username`](data-model.md#persisted-values), [`Login.password`](data-model.md#persisted-values), [`Entry.created`](data-model.md#persisted-values), [`Entry.updated`](data-model.md#persisted-values) to legacy edits and Login constructors in `internal/domain/vault/entry.go` and `internal/usecase/safekeeping/entry.go`. Keep empty-password edits, active settings and unedited fields intact. Verify the existing generator in `internal/usecase/safekeeping/generator.go`.
- [ ] T071 [US3] Align Login controls in `internal/ui/form.go` and `internal/ui/details.go` with the [approved preview](mockups/requirements.html). Group Show and Generate inside Password, retain optional fields, distinguish missing values and keep the editor masked after navigation.
- [ ] T072 [US3] Complete row and control semantics in `internal/ui/widgets.go`, `internal/ui/controls.go`, `internal/ui/list.go` and `internal/ui/accessibility.go`. Bind the correct accessible type and action on every reuse, omit type subtitles and secret values, and expose only visible items. Clear semantics on lock.
- [ ] T073 [US3] Integrate reachable native semantics for packaged desktop and Android builds in `internal/ui/platform_desktop.go`, `internal/ui/platform_android.go` and `Makefile` following research R6. Check tagged Fyne support and provide required Linux AT-SPI integration in `internal/ui/accessibility_linux.go` where the driver lacks it.
- [ ] T074 [US3] Verify v1 edits, mixed backup and all conflict paths against T066–T069. Preserve the clean saved snapshot guard and copy selection behavior in `internal/domain/vault/repository/vault_repository/backup.go`, `internal/usecase/backup/backup.go` and `internal/usecase/safekeeping/conflict.go`. Fix any version or projection regressions without re-encoding backups.
- [ ] T075 [US3] Compare all three T003 sample entries and settings in the old app before upgrade and on the retained v1 copy after a second save. Verify Save as a copy leaves the original usable. Run VoiceOver, Narrator, Orca and TalkBack checks. Record results in `specs/003-add-secret-types/validation/compatibility.md` and update `docs/features/open-vault.md`, `docs/features/backup.md` and `docs/features/search-and-copy.md`.

**Checkpoint** Prior fixtures and the protected original open as expected. Login, search and deletion remain usable without exposure of unrelated fields.

## Phase 6 — Polish and cross-cutting verification

**Goal** Demonstrate all three stories together and record any unmet release requirement.

- [ ] T076 [P] Extend `BenchmarkSearch1000` in `internal/domain/vault/vault_test.go` and `BenchmarkUnlock` in `internal/domain/vault/repository/vault_repository/create_save_test.go` with mixed entries. Record the [timing and memory checks](quickstart.md#5-record-outcomes) on representative laptop and Android hardware in `specs/003-add-secret-types/validation/performance.md`.
- [ ] T077 [P] Extend `tests/sideleak_test.go`, `tests/memscan_linux_test.go` and `tests/lock_test.go` with synthetic filename, text and binary markers. Inspect logs, errors, preferences, clipboard, UI caches, temporary output and stale callbacks after lock. Verify no plaintext persists outside authorized downloads.
- [ ] T078 [P] Update `docs/howitwork/sealing.md`, `docs/features/locking.md`, `docs/system/architecture.md`, `docs/system/build.md`, `docs/system/android.md`, `docs/glossary.md` and `docs/README.md`. Record actual S1–S7 string boundaries, platform limits, build flags and links. Prepare supported read/write version wording in `specs/003-add-secret-types/validation/release.md`.
- [ ] T079 Integrate both codec fuzz targets, new crash cases, headless flows, packaged accessibility flags and APK assertions into `Makefile` and `.github/workflows/ci.yml`. Preserve lint, vulnerability, no-network, license and notice checks and add the plaintext logging scan where missing.
- [ ] T080 Execute the complete desktop and Android walkthrough in `specs/003-add-secret-types/quickstart.md` offline, including isolated cross-platform backup copies, unsupported storage, full disk and interrupted writes. Record SC-001 through SC-004, first-time user results, device coverage and missing evidence in `specs/003-add-secret-types/validation/acceptance.md`.
- [ ] T081 Run the [implementation checks](quickstart.md#2-run-the-implementation-checks) and the full race, leak, APK, no-network and dependency checks. Record outcomes in `specs/003-add-secret-types/validation/review.md`, including the I–XI review, specific III–VII findings on format, keys and saves, and all unresolved release blockers. Confirm `testdata/vault-v1.sandi` remains unchanged.

**Checkpoint** Complete only after all required outcomes have evidence. Record unavailable hardware and missed clipboard guarantees as outstanding. Do not label an unrun check as passing.

## Dependencies and execution order

### Phase dependencies

```text
Setup (1) → Shared model, format, recovery and screens (2)
              ├─ US1 · Secret Text (3) ──┐
              ├─ US2 · Secret File (4) ──┼─ Integrated verification (6)
              └─ US3 · Login (5) ────────┘
```

All three stories are P1. The default order is US1 → US2 → US3 after T033.
Each has an independent test path from the same foundation. US3 checks compatibility
before release even when demonstrated last. Its fixture-based tests can run earlier.
Full mixed creation and native transfer checks in T080 require all three stories.

### Within each story

Start with the failing cases, then the model and operations, then the screen
and platform integration. Re-run the corresponding tests after each change.
Keep interface consumers, fakes and constructors compiling together when signatures
change. Complete the phase checkpoint before relying on its behavior elsewhere.

### Parallel opportunities

| Prerequisite | Independent work |
| --- | --- |
| T001 | T002–T004 baseline preparation |
| Phase 1 | T005–T011 contract and regression tests |
| T015 | T016–T017 envelope and bounded reads |
| T021 | T022–T023 platform publication |
| T033 | T034–T036, T045–T050 and T066–T069 story tests with separate files |
| T038 and T004 device evidence | T039–T040 clipboard adapters. T041 secure input can run alongside them or independently after T037. |
| T054 | T055–T057 transfer adapters and private picker |
| T061 | T062–T063 platform chooser presentation |
| All three checkpoints | T076–T078 performance, leak checks and documentation |

Integrate edits to `internal/domain/vault/entry.go`, `internal/ui/form.go`,
`internal/ui/details.go`, `internal/ui/app.go`, `scripts/apk-relink.sh` and
shared documentation sequentially. Keep native test runs on the same device
separate. Parallel file ownership does not permit simultaneous edits to shared APIs.

## Parallel examples by user story

| Story | Example after T033 |
| --- | --- |
| US1 | Write T034 domain boundaries while T035 covers clipboard ownership and T036 drives the editor. |
| US2 | Write T045 request races alongside T047 storage faults and T050 picker flows. After T061 split the desktop and Android UI adapters. |
| US3 | Run T066 Login characterization and T068 fixture backup work alongside T067 row semantics and T069 upgrade scenarios. |

## Implementation strategy

1. **MVP** Complete T001–T044 and demonstrate Secret Text with Login preserved. Validate old-format recovery with synthetic data. This is a demo milestone. All three P1 stories are required for release.
2. **Incremental delivery** Add the file snapshot and authorized Download, then finish legacy Login and native accessibility. Run each independent test before integration.
3. **Integration** Reconcile shared screens, rerun all three journeys together, then complete T076–T081 with evidence. Keep unavailable device results visible.

## Requirements coverage

| Requirements | Implement and verify |
| --- | --- |
| FR-001, FR-002 · Type and Login | T013–T015, T030–T032, T066–T067, T070–T073 |
| FR-003, FR-004 · Text and disclosure | T004, T034–T044, T077 |
| FR-005 · Edit and discard | T011, T015, T031, T034–T037, T045, T050, T052, T064 |
| FR-006, FR-007 · File operations | T045–T065 |
| FR-008 · Projection and accessibility | T030–T032, T066–T067, T072–T075 |
| FR-009 · Validation and capacity | T006–T008, T012–T018, T024, T043, T047, T054, T064 |
| FR-010, FR-011 · Offline and lock | T004, T027, T039–T044, T053, T059, T063, T068, T074, T077–T081 |
| FR-012 · Compatibility | T002–T003, T005–T011, T018–T029, T033, T068–T075 |
| SC-001 · First-time use | T080 |
| SC-002 · Exact text and file recovery | T003, T034–T044, T045–T065, T080 |
| SC-003 · Failed changes and interrupted downloads | T006–T011, T034, T045–T050, T054, T059, T064–T065, T080 |
| SC-004 · Previous releases and search time | T002–T003, T008–T009, T020, T066–T076, T080 |
