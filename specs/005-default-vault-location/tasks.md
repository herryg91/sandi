---
description: "Implementation tasks for the default vault folder on macOS"
---

# Tasks: Default vault folder on macOS

**Branch** `feat/macos-vault-folder` · **Feature** 005 · [Specification](spec.md) · [Plan](plan.md) · [Mockups](mockups/requirements.html)

**Design** [Research](research.md) · [Data model](data-model.md) · [UI contract](contracts/ui.md) · [Operations](contracts/operations.md) · [Validation guide](quickstart.md)

## Format and paths

Paths in backticks start at the repository root. Create named files that are missing.
Links are relative to this file. In field citations, the text before the first dot
names a row in [Values and owners](data-model.md#values-and-owners). The rest names
its field or existing Go identifier. These references describe the data, without
prescribing new Go types.

Follow [Principle VII](../../.specify/memory/constitution.md) and the
[plan gates](plan.md#constitution-check). Add failing cases for new behavior
before the corresponding implementation. Keep passing baseline behavior green.
Use temporary homes and synthetic vaults. Serialize tests that override the home
directory. `[P]` marks work that can run together in the groups below.

## Phase 1: Setup

**Goal** Establish a reproducible baseline on the feature branch.

- [X] T001 Verify Go and module versions against `go.mod`, run `go mod verify` and the focused command in [quickstart section 2](quickstart.md#2-automated-checks). Record the revision, environment and baseline results in `specs/005-default-vault-location/validation/baseline.md`.
- [X] T002 Prepare the disposable home and fixture checksums per [quickstart](quickstart.md#1-prepare-an-isolated-home). Verify the `startIn` and `startOn` entry points in `tests/helpers_test.go` can reuse preferences with the same temporary home. Record the fixture and isolation checks in `specs/005-default-vault-location/validation/baseline.md` without local paths or secrets.

**Checkpoint** The test harness can simulate a second launch without reading the developer's vault.

## Phase 2: Foundation

**Goal** Establish the shared location policy and storage contract before enabling any new behavior.

- [X] T003 [P] Define the single home-child constant beside `Location` in `internal/domain/vault/entity.go` for [`Suggested parent.single child`](data-model.md#values-and-owners). Keep filesystem lookup outside the domain.
- [X] T004 [P] Declare the optional `InitialWriter` capability separately from `Store` in `internal/pkg/filestore/store.go` per [Boundaries](contracts/operations.md#boundaries). Keep existing callers and stores source-compatible.
- [X] T005 [P] Cover the four proposed creation codes in `internal/pkg/apperror/apperror_test.go`, then add their stable codes and messages to `internal/pkg/apperror/apperror.go` per [Failure boundaries](contracts/operations.md#failure-boundaries). Preserve existing collision and permission messages.

**Checkpoint** Run `go test ./internal/domain/vault ./internal/pkg/filestore ./internal/pkg/apperror`. No default or persistence behavior has changed.

## Phase 3: User Story 1 - Create a vault in my home folder (P1, MVP)

**Goal** Preview the new location without side effects, create safely after validation and remember the exact file.

**Independent test** Use a fresh temporary Mac home. Open Create, go back, then try a password mismatch. Verify no directory appeared. Complete creation without choosing a folder and unlock the same file after relaunch. Repeat with an existing directory and a free name.

### Tests for User Story 1

- [X] T006 [P] [US1] In `internal/pkg/filestore/initial_darwin_test.go` cover exact default, existing directory and permissions, unrelated custom parents, invalid URIs, missing ancestors, links, blocked or read-only parents and literal percent escapes using the [publication contract](contracts/operations.md#first-publication-on-macos). Exercise the actual new writer.
- [X] T007 [P] [US1] In `internal/pkg/filestore/initial_failures_darwin_test.go` use [per-call operation overrides](contracts/operations.md#deterministic-publication-tests) to exercise a late file or link, swapped parent or staging identity, unsupported exclusive move, short writes, failed flush or close, and post-move verification errors. Race real competing creators separately. Assert the [failure outcomes](contracts/operations.md#failure-boundaries), winning bytes and cleanup ownership.
- [X] T008 [P] [US1] In `internal/domain/vault/repository/vault_repository/initial_test.go` exercise a store with and without `InitialWriter`. Assert only encrypted v3 bytes reach creation, a writer error never falls back, and copies still use `WriteNew`. Add a Darwin override for the embedded `faultyStore` in `internal/domain/vault/repository/vault_repository/initial_darwin_test.go` so its existing “new” fault is observed.
- [X] T009 [P] [US1] Add `TestCrash_InitialPublication` to `internal/pkg/filestore/initial_crash_darwin_test.go` using the [two subprocess exit points](contracts/operations.md#deterministic-publication-tests). Assert exit statuses, absent or byte-identical destination and unchanged siblings. Extend `test-crash` in `Makefile` to include the filestore package alongside the existing repository tests.
- [X] T010 [P] [US1] Drive preview, Back, rejected passwords, missing acknowledgment, valid creation, double submission, lock during creation and relaunch in `tests/create_darwin_test.go`. Include a nonstandard home with spaces and Unicode, a preexisting sibling and stale picker history. Verify the path shown, exact file count and remembered location.

### Implementation for User Story 1

- [X] T011 [US1] Implement `Desktop.WriteInitial` with a compile-time capability assertion in `internal/pkg/filestore/initial_darwin.go` for desktop Darwin only. Validate [`Active location.vault.Location`](data-model.md#validation) and match [`Suggested parent.Absolute home`](data-model.md#values-and-owners) to the exact parent. Acquire and hold the directory per [steps 1–2](contracts/operations.md#first-publication-on-macos), including creation races and the explicit-parent path.
- [X] T012 [US1] Complete the writer in `internal/pkg/filestore/initial_darwin.go` per [steps 3–5](contracts/operations.md#first-publication-on-macos) using [per-call filesystem operations](contracts/operations.md#deterministic-publication-tests). Stage encrypted bytes, verify identities, reuse the exclusive move in `internal/pkg/filestore/publish_darwin.go` once, sync, verify by bounded readback and clean up only owned temporary files. Map failures by publication stage.
- [X] T013 [US1] At the initial write point in `internal/domain/vault/repository/vault_repository/create.go` dispatch to the optional capability per [Boundaries](contracts/operations.md#boundaries). Preserve session installation, key disposal and the existing lock check. Run T006–T009, confirm both packages run crash cases with `make test-crash` and verify `TestFixture_V3Opens` passes.
- [X] T014 [US1] In `internal/ui/create.go` and `internal/ui/create_darwin.go` introduce the Mac proposal for [`Suggested parent.Absolute home`](data-model.md#values-and-owners), [`Confirmed destination.parent URI`](data-model.md#values-and-owners) and [`Confirmed destination.full leaf name`](data-model.md#values-and-owners). Keep the proposed URI separate from listable picker results. Use a complementary build path in `internal/ui/create_other.go` for the existing behavior. Keep the existing Change action usable for explicit choices while the proposal is pending. Leave `startFolder` unchanged.
- [X] T015 [US1] In `internal/ui/create.go` snapshot [`Active location.vault.Location`](data-model.md#validation) and name at submission, prevent duplicate actions and stale navigation, clear password buffers and use the existing Access success path for [`Last vault.preference.KeyLastVault`](data-model.md#values-and-owners). Restore the form on failure without changing the remembered path.
- [X] T016 [US1] Update the creation helper and collision fixture in `tests/helpers_test.go` and `tests/create_test.go`. Derive expected conflict and backup locations from the selected parent in `tests/conflict_test.go`, `tests/backup_desktop_test.go` and `tests/typed_backup_test.go`. Run T010 and the focused checks, then document the default and adjacent backup in `docs/features/create-vault.md` and `docs/howitwork/save.md`.

**Checkpoint** SC-001 and the create/relaunch part of FR-005 pass. Demonstrate this increment independently before expanding the dialog.

## Phase 4: User Story 2 - Choose another destination (P1)

**Goal** Edit the name or folder independently, restore the default in one click and recover safely from a blocked destination.

**Independent test** Seed an occupied default file. Retry through Change, edit the stem, select Documents and restore the default without losing the name. Verify Cancel, then confirm a free destination and compare the original bytes. Repeat with no known home and an explicit folder.

### Tests for User Story 2

- [X] T017 [P] [US2] Add table-driven checks in `internal/ui/vault_file_darwin_test.go` for the [name examples and validation rules](data-model.md#validation), including typed and pasted suffixes, invalid components, dotted names, literal URI characters and a selection that excludes the fixed suffix.
- [X] T018 [P] [US2] In `tests/change_darwin_test.go` drive name-only, folder-only and combined edits, nested picker dismissal, reset with and without a default directory, confirmed custom paths and dialog cancellation. Assert no extra picker, mkdir or implicit confirmation. In `tests/keyboard_test.go` locate the editable name independently of the old placeholder and retain the dialog visibility check.
- [X] T019 [P] [US2] In `tests/create_retry_darwin_test.go` drive unknown home, blocked default, missing custom folder, collision, denied write and uncertain publication through the [UI contract](contracts/ui.md). Check the specific message, original bytes, unchanged preference and retry to a writable destination. Exercise Save as a copy separately in `tests/upgrade_test.go`.

### Implementation for User Story 2

- [X] T020 [US2] Build the Mac-only editor in `internal/ui/vault_file_darwin.go` from the [`Dialog draft.parent`](data-model.md#values-and-owners), [`Dialog draft.editable stem`](data-model.md#validation) and [`Dialog draft.constant suffix`](data-model.md#values-and-owners). Use the Sandi kit, select only the stem, render the suffix separately and apply normalization to this field without changing shared input or password handling.
- [X] T021 [US2] In `internal/ui/vault_file_darwin.go` handle Choose folder, dismissal and **Use default folder** per [transitions](data-model.md#transitions). Preserve the draft name, update [`Last picked folder.App.lastFolder`](data-model.md#values-and-owners) only on a returned selection and ignore callbacks from closed dialogs.
- [X] T022 [US2] In `internal/ui/create_darwin.go` and `internal/ui/create.go` route new Mac vaults to the dedicated editor. Commit [`Confirmed destination.parent URI`](data-model.md#values-and-owners) and [`Confirmed destination.full leaf name`](data-model.md#values-and-owners) together on Use this file. Keep Cancel local to the draft and leave the shared copy dialog in `internal/ui/upgrade.go` intact.
- [X] T023 [US2] Integrate the [recovery messages](contracts/operations.md#failure-boundaries) in `internal/ui/create.go` and `internal/ui/vault_file_darwin.go`. Preserve the confirmed path, show missing-parent and invalid-input states, re-enable Change and allow retry without silently substituting a path or retrying an uncertain write.
- [X] T024 [US2] Run T017–T019 and the creation and upgrade regressions. Update `docs/features/create-vault.md` with the confirmed dialog behavior, suffix examples, reset, error recovery and the difference between changing a draft and writing the file.

**Checkpoint** SC-002 and SC-003 pass. Recheck SC-001 after enabling the new editor.

## Phase 5: User Story 3 - Keep using my existing vault (P2)

**Goal** Keep the usual starting location and reach the hidden default folder directly without moving any vault.

**Independent test** Prepare distinct vaults sharing a filename at the former and new defaults. Remember the former. Relaunch, then open a custom vault. Navigate from that directory to **Sandi folder** in one click, explicitly select the intended file, unlock and relaunch. Compare both original files.

### Tests for User Story 3

- [X] T025 [P] [US3] Extend `internal/ui/picker_test.go` with precedence and fallback coverage. In `internal/ui/open_vault_darwin_test.go` cover missing, unreadable, empty, linked and disappearing default directories, stale or out-of-order listings, Browse cancellation, reader closure and duplicate selection.
- [X] T026 [P] [US3] Add a real UI journey in `tests/open_vault_darwin_test.go` with same-named files, a renamed vault, a custom path and a shared preference store across launches. Check shortcut navigation without auto-open, explicit selection, inspection failure, wrong password, cancellation and the final Unlock path. Verify backup and secret transfer starting folders remain independent.
- [X] T027 [P] [US3] In `internal/usecase/access/access_test.go` use table-driven fakes to verify the [Access boundaries](contracts/operations.md#boundaries) across failed Create, inspection, failed Unlock, successful Unlock and Start. Assert that the stored URI changes only on success.

### Implementation for User Story 3

- [X] T028 [US3] Implement the Mac chooser state in `internal/ui/open_vault_darwin.go` for [`Open chooser.Start URI`](data-model.md#values-and-owners), [`Open chooser.viewed directory`](data-model.md#values-and-owners) and [`Open chooser.available shortcut`](data-model.md#values-and-owners). Retain `pickerStart` precedence. Offer Sandi folder when available, otherwise use the existing full picker.
- [X] T029 [US3] Build directory navigation and the scrollable listing in `internal/ui/open_vault_darwin.go` using [`Open chooser.list generation`](data-model.md#values-and-owners) and [`Open chooser.entries identified by URI`](data-model.md#values-and-owners). List off the UI thread, accept only current results, clear stale selections and support empty, unreadable and renamed entries per the [Open contract](contracts/ui.md#open-vault--fr-005-and-fr-006).
- [X] T030 [US3] Wire the chooser and Browse into `internal/ui/platform_desktop.go`, `internal/ui/open_vault_darwin.go` and `internal/ui/welcome.go` with build-selected routing. Keep the non-Mac desktop entry point in `internal/ui/open_vault_other.go`. Close returned readers and hand one [`Active location.vault.Location`](data-model.md#values-and-owners) to the existing inspection callback. Respect [`Last picked folder.App.lastFolder`](data-model.md#values-and-owners) and [`Last vault.preference.KeyLastVault`](data-model.md#values-and-owners) across dismissal, unlock and relaunch. Keep the ordinary picker for other desktops.
- [X] T031 [US3] Run T025–T027 and the existing open, conflict and backup checks. Document the shortcut, Browse, picking order and old-path behavior in `docs/features/open-vault.md` and `docs/howitwork/file-picker.md`.

**Checkpoint** SC-004 passes without moving, copying, migrating or renaming a vault automatically.

## Phase 6: Polish and cross-cutting checks

**Goal** Verify all three stories together on macOS and record the evidence.

- [X] T032 [P] Reconcile `docs/system/architecture.md`, `docs/system/build.md` and `docs/threat-model.md` with the implemented picker, temporary home setup, directory policy, exclusive move and uncertain-write behavior. Check references in `docs/README.md`.
- [X] T033 [P] Run the full [automated checks](quickstart.md#2-automated-checks) including race, crash, fixtures, lint, dependency, no-network, log and benchmark checks. Record commands, actual results, skipped checks and Mac timings in `specs/005-default-vault-location/validation/checks.md`. Confirm no dependency or vault format change.
- [X] T034 After T033 rebuild the Mac binary from the current checkout and follow all eight [offline walkthrough steps](quickstart.md#3-offline-walkthrough) in one disposable home. Monitor each launch with `nettop` by PID. Require zero observed TCP or UDP sockets before merge. Record revision, binary checksum, socket counts per launch, SC-001 through SC-004, redacted paths, original file checksum comparisons and any unrun scenarios in `specs/005-default-vault-location/validation/acceptance.md`.
- [X] T035 Review the implementation against [the plan gates](plan.md#constitution-check) and [conventions](../../docs/CONVENTIONS.md). Record findings for Principles I–XI in `specs/005-default-vault-location/validation/review.md`, explicitly covering III–VII for file creation, failure recovery, stale sessions, secret hygiene and test evidence. Resolve regressions and rerun affected checks before reporting readiness.

## Dependencies and execution order

```text
Setup T001–T002 → Foundation T003–T005
                       ├─ US1 T006–T016 → US2 T017–T024 ─┐
                       └─ US3 T025–T031 ──────────────────┴─ T032–T033 → T034 → T035
```

- Work in phase order by default. Complete setup before foundation. All three
  foundation tasks must finish before starting the stories.
- US2 integrates with the confirmed location and submission handling from US1.
  Its tests use their own temporary data. US3 can proceed separately after
  foundation using explicitly seeded vaults. Keep its picker work independent
  of the Create form. Merge both paths before Phase 6.
- Within each phase, finish the parallel group before the next sequential task.
  Run the pertinent tests as each behavior lands. Confirm that each failing case exposes the
  intended behavior before changing production code.
- Keep code and corresponding documentation together in each story change.
  Existing security checks remain in force. Dedicated voice and screen reader
  work stays out of scope.
- Windows compatibility changes are allowed in the relevant tasks. Use lightweight
  automated Windows checks when available. Defer all manual Windows testing and
  review. T033–T035 require no Windows device or Windows sign-off.

## Parallel examples

| After | Tasks that can proceed together | Independent work |
| --- | --- | --- |
| T002 | T003, T004, T005 | Domain constant, optional store contract, errors |
| Foundation · US1 | T006, T007, T008, T009, T010 | Directory handling, publication failures, dispatch, interruption, Create form |
| T016 · US2 | T017, T018, T019 | Filename rules, dialog navigation, retry and copy |
| Foundation · US3 | T025, T026, T027 | Chooser behavior, relaunch journey, Access preferences |
| T024 and T031 | T032, T033 | Documentation and automated checks |

## Implementation strategy

**MVP** Complete T001–T016 and demonstrate first creation and relaunch with no manual folder selection.
Then finish the second P1 story for control over the destination. Complete the P2
shortcut and in-place reopening before the combined acceptance run. The MVP
checkpoint alone does not establish readiness for the whole feature.

| Spec requirement | Implementation and verification |
| --- | --- |
| FR-001, FR-002 | T003, T006–T016, T034 |
| FR-003, FR-003a, FR-003b | T017–T024, T034 |
| FR-004 | T005–T009, T011–T013, T019, T023–T024 |
| FR-005 | T008, T010, T013, T015, T019, T026–T027, T030 |
| FR-006 | T025–T031, T034 |
