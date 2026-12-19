---
description: "Implementation tasks for manual encrypted vault backups on desktop and Android"
---

# Tasks: Vault Backup

**Branch** `feat/drive-backup` · **Input** [Plan](plan.md) · [Specification](spec.md) · [Research](research.md) · [Data model](data-model.md) · [Quickstart](quickstart.md)

**Contracts** [Actions and files](contracts/backup.md) · [Android sharing](contracts/android-share.md) · [Preview](mockups/requirements.html)

Keep Sandi offline. The user controls every transfer. Preserve the vault format,
ordinary saves, automatic previous version and existing Open vault behavior.
Use only synthetic data, disposable locations and authorized test accounts.

## Format and paths

Paths start at the repository root. Document links are relative to this file.
Each checkbox names a deliverable or a recorded verification. A **[P]** group can
run concurrently once its preceding work is complete. Story labels follow the spec.
Field citations use the exact object and field wording in [data-model.md](data-model.md).

The spec requests independent tests and edge-case checks. Follow [Principle VII](../../.specify/memory/constitution.md)
and the plan. Write tests for new behavior first and observe the expected failures.
Keep passing characterization tests for existing behavior. Use in-memory fakes in
domain and usecase tests, temporary directories in repository tests, and the Fyne
headless driver in UI tests. Record device checks separately from simulations.

## Phase 1 — Setup and feasibility

**Purpose** Establish the baseline and check the two platform boundaries before committing to adapters.

- [ ] T001 Verify the pinned Go and Fyne versions in `go.mod`, run `go mod verify` and `make test nonet`, and record the baseline and available OS/device matrix in `specs/002-drive-backup/validation/baseline.md`.
- [ ] T002 [P] Probe same-folder exclusive moves on macOS, Windows and Linux with disposable files per research R3. Race a competing creator and interrupt staging. Record per-volume outcomes and unsupported cases in `specs/002-drive-backup/validation/desktop-probe.md`.
- [ ] T003 [P] Probe Android device-folder creation, sync, competing rename, cancellation and grant retention with synthetic documents per research R4. Record returned names, provider and API level in `specs/002-drive-backup/validation/storage-probe.md`.
- [ ] T004 [P] Build an isolated signed APK probe per research R5 with a private sample file and test receiver. Check chooser launch, selected-app read, denied writes, delayed reads and a physical-phone Drive round trip. Record evidence in `specs/002-drive-backup/validation/share-probe.md`.
- [ ] T005 Compare probe evidence against `specs/002-drive-backup/contracts/backup.md` and `specs/002-drive-backup/contracts/android-share.md`. Record adapter decisions and any missing platform evidence in `specs/002-drive-backup/validation/baseline.md` without adding probe code to the app.

**Checkpoint** Keep missing or failed checks open on the affected route. Require
proof of safe publication and read isolation before enabling that route. Shared
work and independently verified routes can proceed while hardware is unavailable.

## Phase 2 — Foundation for every story

**Purpose** Establish one verified snapshot path and a cancellable operation tied to the saved session. Covers FR-001–003 and FR-007–009.

### Contract and failure tests

- [ ] T006 [P] Add table-driven readiness, retained-edit, conflict, generation, stale-ID and cancellation race tests in `internal/domain/vault/backup_test.go` with a controllable repository in `internal/domain/vault/fakes_test.go`. Include lock and re-unlock at the same path.
- [ ] T007 [P] Test verified byte equality, missing, truncated, oversized and externally changed sources, source replacement after read, lock during stalled I/O and unchanged fingerprint, path and siblings in `internal/domain/vault/repository/vault_repository/backup_test.go`.
- [ ] T008 [P] Cover BeginLocal, SaveLocal, Cancel and Share against a fake vault in `internal/usecase/backup/backup_test.go`. Verify delayed confirmation after BeginLocal, dismissal, picker failure and an old callback during a new request. Cover draft rejection, duplicate taps, wrong route and all terminal outcomes.
- [ ] T009 [P] Check stable error codes and safe messages for every row of the failure contract in `internal/pkg/apperror/apperror_test.go`. Include raw path, URI and synthetic secret markers in simulated failures.
- [ ] T010 [P] Exercise Settings with edited text, reverted edits, toggled character options, a retained failed save and normal Save or Cancel in `tests/backup_settings_test.go`. Assert drafts survive a blocked request and existing controls stay usable.

