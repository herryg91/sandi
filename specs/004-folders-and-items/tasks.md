---
description: "Implementation tasks for folders and items with several credentials in Sandi"
---

# Tasks: Folders and items with several credentials

**Branch** `feat/folders-and-items` · [Specification](spec.md) · [Plan](plan.md) · [Research](research.md) · [Data model](data-model.md) · [Quickstart](quickstart.md)

**Contracts** [Vault format](contracts/vault-format.md) · [Operations](contracts/operations.md) · [UI](contracts/ui.md) · [Mockups](mockups/requirements.html)

## How to read this

- `[P]` can run beside the other `[P]` tasks of its group, because it touches other files. `[US1]`–`[US5]` are the stories of the specification.
- Paths start at the repository root. A named file that does not exist yet is created.
- Tests come first and must be seen to fail. They are required here by Principle VII and by the specification.
- `Item.Title` and similar names are rows of the [entity table](data-model.md#entities). Limits are stated there only.
- `docs/` changes together with the behaviour it describes. Use sample data only, never a real vault.
- A **commit point** means: `make test lint nonet logscan` is green, the app works, and the change is ready to be one commit.
- **No release before T083.** Until then version 3 may change in place.

| Phase | Plan step | Tasks |
| --- | --- | --- |
| 1 Setup | | T001 |
| 2 Foundation | 0, and the model and codec of 1 | T002–T014 |
| 3 Story 3, keep my existing vault | rest of 1 | T015–T028 |
| 4 Story 1, several credentials | 2 | T029–T049 |
| 5 Story 2, one secret at a time | 2 | T050–T056 |
| 6 Story 4, folders | 3 | T057–T067 |
| 7 Story 5, tidy up | 4 | T068–T077 |
| 8 Release | 5 | T078–T088 |

Story 3 comes before story 1: both are P1, and every other story writes the format that story 3 makes safe.

## Phase 1: Setup

- [X] T001 Run the checks of [quickstart 1 and 2](quickstart.md#1-prepare) on the unchanged code. Record the revision, results, both fixture sums, benchmark numbers and available devices in `specs/004-folders-and-items/validation/baseline.md`. Build Sandi 0.3.0 from its tag and make `old.sandi` with it, both outside the repository.

## Phase 2: Foundation

**Goal** One model and one format to write, with screens as before. Blocks every story.

### Rename, with no change of behaviour ([R14](research.md#r14--names-in-code-and-error-codes))

- [X] T002 Rename `Entry` to `Item` in Go names and file names in `internal/domain/vault/` (`entry.go` becomes `item.go`), its repository, `internal/usecase/`, `internal/ui/` and `tests/`. Keep `ui.Entry`, every error code string, every text on screen and both files in `testdata/`. Tests change in names only.
- [X] T003 Follow the renamed code names in `docs/CONVENTIONS.md`, `docs/system/architecture.md` and other pages that name them. Check that the diff of T002 holds renames only. **Commit point.**

### Tests first

- [X] T004 [P] Test in `internal/pkg/cryptobox/header_test.go` and `internal/pkg/cryptobox/cryptobox_test.go` that versions 1, 2 and 3 open, 4 gives `VAULT_NEWER_VERSION`, 0 is damaged, and only 3 can be sealed by the app.
- [X] T005 [P] Test the [version 3 grammar](contracts/vault-format.md#payload) in `internal/domain/vault/repository/vault_repository/codec_test.go`: round trip, every limit with one below and one above, unknown folder, equal IDs, credential count 0 and 21, padding, and an unusual URL or reserved folder name that must still open. Fuzz the readers of all three versions.
- [X] T006 [P] Move the writers of versions 1 and 2 to `internal/domain/vault/repository/vault_repository/codec_old_test.go`. Test round trips and the [conversion table](contracts/vault-format.md#reader) there. In `fixture_test.go` and `fixture_v2_test.go` expect items with one credential, and keep the pinned sums.
- [X] T007 [P] Test the model in `internal/domain/vault/item_test.go`: a kind with fields of another kind, empty, default and chosen names, `Short` at its limits, a secret kept or replaced on an edit, and a secret that does not open for another credential.

### Implementation

- [X] T008 Put the new model in `internal/domain/vault/entity.go`: `Folder`, `Item`, `Credential`, `ItemInput`, `ItemEdit`, `CredentialInput`, the summaries and views, and `SecretOwner` with a plain ID. Validate [data-model.md](data-model.md#entities) `Item.ID`, `Item.Title`, `Item.Notes`, `Item.Created`, `Item.updated`, `Item.Credentials`, `Credential.ID`, `Credential.Kind`, `Credential.Name`, `Credential.Username`, `Credential.password`, `Credential.Text`, `Credential.File name`, `Credential.file`. Work out `Credential.File size` and `Credential.Short` ([R7](research.md#r7--default-names), [R9](research.md#r9--copying-a-short-secret-text-on-android)).
- [X] T009 [P] Add version 3 to `internal/pkg/cryptobox/header.go` and `internal/pkg/cryptobox/cryptobox.go`. Sealing accepts version 3 only. The old writers in tests build their files without a path that the app could use.
- [X] T010 Write and read version 3 in `internal/domain/vault/repository/vault_repository/codec.go` and read versions 1 and 2 in `codec_old.go`, which replaces `codec_v2.go`. Check [data-model.md](data-model.md#entities) `Folder.ID`, `Folder.Name` (length and uniqueness only, not reserved names), `Item.Folder` and the length of `Item.URL`. Seal each secret as it is read. Work out the padded size before reserving memory.
- [X] T011 Seal for the owners of [R6](research.md#r6--ids-and-sealed-secrets) in `seal.go`, `upload.go`, `download.go` and `helpers.go` of `internal/domain/vault/repository/vault_repository/`. Change `NewEntryID` to `NewID` and `StageFile` to a credential ID in `internal/domain/vault/repository.go`.
- [X] T012 Rewrite add, edit, delete, reveal, search, download and settings on the new model in `internal/domain/vault/item.go`, `download.go`, `upload.go`, `settings.go`, `helpers.go` and `fakes_test.go`. A changed item gets its own copy of the credential list. Every operation builds a whole new `Vault`.
- [X] T013 Adapt `internal/usecase/safekeeping/`, `internal/usecase/transfer/`, `internal/ui/list.go`, `internal/ui/details.go`, `internal/ui/form.go` and `internal/ui/transfer.go` to items with exactly one credential. The screens stay as they are. All flows in `tests/` pass. Those that saved an older vault without a question now expect the existing upgrade question, which phase 3 completes.
- [X] T014 Describe version 3 as proposed, next to versions 1 and 2, in `docs/vault-format.md`. Correct what `docs/howitwork/save.md`, `docs/howitwork/sealing.md`, `docs/features/open-vault.md`, `docs/features/conflicts.md` and `docs/features/entries.md` say about when an older vault is upgraded and what a secret is sealed for. Run `make test-crypto test-threats test-crash`. **Commit point**, with a review for Principles III, IV and VII.

**Checkpoint** Both fixtures open with every value, and a new vault is version 3.

## Phase 3: User Story 3, keep my existing vault (P1)

**Goal** An older vault opens untouched and is upgraded only after a clear question.

**Independent test** Steps 1–3 of the [walkthrough](quickstart.md#3-walk-through).

### Tests first

- [X] T015 [P] [US3] Test every row of the [R5 table](research.md#r5--cleaning-the-url-field), for the form and for the upgrade, in `internal/domain/vault/url_test.go`, also with `HTTPS://`.
- [X] T016 [P] [US3] Test every row of the [R4 table](research.md#r4--when-to-ask-for-the-upgrade) on real files in `internal/domain/vault/repository/vault_repository/migration_test.go`: when a copy is kept, its exact bytes, no room for it, a file that changed between question and answer, and a vault that no longer fits in version 3 ([R13](research.md#r13--capacity)). Opening changes no byte.
- [X] T017 [P] [US3] Interrupt an upgrade at each step in `internal/domain/vault/repository/vault_repository/crash_test.go`. The old or the new vault is always whole.
- [X] T018 [P] [US3] Test the [save outcomes](contracts/operations.md#save) in `internal/domain/vault/upgrade_test.go`: decline, approve, answer twice, lock while asked, failed write and conflict. After the last two the next question lists the same texts again.
- [X] T019 [P] [US3] Test in `internal/usecase/safekeeping/upgrade_test.go` that an approved Save mine as a copy becomes the last vault, and in `internal/usecase/setting/setting_test.go` that a settings change asks too.
- [X] T020 [P] [US3] Drive the question in `tests/upgrade_test.go` and `tests/typed_conflict_test.go`: the list of texts, none without texts, Cancel keeps the draft and the next save asks again, viewing and copying never ask, Keep mine and Save mine as a copy ask, and nothing asks after the upgrade.

### Implementation

- [X] T021 [US3] Add `NormalizeURL` to `internal/domain/vault/entity.go` and use it for [data-model.md](data-model.md#entities) `Item.URL`. In an older vault an untouched text is accepted. Add `ITEM_URL_INVALID` to `internal/pkg/apperror/apperror.go`.
- [X] T022 [US3] Give `SaveCheck` the format of the session in `internal/domain/vault/repository.go`. Always target version 3 in `internal/domain/vault/repository/vault_repository/save.go` and `conflict.go`, and keep the old file as `<name>.pre-v3-<date>-<time>.bak` exactly when R4 says so.
- [X] T023 [US3] In `internal/domain/vault/helpers.go`, `upgrade.go` and `conflict.go` let `save` clean a copy, collect the removed texts with their titles in `UpgradeRequest`, and ask for every action including Save mine as a copy. The held change keeps its URLs until the write succeeds.
- [X] T024 [US3] Store the new location after an approved copy in `internal/usecase/safekeeping/upgrade.go`.
- [X] T025 [US3] Show the removed texts, in a part that scrolls, in both dialogs of `internal/ui/upgrade.go` ([contract](contracts/ui.md#upgrade-dialog)). Correct the texts about a kept copy where none is kept.
- [X] T026 [US3] Name the field **URL** in `internal/ui/form.go` and `internal/ui/details.go`. Show the error at the field and keep the form.
- [X] T027 [US3] Say item instead of entry in every text of `internal/ui/` and in the messages of `internal/pkg/apperror/apperror.go`. Turn `docs/features/entries.md` into `docs/features/items.md`, and update its links, `README.md`, `docs/README.md`, `docs/glossary.md` and the other pages of `docs/` (FR-026).
- [ ] T028 [US3] **Skipped by the owner, 2026-12-31.** Describe the upgrade in `docs/howitwork/save.md`, `docs/features/conflicts.md`, `docs/features/open-vault.md`, `docs/features/backup.md`, `docs/vault-format.md`, `docs/threat-model.md`, `docs/glossary.md` and `README.md`, also the new name of the kept copy. Run `make test-crypto test-threats test-crash`, because `make test` skips the crash tests. Do walkthrough steps 1–3 and 13 on the desktop with Sandi 0.3.0. Record them and a review for Principles III, V and VII in `specs/004-folders-and-items/validation/upgrade.md`. **Commit point.**

**Checkpoint** A vault of 0.3.0 opens, upgrades and compares equal, and 0.3.0 opens the kept copy.

## Phase 4: User Story 1, every credential of one app in one item (P1)

**Goal** Add, view, copy, edit, order and delete several credentials in one item. Finish phase 5 before showing this to anyone: only then is one secret at a time enforced everywhere.

**Independent test** Steps 4, 6, 7 and 8 of the [walkthrough](quickstart.md#3-walk-through).

- [ ] T029 [US1] **Skipped by the owner, 2026-12-31.** Try a `widget.List` with rows of different heights (`SetItemHeight`) and 1,000 items on the Android phone, in a throwaway program outside the repository. Record the result in `specs/004-folders-and-items/validation/list.md`. If it is not smooth, credential rows get the height of item rows.

### Tests first

- [X] T030 [P] [US1] Test adding, editing, ordering and deleting credentials in `internal/domain/vault/credential_test.go`: limits, wrong order lists, the last credential, others untouched, and an equal vault after a failure, conflict, lock or decline. Ordering opens no secret.
- [X] T031 [P] [US1] Test [slots](research.md#r8--several-files-in-one-form) in `internal/domain/vault/transfer_test.go` and `internal/usecase/transfer/transfer_test.go`: 20 files in one form, replacing one, closing one while it is read, a late answer, and closing the editor.
- [X] T032 [P] [US1] Test views, copy rules and notices in `internal/usecase/safekeeping/safekeeping_test.go` and `internal/usecase/safekeeping/text_test.go`, with a guarded and an unguarded clipboard. Item views hold no username.
- [X] T033 [P] [US1] Test search in `internal/domain/vault/vault_test.go`: chosen names match, default names, notes, secrets and file names do not, one row per item, words found in different places, and which rows must open. Extend `BenchmarkSearch1000` to 3,000 credentials.
- [X] T034 [P] [US1] Drive the acceptance scenarios for adding, viewing, editing and deleting in `tests/items_test.go`, with items going from one credential to two and back, and Add credential off with its reason at 20.
- [X] T035 [P] [US1] Drive the list in `tests/item_list_test.go`: closed and open rows, Copy per credential, and scrolling followed by a copy, so that no reused row acts for another item.
- [X] T036 [P] [US1] Drive every [way out of a form](contracts/ui.md#leaving-a-form) in `tests/leave_form_test.go`, each with no change, a change and a change undone, and a lock that does not wait. Press Android's Back with and without the focus in a text field.

### Domain and usecases

- [X] T037 [US1] Implement `AddCredential`, `UpdateCredential` and `DeleteCredential` in `internal/domain/vault/credential.go`, and several credentials and the order in `internal/domain/vault/item.go`. Add the `ITEM_` and `CREDENTIAL_` codes to `internal/pkg/apperror/apperror.go`. Name the [pending changes](contracts/operations.md#names-of-a-pending-change).
- [X] T038 [US1] Give the editor slots in `internal/domain/vault/upload.go` and `internal/domain/vault/domain.go`, and add `CloseSlot` to `internal/usecase/transfer/upload.go`.
- [X] T039 [US1] Return `Listing` with its rows, and whether search opens a row, from `internal/domain/vault/item.go`. Folders follow in T062.
- [X] T040 [US1] Offer `Item`, `Credential`, `CanCopy`, `Copy` and the credential methods in `internal/usecase/safekeeping/item.go`, `credential.go`, `copy.go` and `usecase.go` as in the [contract](contracts/operations.md#usecases). `CanCopy` replaces `CanCopyText`, and a `Short` text may be copied without a guarded clipboard (FR-011).

### Screens

- [X] T041 [US1] Split `internal/ui/form.go` and `internal/ui/details.go` into the four parts of the [UI contract](contracts/ui.md#screens-and-parts): `item_info.go`, `item_fields.go`, `credential_block.go` and `bottom_bar.go`. No change of behaviour, still one credential. **Commit point.**
- [X] T042 [US1] Build the item page and the credential page in `internal/ui/details.go`: title, URL and notes first, long notes cut to three lines with Show all, buttons in the bottom bar with the names of FR-007. Each page leads to the other. With 20 credentials Add credential is off and says why.
- [X] T043 [US1] Let Add item in `internal/ui/form.go` hold 1–20 blocks with Add credential and Remove. The name follows the type until it is changed, a new block scrolls into view, and one Save stores all. With 20 blocks Add credential is off and says why.
- [X] T044 [US1] Add the forms Add credential, Edit credential and Edit item in `internal/ui/form.go`. Edit item orders with Move up and Move down and shows no usernames. An item with one credential keeps its single Edit form.
- [X] T045 [US1] Show items and credentials as rows of one list in `internal/ui/list.go` and `internal/ui/widgets.go`. Set icon, name, spoken name, Copy and target of a row together. Open an item after it or one of its credentials is saved and when its title is chosen, and close all at lock.
- [X] T046 [US1] Send every way out through one step in `internal/ui/app.go` and `internal/ui/helpers.go`, also closing the window ([R11](research.md#r11--leaving-a-form)). Compare with the start of the form instead of `dirty`. Keep editing restores the highlight in the list. Send Android's Back through the same step: Fyne reports it as `mobile.KeyBack`, to the focused widget if there is one and else to the canvas. On the list pass it on with `GoBack`, as today.
- [X] T047 [US1] Name credentials in spoken labels, set the focus after Add, Remove and Move, and announce positions in `internal/ui/accessibility.go` and the parts ([contract](contracts/ui.md#keyboard-and-screen-readers)). Extend `tests/login_compatibility_test.go`.
- [X] T048 [US1] Update `docs/features/items.md`, `docs/features/search-and-copy.md`, `docs/howitwork/clipboard.md`, `docs/howitwork/file-transfer.md`, `docs/howitwork/screen-readers.md`, `docs/system/architecture.md`, `docs/threat-model.md` and `docs/glossary.md`. Say that recovery codes beside their password open together with the vault.
- [ ] T049 [US1] **Skipped by the owner, 2026-12-31.** Do walkthrough steps 4, 6, 7 and 8 on the desktop and the Android phone. Record them in `specs/004-folders-and-items/validation/items.md`. **Commit point.**

**Checkpoint** A login, a PIN and a file live in one item. An item with one credential takes no more steps than before.

## Phase 5: User Story 2, reveal one secret at a time (P1)

**Goal** Never two readable secrets, on any screen.

**Independent test** Step 5 of the [walkthrough](quickstart.md#3-walk-through), for every pair of types in both directions.

- [X] T050 [P] [US2] Drive every pair of types in both directions in `tests/readable_test.go`: on pages, in Add item and with the generator. No readable character of the first is left. Cover Hide, leaving, Save, lock and opening the page again.
- [X] T051 [P] [US2] Test in `internal/usecase/transfer/transfer_test.go` and `tests/secret_file_test.go` that an approved download covers one file only, also in an item with several files.
- [X] T052 [P] [US2] Extend `tests/sideleak_test.go` and `tests/memscan_linux_test.go` to an item with several secrets, credential names and folder names: revealing one opens no other, and nothing reaches logs, errors, titles or preferences.
- [X] T053 [US2] Keep one reference to what is readable in `internal/ui/app.go` ([R10](research.md#r10--one-readable-secret)). Reveal in `internal/ui/details.go`, Show in `internal/ui/credential_block.go` and `internal/ui/controls.go`, and Generate all replace it. Wipe the old one before showing the new one.
- [X] T054 [US2] Use one generator for the whole form in `internal/ui/credential_block.go` and `internal/ui/form.go`. It moves to the credential that asked for it.
- [X] T055 [US2] Update `docs/howitwork/sealing.md`, `docs/features/items.md` and `docs/features/generator.md`.
- [ ] T056 [US2] **Skipped by the owner, 2026-12-31.** Do walkthrough step 5 on the desktop and the Android phone. Record it with a review for Principle VI in `specs/004-folders-and-items/validation/readable.md`. **Commit point.**

**Checkpoint** Stories 1, 2 and 3 work together. This is the first version worth showing.

## Phase 6: User Story 4, separate work from personal (P2)

**Goal** See one folder at a time, and never lose an item with its folder.

**Independent test** Steps 10 and 12 of the [walkthrough](quickstart.md#3-walk-through), with folders made in the item form.

### Tests first

- [X] T057 [P] [US4] Test folders in `internal/domain/vault/folder_test.go`: name rules, 100 folders, rename, delete with and without items, a new folder in the same save as an item, and an equal vault after a failure, conflict, lock or decline.
- [X] T058 [P] [US4] Test `Listing` with folders in `internal/domain/vault/vault_test.go`: counts, order, No folder, and matches elsewhere.
- [X] T059 [P] [US4] Test `AddFolder`, `RenameFolder` and `DeleteFolder` with fakes in `internal/usecase/tidy/tidy_test.go`.
- [X] T060 [P] [US4] Drive the acceptance scenarios in `tests/folders_test.go`, also a save into a folder that is not open, deleting the open folder, and All items after unlock.

### Implementation

- [X] T061 [US4] Implement folders in `internal/domain/vault/folder.go` and `FolderChoice` in `internal/domain/vault/item.go` and `entity.go`. Validate [data-model.md](data-model.md#entities) `Folder.Name` in full, also the reserved names, and that `Item.Folder` exists. Add the `FOLDER_` codes to `internal/pkg/apperror/apperror.go`.
- [X] T062 [US4] Add the folder to the query, the counts and the matches elsewhere to `Listing` in `internal/domain/vault/item.go` and `internal/usecase/safekeeping/item.go` ([R12](research.md#r12--listing-folders-and-search-in-one-call)).
- [X] T063 [US4] Create `internal/usecase/tidy/` with `usecase.go` and `folder.go`. Wire it in `main.go`, `internal/ui/app.go` and `tests/helpers_test.go`, and add it to the usecase map in `docs/CONVENTIONS.md` and to `docs/system/architecture.md`.
- [X] T064 [US4] Show the folder choice, create, rename and delete in `internal/ui/folders.go` and `internal/ui/list.go`. Hide it without folders. Deleting keeps the items unless the other choice is made, and that button names their number.
- [X] T065 [US4] Add the folder with New folder to `internal/ui/item_fields.go` and `internal/ui/item_info.go`. Add item starts with the open folder. After a save show the item in its own folder.
- [X] T066 [US4] Write `docs/features/folders.md`, link it in `docs/README.md`, and update `docs/features/search-and-copy.md` and `docs/glossary.md`. Say that folders are no security boundary.
- [ ] T067 [US4] **Skipped by the owner, 2026-12-31.** Do walkthrough steps 10 and 12 on the desktop and the Android phone. Record them in `specs/004-folders-and-items/validation/folders.md`. **Commit point.**

**Checkpoint** The list, counts and search agree for every choice, and a vault without folders looks as before.

## Phase 7: User Story 5, tidy up what I already have (P2)

**Goal** Move many items and merge separate ones, all or nothing.

**Independent test** Steps 9 and 11 of the [walkthrough](quickstart.md#3-walk-through).

### Tests first

- [X] T068 [P] [US5] Test the [merge](data-model.md#merge) in `internal/domain/vault/merge_test.go`: names, order, URL, notes, text that is not a web address, both limits, plan equal to result, and Reveal called for notes only.
- [X] T069 [P] [US5] Test moving in `internal/domain/vault/folder_test.go`: 50 items in one save, a new folder on the way, and an unknown item that changes nothing.
- [X] T070 [P] [US5] Test `MoveItems`, `PlanMerge` and `MergeItems` in `internal/usecase/tidy/merge_test.go`.
- [X] T071 [P] [US5] Drive the acceptance scenarios in `tests/tidy_test.go`, also a selection that shrinks with the search or folder, a failed save, and a lock during selection and merge.

### Implementation

- [X] T072 [US5] Implement `MoveItems` in `internal/domain/vault/folder.go`, and `PlanMerge` and `MergeItems` in `internal/domain/vault/merge.go`. Zero the opened notes. Add `MERGE_NOTES_TOO_LONG` to `internal/pkg/apperror/apperror.go`.
- [X] T073 [US5] Offer them in `internal/usecase/tidy/usecase.go`, `folder.go` and `merge.go`.
- [X] T074 [US5] Add Select, Select all, the count and Move to folder in `internal/ui/selection.go` and `internal/ui/list.go`. Only items shown can stay selected.
- [X] T075 [US5] Build the merge screen in `internal/ui/merge.go`: pick the item to keep, see title, URL, folder, credentials, the texts that go from a URL field to the notes, and whether notes are joined, then confirm. The merged item is open afterwards.
- [X] T076 [US5] Update `docs/features/items.md`, `docs/features/folders.md`, `docs/features/conflicts.md` and `docs/howitwork/sealing.md`.
- [ ] T077 [US5] **Skipped by the owner, 2026-12-31.** Do walkthrough steps 9 and 11 on the desktop and the Android phone, and time step 9. Record them in `specs/004-folders-and-items/validation/tidy.md`. **Commit point.**

**Checkpoint** All five stories work, and no failed action leaves a trace in the file.

## Phase 8: Release

- [X] T078 [P] Update the design system to items, credential rows, the bottom bar and the folder choice in `design-system/project/screens.md`, `design-system/project/README.md` and `design-system/project/components/`.
- [X] T079 [P] Extend `tests/typed_backup_test.go` and `tests/memscan_linux_test.go` to vaults with folders and several credentials. Check `docs/features/backup.md`.
- [ ] T080 **Skipped by the owner, 2026-12-31.** Measure search (SC-006), unlock time and peak memory near 64 MiB on a laptop and the phone, compared with 0.3.0. Record them in `specs/004-folders-and-items/validation/performance.md`.
- [X] T081 Review the whole branch against the constitution: Principle IX in `internal/ui/` and `internal/domain/vault/`, `dirty` and other leftovers removed, one-line comments, no old writer in the app. Record it in `specs/004-folders-and-items/validation/review.md`.
- [X] T082 Run every command of [quickstart 2](quickstart.md#2-automatic-checks) and compare both fixture sums with T001. Record the results in `specs/004-folders-and-items/validation/review.md`.
- [X] T083 Freeze the format. Add `testdata/vault-v3.sandi` as the [contract](contracts/vault-format.md#fixtures) describes, pin its sum in `internal/domain/vault/repository/vault_repository/fixture_v3_test.go`, and remove "proposed" from `docs/vault-format.md` and `contracts/vault-format.md`. From here a change needs version 4.
- [ ] T084 **Skipped by the owner, 2026-12-31.** Do the whole [walkthrough](quickstart.md#3-walk-through) on macOS, Windows, Linux and Android with networking off. Record each result, and each missing device, in `specs/004-folders-and-items/validation/acceptance.md`.
- [ ] T085 **Skipped by the owner, 2026-12-31.** Do steps 2 and 4 to 13 with the keyboard only and with VoiceOver, Narrator, Orca and TalkBack. Record them in `specs/004-folders-and-items/validation/screen-readers.md`.
- [ ] T086 **Skipped by the owner, 2026-12-31.** Let one first-time user per platform try SC-001, and count the actions of SC-007. Record both in `specs/004-folders-and-items/validation/acceptance.md`.
- [X] T087 Write the release notes in `specs/004-folders-and-items/validation/release.md`: update every device first, what the upgrade removes, the kept copy, the clipboard on Android, and the formats read and written. Retake the screenshots in `docs/images/`.
- [X] T088 Read `docs/` once against the code, set the status in `spec.md`, and check all links. **Commit point.** Tagging and releasing are separate and need the owner's word.

## Dependencies

```text
T001 → Foundation → Story 3 → Story 1 → Story 2 ─┬─→ Story 4 → Story 5 → Release
                                                 └─→ first version worth showing
```

| Phase | Needs | Because |
| --- | --- | --- |
| Story 3 | Foundation | It asks before the new format is written |
| Story 1 | Story 3 | An item with two credentials exists in version 3 only |
| Story 2 | Story 1 | Two secrets can meet only once an item or form holds several |
| Story 4 | Story 1 | The folder is a field of the shared form parts |
| Story 5 | Stories 1 and 4 | A merge makes several credentials, a move needs folders |

Inside a phase: tests, then domain, then usecases, then screens, then documentation and the walkthrough. T041 must be finished before T043.

## Parallel work

| After | Can run side by side |
| --- | --- |
| T003 | T004, T005, T006, T007 |
| T008 | T009, beside the start of T010 |
| T014 | T015–T020 |
| T029 | T030–T036 |
| T049 | T050, T051, T052 |
| T056 | T057–T060 |
| T067 | T068–T071 |
| T077 | T078, T079 |

One story at a time is the better way for one developer: `item.go`, `form.go`, `list.go`, `helpers.go` and `apperror.go` are changed by several stories.

## Strategy

1. **First version worth showing** T001–T056, the three P1 stories. Story 1 alone would put several secrets in one form without the guard of story 2.
2. **Then** folders, then tidying. Each leaves a working app.
3. **Release** only after T083, with all five stories. Closest review: T010, T022 and T023 for the file, T040 and T053 for secrets.

## Coverage

| Requirement | Tasks |
| --- | --- |
| FR-001, FR-003 | T005, T007, T008, T010, T037, T043 |
| FR-002, FR-004 | T034, T037, T038, T043, T044 |
| FR-005, FR-006, FR-007 | T034, T035, T042, T044, T045 |
| FR-008, FR-009 | T013, T030, T034, T037, T042, T044 |
| FR-010 | T030, T036, T037, T046 |
| FR-011 | T007, T032, T040 |
| FR-012, FR-013 | T015, T021, T026, T041, T042, T065 |
| FR-014, FR-015 | T007, T011, T030, T050–T054, T068 |
| FR-016 | T010, T052, T079 |
| FR-017, FR-018, FR-019 | T057–T065 |
| FR-020 | T033, T039, T058, T062 |
| FR-021, FR-022 | T068–T075 |
| FR-023, FR-024 | T004–T006, T010, T015–T025, T083 |
| FR-025 | T044, T047, T084, T085 |
| FR-026 | T027, T078 |
| SC-001, SC-007 | T086 |
| SC-002 | T050, T056 |
| SC-003 | T006, T016, T028, T084 |
| SC-004 | T069, T077 |
| SC-005 | T017, T030, T057, T068, T071 |
| SC-006 | T033, T080 |