### Shared implementation

- [ ] T011 Define the backup intent, request, result and storage interfaces at their consuming layers in `internal/domain/vault/domain.go`, `internal/domain/vault/repository.go`, `internal/pkg/filestore/store.go` and `internal/usecase/backup/usecase.go`. Keep file bytes behind the repository and allow test doubles or unavailable platform capabilities during incremental delivery.
- [ ] T012 Add the backup-specific codes and English messages from the failure contract to `internal/pkg/apperror/apperror.go`. Keep backup errors out of the ordinary save-conflict and retained-edit flows.
- [ ] T013 Track session changes and retained edits across create, open, inspect, lock, failed or successful writes and conflict resolutions in `internal/domain/vault/domain.go`, `internal/domain/vault/vault.go`, `internal/domain/vault/helpers.go` and `internal/domain/vault/conflict.go`. Apply [data-model.md](data-model.md) fields [`Saved revision.session generation`](data-model.md), [`Saved revision.mutation revision`](data-model.md) and [`Saved revision.retained-edits flag`](data-model.md).
- [ ] T014 Implement authorization, local confirmation, share intent, invalidation and the [per-attempt commit guard](data-model.md#operation-lifetime) including cancellation between retries in `internal/domain/vault/backup.go`. Release session locks before I/O. Apply [data-model.md](data-model.md) fields [`Backup request.opaque one-use ID`](data-model.md), [`Backup request.generation`](data-model.md), [`Backup request.revision`](data-model.md), [`Backup request.route`](data-model.md) and [`Backup request.cancellation state`](data-model.md).
- [ ] T015 First test invalid basenames and same-minute retries in `internal/pkg/filestore/backup_test.go`. Implement dated name generation in `internal/domain/vault/backup.go` and bounded collision candidate selection in `internal/pkg/filestore/backup.go`. Follow [data-model.md](data-model.md#naming) and [data-model.md](data-model.md) fields [`Backup request.suggested name`](data-model.md) and [`Local output.proposed basename`](data-model.md).
- [ ] T016 Capture the authorized session fingerprint and location under the repository lock, then compare a single bounded read outside the lock and dispatch only those checked bytes in `internal/domain/vault/repository/vault_repository/backup.go`. Apply [data-model.md](data-model.md) fields [`Saved revision.location`](data-model.md), [`Saved revision.last verified SHA-256`](data-model.md), [`Snapshot.encrypted bytes`](data-model.md), [`Snapshot.length`](data-model.md) and [`Snapshot.digest`](data-model.md).
- [ ] T017 Implement the four actions and map their outcomes in `internal/usecase/backup/backup.go` per [data-model.md](data-model.md) fields [`Result.local save with actual location`](data-model.md), [`Result.chooser launched`](data-model.md), [`Result.cancelled`](data-model.md) and [`Result.stable error`](data-model.md). Keep the request live when BeginLocal returns. Release only the matching request on Finished or Stopped per [operation lifetime](data-model.md#operation-lifetime). Leave preferences untouched.
- [ ] T018 Wire the shared usecase and platform capabilities in `main.go`, `internal/ui/app.go` and `tests/helpers_test.go`. Keep a route unavailable until its adapter is registered. Extend import restrictions in `.golangci.yml` for backup storage and Android access from usecases and pure domains.
- [ ] T019 Integrate the backup section and draft comparison into `internal/ui/settings.go` and `internal/ui/backup.go`. Retain existing controls, call one usecase per user action, disable duplicate requests, cancel on exit, keep I/O off the UI thread and reject stale results on the Fyne thread.
- [ ] T020 Run the shared suites under the race detector, including lock during blocked reads and cancellation at commit. Record results and unchanged legacy Settings, conflict and save tests in `specs/002-drive-backup/validation/foundation.md`.

**Checkpoint** Shared tests pass with fake destinations. No story may bypass the session or snapshot checks.

## Phase 3 — US1 · Save a copy on desktop (P1, MVP)

**Goal** Save an independent file on macOS, Windows and Linux with or without a Drive client. Covers FR-002–004 and FR-007–009.

**Independent test** Save twice offline in one minute. Check both files against the source, open a duplicate on another computer and verify that Settings, the working file, its previous version and last-used choice were unchanged by backup.

### Tests for US1

- [ ] T021 [P] [US1] Exercise desktop-only (`!android`) exclusive file creation, a racing writer, symlinks, read-only and unavailable directories, unsupported writable volumes, multiple collisions, cancellation between attempts, exhaustion and no retry on uncertain completion in `internal/pkg/filestore/backup_desktop_test.go`.
- [ ] T022 [P] [US1] Add process interruption cases before and after flush and publication in `internal/domain/vault/repository/vault_repository/backup_crash_test.go`. Use the existing `TestCrash_` test selector and verify the working file, prior backups and unrelated siblings survive.
- [ ] T023 [P] [US1] Drive Save backup as…, picker dismissal, double submission, late selection, actual location, browser instructions and retry after a folder disappears in `tests/backup_desktop_test.go`.

### Implementation for US1

- [ ] T024 [US1] Implement desktop-only (`!android`) bounded read-only source access and owner-only staging with flush, close and owned-file cleanup in `internal/pkg/filestore/backup_desktop.go`. Use [data-model.md](data-model.md) fields [`Local output.destination folder`](data-model.md) and [`Local output.staging identity`](data-model.md).
- [ ] T025 [P] [US1] Implement exclusive Linux publication and unsupported-volume error handling using research R3 in `internal/pkg/filestore/publish_linux.go`.
- [ ] T026 [P] [US1] Implement exclusive macOS publication with the existing x/sys bindings per research R3 in `internal/pkg/filestore/publish_darwin.go`.
- [ ] T027 [P] [US1] Implement Windows same-directory publication with write-through and no replacement or cross-volume copy per research R3 in `internal/pkg/filestore/publish_windows.go`.
- [ ] T028 [US1] Integrate [guarded collision retries](data-model.md#operation-lifetime), unsupported-folder errors, directory sync where supported and ambiguous-result handling in `internal/pkg/filestore/backup_desktop.go`. Register the desktop capability in `platform_desktop.go`. Return [data-model.md](data-model.md) fields [`Local output.actual basename`](data-model.md) and [`Local output.returned location`](data-model.md).
- [ ] T029 [US1] Add the desktop-only (`!android`) folder picker, proposed name, confirmation and actual saved location to `internal/ui/platform_desktop.go` and `internal/ui/backup_desktop.go`. Offer another local folder on unsupported storage. Provide sync-client checks and browser upload guidance without probing Drive or opening a writable target in the picker.
- [ ] T030 [US1] Run the desktop quickstart on all three systems, including no client, signed-out or disconnected client, unsupported writable folders, local retry and supported synced storage. Record safety checks and separate browser transfer evidence in `specs/002-drive-backup/validation/desktop.md`.

**Checkpoint** Demo the desktop MVP without a Google account. A successful local save confirms only the file on disk.

## Phase 4 — US2 · Share or save on Android (P1)

**Goal** Offer Share backup first and Save to device independently. Covers FR-001–003 and FR-005–009.

**Independent test** On a physical phone share a sample via Drive, check the destination in Drive and retrieve the file elsewhere. Dismiss the chooser, then save a second copy locally in airplane mode without a receiver. Compare both copies with the saved source.

### Tests for US2

- [ ] T031 [P] [US2] Exercise the local document adapter with a fake folder in `internal/pkg/filestore/backup_folder_test.go`. Include wrong authority, grant loss, short writes, interrupted rename, collisions, cancellation between attempts, ambiguous results, unexpected provider names, unverifiable output and preservation of unrelated documents.
- [ ] T032 [P] [US2] Specify staging, wall-clock jumps in both directions, time-zone changes, sleep, expiry boundaries, unavailable boot counts, reboot, cancellation, delayed reading, eviction, cleanup and process-recreation cases with synthetic snapshots in `internal/pkg/filestore/share_cache_test.go`.
- [ ] T033 [P] [US2] Prepare a test-only Android receiver and second ungranted caller in `tests/android/receiver/AndroidManifest.xml`, `tests/android/receiver/ReceiverActivity.java` and `tests/android/receiver/run.sh`. Test metadata, exact URI access, malformed paths, writes, denied callers and expiry per `specs/002-drive-backup/contracts/android-share.md`. Keep test components outside the product APK.
- [ ] T034 [P] [US2] Exercise the mobile Settings layout with injected picker and chooser outcomes in `tests/backup_mobile_test.go`. Cover unavailable receivers, cancellation, Save to device, repeated taps and lock before and after handoff. Assert no upload or chooser-success banner.

### Implementation for US2

- [ ] T035 [US2] Implement bounded, read-only source access without journal recovery in `internal/pkg/saf/saf_android.go` and `internal/pkg/filestore/backup_android.go`. Validate the device authority and preserve pre-existing folder grants without requesting lasting backup access.
- [ ] T036 [US2] Build the create-only document flow in `internal/pkg/filestore/backup_folder.go` and connect it in `internal/pkg/filestore/backup_android.go`. Check staged bytes, [authorize each attempt](data-model.md#operation-lifetime) and verify the returned document after rename. Fail closed on unsafe storage. Apply [data-model.md](data-model.md) fields [`Local output.destination folder`](data-model.md), [`Local output.staging identity`](data-model.md), [`Local output.proposed basename`](data-model.md), [`Local output.actual basename`](data-model.md) and [`Local output.returned location`](data-model.md).
- [ ] T037 [US2] Stage immutable ciphertext under a per-request private cache directory and persist boot-scoped elapsed time for expiry and cleanup in `internal/pkg/filestore/share_cache.go` per [Android lifetime rules](contracts/android-share.md#lifetime-and-limits) and [data-model.md](data-model.md) fields [`Shared output.opaque token`](data-model.md), [`Shared output.private ciphertext`](data-model.md), [`Shared output.safe display name`](data-model.md), [`Shared output.byte count`](data-model.md) and [`Shared output.expiry`](data-model.md).
- [ ] T038 [P] [US2] Implement the read-only provider in `scripts/android/BackupProvider.java` and declare it in `AndroidManifest.xml` per the [provider contract](contracts/android-share.md#provider). Check grant scope, exact token, containment, completed state, metadata allowlist and [same-boot elapsed age](contracts/android-share.md#lifetime-and-limits) on every query and open.
- [ ] T039 [P] [US2] Implement the scoped foreground-activity chooser dispatch in `internal/pkg/androidx/share_android.go` per the [request contract](contracts/android-share.md#request-and-recipient). Use one URI for stream and ClipData. Propagate launch failures without retaining the activity or reporting receipt.
- [ ] T040 [US2] Extend `scripts/apk-relink.sh` and `Makefile` to compile and merge the provider using the SDK before alignment and signing for both variants. Extend apk-check to reject missing classes, incorrect provider flags and activity changes. Verify the Android build and permission check in `.github/workflows/ci.yml` still runs on pull requests and main pushes, including a failing permission fixture in isolation.
- [ ] T041 [US2] Connect cache staging, guarded chooser launch, failed-launch cleanup and startup, foreground and next-share sweeps in `internal/pkg/filestore/share_android.go`, `platform_android.go` and `internal/ui/app.go`. Keep post-launch access independent of locking. Register local save and sharing separately.
- [ ] T042 [US2] Add Share backup, Save to device, local folder selection, actual saved path, retry and receiver guidance in `internal/ui/backup_android.go` and `internal/ui/platform_android.go`. Preserve ordinary working-folder access and existing lock behavior.
- [ ] T043 [US2] Run the Android quickstart and T033 receiver checks on the built APK. Exercise delayed reads across the background lock, clock changes, process restart, reboot, missing Drive, offline local save and a physical-phone Drive download. Record results in `specs/002-drive-backup/validation/android.md`.

**Checkpoint** A selected receiver can read only its sample snapshot. An unavailable receiver leaves local saving usable. Record real transfer evidence independently of chooser launch.

## Phase 5 — US3 · Use a saved version with Open vault (P2)

**Goal** Explain how to edit a separate working copy through the existing Welcome screen. Covers FR-002 and FR-010.

**Independent test** Begin with only a synthetic backup containing A, B and a custom timeout. Open a duplicate offline with the backup password, edit it and restart. Verify only that duplicate changed and became the last-used vault. Check wrong-password and damaged-file failures separately.

### Tests for US3

- [ ] T044 [P] [US3] Add a headless working-copy test using a temporary saved vault and fake backup capability in `tests/backup_open_test.go`. Verify the guidance, every saved field and setting, absence of later edits, restart selection and unchanged archive and original when present.
- [ ] T045 [P] [US3] Test a wrong password and tampered duplicate through Welcome and Unlock in `tests/backup_open_error_test.go`. Verify the same generic error, no revealed entries and no change to the last successful selection.
- [ ] T046 [P] [US3] Prepare desktop file and Android folder-selection checks, including multiple vaults in the folder and a missing original, in `specs/002-drive-backup/validation/open-copy.md` using the existing `docs/features/open-vault.md` flow.

### Implementation for US3

- [ ] T047 [US3] Add the platform-specific Open vault hints from the mockup in `internal/ui/backup.go` using the existing device context. Keep Welcome and unlock actions unchanged. Make clear that later edits apply to the chosen working copy.
- [ ] T048 [US3] Document copying or downloading an archive, selecting a local folder on Android, using the backup-time password and checking the next launch in `docs/features/open-vault.md`. Explain how to preserve the original archive.
- [ ] T049 [US3] Execute the independent test offline with the original missing and again with a newer original present. Record results for desktop and Android in `specs/002-drive-backup/validation/open-copy.md` and verify that no action replaces the active vault in place.

**Checkpoint** Ordinary Open vault on a working copy suffices. No new recovery screen or import flow is introduced.

## Phase 6 — Polish and cross-platform validation

**Purpose** Validate the complete feature and record actual results for SC-001–004.

- [ ] T050 [P] Write the feature guide, Settings actions, browser instructions, receiver limits and archive-copy guidance in `docs/features/backup.md`, `docs/features/settings.md`, `docs/glossary.md` and `docs/README.md`. Include the mechanism page in the index. Check links against `docs/features/open-vault.md`.
- [ ] T051 [P] Write the snapshot and previous-version explanation in `docs/howitwork/backup.md` and link it from `docs/howitwork/save.md`. Document storage boundaries, Android provider lifetime, build changes and residual risks in `docs/system/architecture.md`, `docs/system/android.md`, `docs/system/build.md` and `docs/threat-model.md`. Review the before/after views in `specs/002-drive-backup/plan.md` for drift.
- [ ] T052 [P] Run the six Android ↔ desktop directions in `specs/002-drive-backup/quickstart.md`. Compare digests, fields, settings, archive independence and subsequent offline edits. Record local and real Drive outcomes separately in `specs/002-drive-backup/validation/portability.md` for SC-002.
- [ ] T053 [P] Measure small, typical, entry-limit and near-size-limit backups, memory use and lock responsiveness. Run `make bench` and collect phone unlock and search timings against the plan in `specs/002-drive-backup/validation/performance.md`.
- [ ] T054 [P] Conduct the timed per-OS trials for SC-001 and SC-004 in `specs/002-drive-backup/spec.md`. Record anonymous counts, elapsed times excluding transfer, and upload understanding in `specs/002-drive-backup/validation/usability.md`. Leave incomplete trials open.
- [ ] T055 Execute the full regression, race, crash, leak, network, lint and notices checks in `specs/002-drive-backup/quickstart.md` and dependency scans in `.github/workflows/ci.yml`. Verify both APK variants, inspect native glue and DEX separately, and record SC-003 outcomes in `specs/002-drive-backup/validation/security.md`.
- [ ] T056 Review evidence for FR-001–010 and SC-001–004, including all incomplete routes, in `specs/002-drive-backup/validation/review.md`. Name the file-handling checks under Principles I–VII, review boundaries and helper depth under VIII–IX, and verify visuals and licensing under X–XI against `.specify/memory/constitution.md`.

## Phase 7 — Update the project wiki (`docs/`)

**Purpose** Keep affected pages current with each implementation change per
[`CLAUDE.md`](../../CLAUDE.md). After T056, reconcile the wiki with the finished
app and the evidence for each platform.

- [ ] T057 [P] Verify the T050 instructions against the desktop and Android flows using `docs/features/backup.md`, `docs/features/settings.md` and `docs/features/open-vault.md`. Correct labels, local fallback instructions, browser upload steps and how to open a separate working copy. Distinguish a local save from a receiver-confirmed upload.
- [ ] T058 [P] Check `docs/howitwork/backup.md` and `docs/howitwork/save.md` against the interruption, lock and collision results. Correct discrepancies about automatic previous versions, independent copies and cancellation.
- [ ] T059 [P] Cross-check the T051 descriptions in `docs/system/architecture.md`, `docs/system/android.md`, `docs/system/build.md` and `docs/threat-model.md` with the shipped adapters, APK checks and recorded device results. Identify unsupported routes and distinguish temporary access from copies retained by a recipient.
- [ ] T060 Verify `docs/glossary.md` and `docs/README.md` cover every backup term and page from T057–T059. Fix omissions. Check that the root `README.md` points to the wiki and describes the supported backup options accurately.
- [ ] T061 Follow every new or changed link from `docs/README.md`, check the backup pages for broken anchors, secrets, personal data and machine-specific paths, and fix any findings. Record the final wiki review in `specs/002-drive-backup/validation/review.md`.

**Checkpoint** Users can find both platform workflows and Open vault guidance
from the wiki index. Every documented capability matches the validated build.

## Dependencies and execution order

```text
Setup and probes T001–T005
  └── Common session and snapshot T006–T020
      ├── US1 desktop T021–T030       ← desktop probe
      ├── US2 Android T031–T043       ← local and sharing probes
      └── US3 working copy T044–T049  ← ordinary saved fixture
All three stories ──> T050–T054 ──> T055 ──> T056
Wiki after T056 ──> T057–T059 ──> T060 ──> T061
```

- Run T001 first. T002–T004 use isolated test environments. T005 records what is known. A failed route stays disabled until its proof passes.
- The common test group precedes shared implementation. T011–T020 run in order. Complete T020 before integrating story changes.
- Within a story follow the numbered order, except for adjacent parallel groups. Run the group's tests after combining its work. Use `!android` guards on desktop-specific files and keep builds usable when only one platform adapter is present.
- US1 and US2 are independent after the common contracts. US3 can start with an existing fixture. The common Settings harness can supply a fake capability for guidance checks. Use actual output from both P1 stories for T052.
- Keep T050–T054 in isolated environments or schedule their device use separately. T055 and T056 close the combined review. No untested route counts as passing.
- After T056, review feature, mechanism and system pages in parallel. Consolidate terms and links at T060, then finish the wiki review at T061.

## Parallel examples

| Story | Concurrent work | Join |
| --- | --- | --- |
| US1 | T021 storage tests, T022 interruption tests and T023 UI tests | Before T024. After T024 run T025–T027 per OS, then integrate at T028. |
| US2 | T031 folder tests, T032 cache tests, T033 receiver and T034 UI tests | Before T035. After T037 run T038 provider and T039 chooser together, then package at T040. |
| US3 | T044 successful open, T045 failed unlock and T046 manual checks | Before T047. T049 runs after the guidance is ready. |

## Implementation strategy

1. **Desktop MVP** — Complete shared prerequisites and US1. Demonstrate local backup and opening a duplicate with Drive absent. Keep the Android work in the release scope.
2. **Android** — Verify local storage and restricted sharing separately. Confirm actual Drive compatibility on a phone and keep the local option accessible.
3. **Working copies** — Finish US3 guidance, verify existing Open vault behavior and run the cross-platform matrix with real feature output.
4. **Release review** — Close Phase 6 with reproducible evidence. Report blocked checks explicitly.
5. **Wiki** — Complete Phase 7 against the verified build before marking the feature done.
