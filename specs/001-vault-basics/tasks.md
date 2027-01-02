---
description: "Task list for feature 001, vault basics (MVP)"
---

# Tasks: Vault Basics (MVP)

**Input**: design documents in `specs/001-vault-basics/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md),
[threat-scenarios.md](threat-scenarios.md)

**Tests**: required. Constitution VII asks for tests in every layer and test-first for crypto and
the vault format. Each threat-scenario ID (T01–T75) is named in the task that writes its test.
Threat IDs `T01`–`T75` are **not** task IDs; task IDs here have three digits (`T001`).

**Before you start**:

- Go 1.26.5 (research R1; a recorded deviation from "latest stable", plan.md Complexity Tracking).
- Open decision (research R5): this list follows the plan as written, with a fresh salt on every
  save and the master password held sealed. If the owner amends Principle IV to a fresh salt
  only when the master password changes, tasks T027, T041 and T042 change.
- After every task, update `docs/` in the same change (CLAUDE.md). Each phase ends with a docs
  task that lists the pages it touches.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: the user story the task belongs to (US1–US7)
- Paths are from the repository root, as in [plan.md](plan.md) "Source Code"

---

## Phase 1: Setup (shared infrastructure)

**Purpose**: the module, the build, the lint rules and the conventions every later task follows.

- [X] T001 Create `go.mod` (module `github.com/herryg91/sandi`, `go 1.26.0`, `toolchain go1.26.5`) requiring exactly `fyne.io/fyne/v2 v2.8.4`, `golang.org/x/crypto v0.61.0` and `golang.org/x/sys`, then run `go mod tidy` and commit `go.sum` (plan.md Primary Dependencies)
- [X] T002 [P] Create `FyneApp.toml` (app name Sandi, app ID, version 0.1.0) and `AndroidManifest.xml` with no `<uses-permission>` at all and `android:allowBackup="false"` (research R15)
- [X] T003 [P] Create `Makefile` with the targets in quickstart.md §1–§3: `test`, `test-crypto`, `test-threats` (runs `-run 'Test(Leak|Tamper|Replace|SideLeak|Netguard|Passgen|Strength|Harden|Memseal)_'`), `test-crash`, `lint`, `nonet`, `bench`, `run` (fresh throwaway preferences folder), `apk`, `apk-check` (`aapt2 dump permissions`, fail on any permission), `mac-check`; desktop builds use `-trimpath -ldflags=-buildid=` (research R18)
- [X] T004 [P] Create `.golangci.yml` (golangci-lint v2): `depguard` with the layer table in plan.md "Layer rules", `forbidigo` with the research R3 bans (`fyne.LoadResourceFromURLString`, `App.OpenURL`, `widget.NewHyperlink*`, `storage.ParseURI` outside `internal/pkg/filestore`) and `fmt.Print*`/`log.*` outside `main.go`, plus `gosec`, `errcheck`, `staticcheck`
- [X] T005 [P] Write `docs/CONVENTIONS.md`: reservin's backend conventions adapted for a GUI app with no database: layer folders and file names (`domain.go`, `entity.go`, `repository.go`, `usecase.go`, `errors.go`, `helpers.go`), Principle IX with the constitution's example, the comment rules, `[]byte` for secrets and the S1–S6 list in contracts/usecases.md, how tests are named and where they live
- [X] T006 [P] Add third-party assets: IBM Plex Sans and Plex Mono `.ttf` with `OFL.txt` in `internal/ui/fonts/`, the zxcvbn top-10,000 list in `internal/pkg/strength/common.txt`, and `NOTICE` naming both with their licenses (research R13, R19)
- [X] T007 [P] Create `scripts/nonet/main.go`: for GOOS darwin, windows, linux and android, list every edge *importer → `net`, `net/*` (except `net/url`), `crypto/tls`* in `go list -deps -json ./...` and fail on any edge not in the research R3 allow-list (threat T40)
- [X] T008 [P] Create `.github/workflows/ci.yml`: on Linux, macOS and Windows run `make lint test test-crypto test-threats test-crash nonet`; also `govulncheck ./...` (T60), `go mod verify` (T61) and a license check that fails on GPL or AGPL (T62)
- [X] T009 [P] Create `internal/usecase/cases_test.go`: fail when a folder under `internal/usecase/` has the same name as a folder under `internal/domain/` (plan.md, Principle VIII)
- [X] T010 Write `docs/system/build.md` (prerequisites, every Makefile target, CI jobs, the no-network check) and `docs/system/conventions.md` linking to `docs/CONVENTIONS.md`; add both to `docs/README.md`

### Spikes (Android risks, plan.md "Open risks")

Each spike is a throwaway program kept outside the module tree; only its recorded result is
committed. They block Phase 10 (Android) only, not the desktop stories.

- [X] T011 [P] Spike the research R8 SAF save journal (write `.tmp`, delete `.bak`, rename vault → `.bak`, rename `.tmp` → vault) on local storage, Google Drive and Dropbox providers, including providers without `FLAG_SUPPORTS_RENAME`; record the result in `specs/001-vault-basics/research.md` R8 and plan.md "Open risks"
- [X] T012 [P] Spike the Android clipboard timer (research R12 options 1–3: `AlarmManager`, a short foreground service, clear on return and on lock); record the result in research.md R12. If only option 3 works, stop and ask the owner to amend SC-007 for Android before Phase 10
- [X] T013 [P] Spike JNI through `driver.RunNative` from Fyne's NativeActivity: one call each for `FLAG_SECURE`, a `ClipData` with `IS_SENSITIVE`, and `DocumentsContract.createDocument`; record the result in plan.md "Open risks"

---

## Phase 2: Foundational (blocking prerequisites)

**Purpose**: the crypto, the in-memory sealing, the process hardening, the file store, the
domain types and the app shell that every story uses.

**⚠️ CRITICAL**: no user story starts until this phase is done.

### Infrastructure packages

- [X] T014 [P] Create `internal/pkg/apperror/apperror.go` (`Error{Code, Msg}`, `New(code, msg)`, one constant and one message per row of contracts/errors.md) and `apperror_test.go` with `TestSideLeak_ErrorMessages` (threat T31): no message holds a path, a title or a secret placeholder
- [X] T015 [P] Create `internal/pkg/netguard/netguard.go` (`Install()` replaces `http.DefaultTransport` and `http.DefaultClient.Transport` with one that always fails with `network disabled`, research R3) and `netguard_test.go` with `TestNetguard_BlocksHTTP` (T41)
- [X] T016 [P] Write `internal/pkg/hardening` tests first: `hardening_linux_test.go` with `TestHarden_LinuxNoSameUserRead` (T70: the test re-runs itself as a child that calls `Apply`; the parent's read of `/proc/<pid>/mem` and `PTRACE_ATTACH` both fail with `EACCES` or `EPERM`) and `TestSideLeak_NoCoreDump` (T35), and `hardening_windows_test.go` with `TestHarden_WindowsDACL` (T71: `OpenProcess(PROCESS_VM_READ)` from a second process is denied)
- [X] T017 Implement `internal/pkg/hardening`: `linux.go` and `android.go` (`prctl(PR_SET_DUMPABLE, 0)`, `RLIMIT_CORE = 0`), `darwin.go` (`RLIMIT_CORE = 0`), `windows.go` (process DACL that denies `PROCESS_VM_READ`, `PROCESS_VM_WRITE`, `PROCESS_VM_OPERATION`, `PROCESS_CREATE_THREAD` and `PROCESS_DUP_HANDLE` to everyone but SYSTEM), each exposing `Apply() error` (research R21 #1–#3)
- [X] T018 [P] Write `internal/pkg/memseal/memseal_test.go` first: `TestMemseal_LockedPages` (T73: on Linux `/proc/self/smaps` shows `Locked` > 0 and `dd` in `VmFlags` for the key's and an opened field's pages; on Windows `VirtualLock` succeeded), `TestMemseal_BoundToOwner` (T74), `TestMemseal_DestroyZeroes` (T75), plus a round trip and a tampered-blob case
- [X] T019 Implement `internal/pkg/memseal`: `memseal.go` (`New() (*Box, error)` with a random 32-byte key, `Seal(plain, owner)` → nonce(24) ‖ ciphertext ‖ tag(16) with XChaCha20-Poly1305 and `owner` as associated data, `Open(sealed, owner)`, `Destroy()` zeroes and unmaps), `alloc_unix.go` (`mmap` + `mlock`, `MADV_DONTDUMP` on Linux) and `alloc_windows.go` (`VirtualAlloc` + `VirtualLock`); the key and every opened field live in those pages (research R6, R21 #4). If the payload needs a best-effort locked buffer, add that function to contracts/usecases.md in the same change
- [X] T020 [P] Write `internal/pkg/cryptobox` tests first, and see them fail: `kat_test.go` (Argon2id vectors from the reference implementation without secret or associated data, with a one-line note on how they were made; XChaCha20-Poly1305 vector A.3.1 of draft-irtf-cfrg-xchacha-03), `header_test.go` (`TestLeak_HeaderHasNoVerifier` T03, `TestLeak_ParamsAtLeastFloor` T07, `TestTamper_DowngradeRejectedFast` T13, `TestTamper_ParamBombRejectedFast` T14, `TestTamper_NewerVersionUntouched` T15 at header level), `cryptobox_test.go` (`TestLeak_FreshSaltNoncePerSave` T05, skipped under `-short`) and `fuzz_test.go` (`FuzzDecodeHeader`, T18)
- [X] T021 Implement `internal/pkg/cryptobox`: `header.go` (the 80-byte layout and every reader rule in contracts/vault-format.md "Header", bounds checked before the KDF, codes `VAULT_NOT_SANDI`, `VAULT_NEWER_VERSION`, `VAULT_WRONG_PASSWORD_OR_DAMAGED`, plus `ReadHeader(file)` for Inspect) and `cryptobox.go` (`Seal(header, payload, master)` with a fresh salt and nonce from `crypto/rand`, Argon2id 64 MiB / t=3 / p=4, XChaCha20-Poly1305 with the header as AAD; `Open(file, master)`, files over 64 MiB rejected) (research R4, R5); add `ReadHeader` to contracts/usecases.md
- [X] T022 [P] Create `internal/pkg/filestore`: `store.go` (`Store{Read, WriteAtomic(loc, data, backup), WriteNew, Exists, Sibling}`), `desktop.go` (build tag `!android`: research R8 desktop steps 1–4 with `fsync`, `WriteNew` with `O_EXCL`, `VAULT_NOT_FOUND`, `VAULT_UNREADABLE`, `VAULT_NO_WRITE_PERMISSION`) and `desktop_test.go` in `t.TempDir()` (atomic replace, `.bak` holds the given backup bytes, `WriteNew` refuses an existing file, a read-only folder, a missing file)

### Domain `vault` and its repository

- [X] T023 Create `internal/domain/vault/entity.go`: `Vault` (data-model.md `Vault.Settings`, `Vault.Entries`), `Entry` (data-model.md `Entry.ID`, `Entry.Title`, `Entry.URL`, `Entry.Username`, `Entry.Password`, `Entry.Notes`, `Entry.CreatedAt`, `Entry.UpdatedAt`), `EntryID`, `Secret`, `SecretOwner`, `SecretField` (Password, Notes), `EntrySummary`, `EntryInput`, `Settings` with `DefaultSettings()` (data-model.md `Settings.AutoLock`, `Settings.ClipboardClear`, `Settings.Generator.Length`, `Settings.Generator.Upper`/`.Lower`/`.Digits`/`.Symbols`), `GeneratorSettings`, `Location` (data-model.md `Location`) and `State` (NoVault, Locked, Unlocked, Saving, Conflict)
- [X] T024 Create `internal/domain/vault/domain.go` (`IVault` as in contracts/usecases.md), `repository.go` (`IRepositoryVault` as in contracts/usecases.md, plus `NewEntryID() (EntryID, error)` because the domain may not import `crypto/rand`; add it to the contract) and `errors.go` (the domain's `apperror` values)
- [X] T025 Create `internal/domain/vault/vault.go`: the `vault` struct holding the repository, state and last-active time; `New(repo)`, `State`, `LastActive`, `Touch`, and `Lock` (calls `repo.Close`, drops entries and summaries, goes to Locked; data-model.md "Session states" and "What each transition clears"); `vault_test.go` with a fake `IRepositoryVault` in `fake_test.go` covering the Lock transition
- [X] T026 [P] Write `internal/domain/vault/repository/vault_repository/codec_test.go` first: payload round trip, padding to the next 1,024 bytes (`TestLeak_PaddingHidesCount` T06), rejection of every rule in contracts/vault-format.md "Payload" and "Entry" (non-zero padding, flag bits 4–7, count over 10,000, a duplicate ID, `updated at` before `created at`, over-long fields), and `FuzzDecodePayload` (T18)
- [X] T027 Create `internal/domain/vault/repository/vault_repository/repository.go` (struct holding the `filestore.Store`, the location, the `memseal.Box`, the sealed master password and the SHA-256 fingerprint) and `seal.go` (`Seal`/`Reveal` with owner = entry ID ‖ field name, `NewEntryID` from `crypto/rand`, `Close` destroys the box and zeroes the sealed master password) (research R5, R6)
- [X] T028 Implement `internal/domain/vault/repository/vault_repository/codec.go`: encode and decode the payload layout in contracts/vault-format.md; decoding seals each password and note at once through `seal.go` and zeroes the buffer, and validates data-model.md `Vault.Entries`, `Entry.ID` (unique), `Entry.Title`, `Entry.URL`, `Entry.Username`, `Entry.Password`, `Entry.Notes`, `Entry.CreatedAt`, `Entry.UpdatedAt` and every `Settings.*` range; any violation is `VAULT_WRONG_PASSWORD_OR_DAMAGED` (research R7)

### Domain `preference`

- [X] T029 [P] Create `internal/domain/preference/` (`domain.go` with `IPreference`, `entity.go`, `preference.go`, `repository.go` with `IRepositoryPreference`, `preference_test.go` with a fake) and `internal/domain/preference/repository/preference_repository/repository.go` over Fyne `Preferences`, storing data-model.md `Preference.LastVault` only (research R16). If depguard flags `preference` importing `vault`, move `Location` to `internal/pkg/location` as contracts/usecases.md says

### App shell

- [X] T030 [P] Create `internal/ui/theme.go`: a `fyne.Theme` mapping `design-system/project/tokens.json` (colors, spacing, `control-h`, radii) and embedding the Plex fonts from `internal/ui/fonts/` (research R19)
- [X] T031 Create `internal/ui/app.go` (`Run(app, cases)`: one window titled `Sandi` or the vault's file name only, screen switching, the lock button slot top right on desktop and in the top bar on the phone, as in design-system/project/screens.md), `internal/ui/toast.go` (ClipboardToast) and `internal/ui/helpers.go` (one helper: `apperror` code → the message in contracts/errors.md)
- [X] T032 Create `main.go`: `netguard.Install` → `hardening.Apply` → repositories → domains → usecases → `ui.Run`; the only file allowed `fmt`/`log`
- [X] T033 Update `docs/`: `docs/system/architecture.md` (layers, packages, the depguard table), `docs/howitwork/encryption.md` (cryptobox: header, KDF, AAD, fresh salt and nonce), `docs/howitwork/sealing.md` (memseal, session key, owner binding, process hardening and its limits), `docs/vault-format.md` (moved from contracts/vault-format.md, which then links to it), `docs/threat-model.md` (seeded from threat-scenarios.md with the scenarios tested so far: T03, T05, T06, T07, T13–T15, T18, T31, T35, T40, T41, T70, T71, T73–T75, plus "Not covered"), new terms in `docs/glossary.md` (vault, master password, KDF, AAD, session key, sealed secret, owner, fingerprint), links in `docs/README.md`

**Checkpoint**: crypto, sealing, hardening and the file store pass their tests; the app starts to
an empty window.

---

## Phase 3: User Story 1, create a vault and save passwords (Priority: P1) 🎯 MVP

**Goal**: a first-time user creates a vault, adds entries, and finds them again after restarting.

**Independent test**: on a fresh install, create a vault in a temp folder, add two entries, quit,
start again, unlock, and see both entries unchanged.

### Tests for User Story 1

- [X] T034 [P] [US1] Write `internal/pkg/strength/strength_test.go`: `TestStrength_RejectsWeak` (T52: 1,000 entries from the common list, short ones, `aaaa…`, `1234…`, `qwerty…`, each with its reason) and a table for the Fair, Good and Strong levels (research R13)
- [X] T035 [P] [US1] Write `internal/domain/vault/repository/vault_repository/create_save_test.go` in `t.TempDir()`: Create refuses an existing file (`VAULT_EXISTS`), create → save → open round trip, `.bak` holds the previous file, `TestLeak_NoPlaintextInFile` (T01: no fixture secret as UTF-8, lowercase, UTF-16LE or base64), `TestReplace_BackupTampered` (T23), and `BenchmarkUnlock`
- [X] T036 [P] [US1] Write `internal/domain/vault/repository/vault_repository/crash_test.go`: the SC-006 crash loop (the test re-runs itself as a child that saves in a loop; the parent sends `SIGKILL` at random times 100 times; after each kill the vault opens with the old or the new contents) and `TestSideLeak_FolderContents` (T33); wire it to `make test-crash`
- [X] T037 [P] [US1] Add to `internal/domain/vault/vault_test.go`: Create rules (data-model.md "Master password": mismatch, weak with reason, not acknowledged), AddEntry rules (data-model.md `Entry.Title` required after trimming, `Entry.URL`, `Entry.Username`, `Entry.Password`, `Entry.Notes` limits, `Entry.CreatedAt`/`Entry.UpdatedAt` set in UTC), state Unlocked → Saving → Unlocked, and nothing kept when a save fails
- [X] T038 [P] [US1] Write `internal/usecase/access/vault_access_test.go` (Start with no last vault, MasterPasswordStrength, CreateVault remembers the last vault, Unlock) and `internal/usecase/safekeeping/entry_test.go` (AddEntry, ListEntries with an empty query), table-driven with fakes
- [X] T039 [P] [US1] Write `tests/create_test.go` with the Fyne test driver: the Story 1 independent test above, plus acceptance scenarios 1–6 (Create disabled until acknowledged, weak meter and reason, "Passwords do not match", refuse an existing name, "Title is required", "No entries yet" on an empty vault)

### Implementation for User Story 1

- [X] T040 [P] [US1] Implement `internal/pkg/strength/strength.go`: `Estimate(pw []byte) Result` per research R13 (the three Weak rules with their reasons, the entropy levels), `go:embed common.txt`
- [X] T041 [US1] Implement `internal/domain/vault/repository/vault_repository/create.go` (`Create`: encode the empty vault, `cryptobox.Seal`, `filestore.WriteNew`, then start the session: memseal box, sealed master password, fingerprint) and `save.go` (`Save`: read the file and compare its SHA-256 with the fingerprint (`VAULT_CHANGED_ON_DISK`, research R9), open the master password, encode with each secret opened one at a time, `cryptobox.Seal`, `WriteAtomic` with the bytes just read as `.bak`, store the new fingerprint, zero every buffer)
- [X] T042 [US1] Implement `internal/domain/vault/repository/vault_repository/open.go`: `Open` reads the file, `cryptobox.Open`, decodes through `codec.go` (secrets sealed at once), stores the sealed master password and the fingerprint, zeroes the payload; this is the single place that returns `VAULT_WRONG_PASSWORD_OR_DAMAGED` (contracts/errors.md rules)
- [X] T043 [US1] Implement in `internal/domain/vault/vault.go` `Create` (data-model.md "Master password" rules with `subtle.ConstantTimeCompare` and `strength.Estimate`) and `Open`; in `internal/domain/vault/entry.go` `AddEntry` (validates data-model.md `Entry.Title`, `Entry.URL`, `Entry.Username`, `Entry.Password`, `Entry.Notes`; sets `Entry.ID` through `repo.NewEntryID` and `Entry.CreatedAt`/`Entry.UpdatedAt`; seals the password and notes; saves through the repository with state Saving) and `Summaries("")` sorted by title, then username
- [X] T044 [US1] Implement `internal/usecase/access/`: `usecase.go` (struct, `New`, `IUsecase` and the types in contracts/usecases.md), `vault_access.go` (`Start`, `MasterPasswordStrength`, `CreateVault` then `SetLastVault`, `Unlock`), `errors.go`
- [X] T045 [US1] Implement `internal/usecase/safekeeping/`: `usecase.go` (struct, `New`, `IUsecase`, the types in contracts/usecases.md), `entry.go` (`AddEntry`, `ListEntries`), `errors.go`
- [X] T046 [P] [US1] Implement `internal/ui/welcome.go` (the display name, "Create new vault", "Open vault") and `internal/ui/create.go` (desktop save dialog for the location, two `widget.NewPasswordEntry` fields, StrengthMeter, Acknowledge checkbox; converts to `[]byte`, calls `CreateVault`, sets the text to `""`: S1)
- [X] T047 [P] [US1] Implement `internal/ui/unlock.go`: UnlockPanel with one password field (S1), the error message from `helpers.go`, and the "no recovery" help text
- [X] T048 [P] [US1] Implement `internal/ui/list.go` (EntryRow list showing title, username and URL, the "No entries yet" hint with "Add entry") and `internal/ui/form.go` in add mode (title, URL, username, password, notes; S3 and S5 cleared on save, cancel or lock; "Title is required")
- [X] T049 [US1] Wire the vault repository, the preference repository, `access` and `safekeeping` in `main.go`
- [X] T050 [US1] Create `testdata/vault-v1.sandi` with fake entries and the master password `test-only-not-a-real-password`, generated by `go test -run TestFixture -update` in `internal/domain/vault/repository/vault_repository/fixture_test.go`; `TestFixture_V1Opens` must keep passing for every release
- [X] T051 [US1] Update `docs/`: `docs/features/create-vault.md`, `docs/features/entries.md` (add), `docs/howitwork/save.md` (atomic save, `.bak`, fingerprint, the crash loop), `docs/howitwork/unlock.md`, `docs/threat-model.md` (T01, T23, T33, T52), `docs/glossary.md`, `docs/README.md`

**Checkpoint**: Story 1 works on desktop and its tests pass. This is the MVP.

---

## Phase 4: User Story 2, open the vault on any device and copy a password (Priority: P1)

**Goal**: open any vault file, unlock it, find an entry by typing, copy its username or password,
and have the clipboard cleared.

**Independent test**: copy a vault from Story 1 to another folder, open it, unlock, search, copy the
password, paste it, and see the clipboard empty after the timeout.

### Tests for User Story 2

- [X] T052 [P] [US2] Write `internal/domain/vault/repository/vault_repository/tamper_test.go`: `TestTamper_BitFlips` (T10), `TestTamper_Truncate` (T11), `TestTamper_Append` (T12), `TestTamper_NewerVersionUntouched` (T15, file bytes unchanged), `TestTamper_Splice` (T16), `TestTamper_SameErrorSameTime` (T17), `TestLeak_NoEarlyReject` (T04), `TestReplace_ForeignVault` (T21), `TestReplace_RollbackKnownLimit` (T22), and Inspect cases (not a vault, newer version, missing, unreadable)
- [X] T053 [P] [US2] Write `internal/pkg/clipboard/desktop_test.go`: copy, clear after the timeout only if the clipboard still holds the value, leave a different value alone, `Clear` on demand (Story 2 #7, #8)
- [X] T054 [P] [US2] Add to `internal/domain/vault/vault_test.go`: the data-model.md "Search rule" (each word, case-insensitive, title, URL or username, never password or notes; sorted by title, then username) and `Reveal` with the right owner; add `BenchmarkSearch1000` (< 100 ms)
- [X] T055 [P] [US2] Write `internal/usecase/access/open_test.go` (Start with a last vault, Start with a missing one, OpenVault for a vault and for a non-vault) and `internal/usecase/safekeeping/copy_test.go` (Copy username and password, the notice time comes from data-model.md `Settings.ClipboardClear`, the opened password is zeroed), plus `TestSideLeak_Preferences` (T32) in `internal/domain/preference/repository/preference_repository/repository_test.go`
- [X] T056 [P] [US2] Write `tests/open_copy_test.go`: acceptance scenarios 1–8 of Story 2 with the Fyne test driver, including the same message for a wrong password and a flipped byte

### Implementation for User Story 2

- [X] T057 [P] [US2] Implement `internal/domain/vault/repository/vault_repository/inspect.go`: `Inspect` reads only the header through `cryptobox.ReadHeader` (no KDF)
- [X] T058 [P] [US2] Implement `internal/pkg/clipboard/clipboard.go` (`Clipboard` interface from contracts/usecases.md) and `desktop.go` (build tag `!android`: Fyne clipboard, the value kept as `[]byte`, a timer, clear only on a `subtle.ConstantTimeCompare` match; the string conversion is S6)
- [X] T059 [US2] Implement in `internal/domain/vault/vault.go` `Inspect`, and in `internal/domain/vault/entry.go` query filtering in `Summaries` (data-model.md "Search rule") and `Reveal(id, field)`
- [X] T060 [US2] Implement in `internal/usecase/access/vault_access.go` `OpenVault` and the last-vault and missing-file cases of `Start` (`VAULT_NOT_FOUND`), and `SetLastVault` after a successful `Unlock`
- [X] T061 [US2] Implement `internal/usecase/safekeeping/copy.go`: `Copy` opens one field through `Reveal`, calls `Clipboard.Copy` with data-model.md `Settings.ClipboardClear`, zeroes the field, returns the `ClipboardNotice`; `ListEntries` passes the query
- [X] T062 [US2] Implement in `internal/ui/welcome.go` and `internal/ui/unlock.go` "Open vault" with the system file picker and "Open a different vault"; in `internal/ui/list.go` the SearchField filtering as the user types; create `internal/ui/details.go` with the masked password and "Copy username" / "Copy password"; show the toast "Password copied. Clears in 30 s" from `toast.go`; wire the clipboard in `main.go`
- [X] T063 [US2] Update `docs/`: `docs/features/open-vault.md`, `docs/features/search-and-copy.md`, `docs/howitwork/clipboard.md`, `docs/threat-model.md` (T04, T10–T12, T16, T17, T21, T22, T32, T36 desktop timeout), `docs/glossary.md`, `docs/README.md`

**Checkpoint**: Stories 1 and 2 work on desktop independently.

---

## Phase 5: User Story 3, edit and delete entries (Priority: P2)

**Goal**: view an entry with its password hidden, reveal it, edit any field, delete after confirming.

**Independent test**: edit one entry's password, delete another, lock, unlock, and see both changes.

- [X] T064 [P] [US3] Add to `internal/domain/vault/vault_test.go`: `UpdateEntry` (data-model.md `Entry.Title`, `Entry.URL`, `Entry.Username`, `Entry.Password`, `Entry.Notes` limits; `PasswordChanged` false keeps the sealed password; `Entry.UpdatedAt` set, `Entry.CreatedAt` kept), `DeleteEntry`, `ENTRY_NOT_FOUND`
- [X] T065 [P] [US3] Add to `internal/usecase/safekeeping/entry_test.go`: `Entry` (notes opened, caller zeroes), `RevealPassword`, `UpdateEntry`, `DeleteEntry`
- [X] T066 [P] [US3] Write `tests/edit_delete_test.go`: Story 3 acceptance scenarios 1–3 and its independent test (reveal until hide, leave or lock; edit then cancel; delete then cancel)
- [X] T067 [US3] Implement in `internal/domain/vault/entry.go` `Entry`, `UpdateEntry` and `DeleteEntry`, each saving through the repository
- [X] T068 [US3] Implement in `internal/usecase/safekeeping/entry.go` `Entry`, `RevealPassword`, `UpdateEntry` and `DeleteEntry`
- [X] T069 [US3] Implement in `internal/ui/details.go` Reveal and Hide (S2; back to the mask on hide, leave or lock), notes (S5), Edit, and Delete with a confirm dialog; in `internal/ui/form.go` edit mode with Cancel
- [X] T070 [US3] Update `docs/features/entries.md` (view, reveal, edit, delete), `docs/glossary.md`, `docs/README.md`

---

## Phase 6: User Story 4, generate strong passwords (Priority: P2)

**Goal**: generate a random password from the entry form, with length and character types.

**Independent test**: open the generator from the form, generate with different settings, use one,
save, and see the saved password match.

- [X] T071 [P] [US4] Write `internal/pkg/passgen/passgen_test.go`: `TestPassgen_Unbiased` (T50: chi-square over 100,000 characters per set, p > 0.001), `TestPassgen_EverySetPresent` (T51: 10,000 runs), lengths 8 and 128, `GENERATOR_NO_CHARSET`, `GENERATOR_LENGTH_RANGE`
- [X] T072 [P] [US4] Write `internal/usecase/safekeeping/generator_test.go` (`GeneratePassword` with the vault's defaults, `CopyGenerated` with the same clear time as Copy) and `tests/generator_test.go` (Story 4 acceptance scenarios 1–4)
- [X] T073 [US4] Implement `internal/pkg/passgen/passgen.go`: `Generate(opt Options) ([]byte, error)` per research R14 (the four sets, one character from each enabled set, `crypto/rand.Int`, Fisher–Yates with `crypto/rand`), validating data-model.md `Settings.Generator.Length` and `Settings.Generator.Upper`/`.Lower`/`.Digits`/`.Symbols`
- [X] T074 [US4] Implement `internal/usecase/safekeeping/generator.go`: `GeneratePassword` and `CopyGenerated`
- [X] T075 [US4] Implement `internal/ui/generator.go` (opened from the form with the vault's generator defaults; length slider 8–128, four toggles, "Use password" fills the masked field, "Copy" shows the toast; S4) and wire passgen in `main.go`
- [X] T076 [US4] Update `docs/features/generator.md`, `docs/threat-model.md` (T50, T51), `docs/glossary.md`, `docs/README.md`

---

## Phase 7: User Story 5, lock manually and auto-lock (Priority: P2)

**Goal**: lock with one action, and lock by itself on idle, sleep, screen lock and (phone)
background.

**Independent test**: unlock, wait past the idle time, see the unlock screen and no entry data;
repeat with the lock button.

- [X] T077 [P] [US5] Write `internal/pkg/syslock/sleep_test.go`: a wall-clock gap over 5 s against the monotonic clock reports `Sleep` (research R11)
- [X] T078 [P] [US5] Write `internal/usecase/access/lock_test.go`: `Lock` for every `LockReason` clears the clipboard and locks the domain; `CheckIdle` locks after data-model.md `Settings.AutoLock` and on `Sleep`/`ScreenLocked`; `KeepAlive` postpones it; `Background` then `Foreground` after 30 s locks, before 30 s does not
- [X] T079 [P] [US5] Write `tests/lock_test.go`: the lock button on every unlocked screen, idle lock, an unsaved edit discarded and reported after the next unlock (Story 5 #5), and the clipboard cleared on lock and on quit (`TestSideLeak_ClipboardCleared`, T36)
- [X] T080 [P] [US5] Implement `internal/pkg/syslock/`: `syslock.go` (`Watcher{Poll() Event}`, the sleep check by clock gap), `darwin.go` (poll `CGSessionCopyCurrentDictionary` → `CGSSessionScreenIsLocked` every 2 s), `windows.go` (`OpenInputDesktop` fails while locked), `linux.go` (logind `Lock` and `PrepareForSleep` over the system D-Bus with godbus), `android.go` (no-op)
- [X] T081 [US5] Implement `internal/usecase/access/lock.go`: `Lock`, `KeepAlive`, `CheckIdle`, `Background`, `Foreground` (research R11)
- [X] T082 [US5] In `internal/ui/app.go`: the lock button, a 1 s ticker calling `CheckIdle`, key events calling `KeepAlive`, `Lifecycle().SetOnExitedForeground`/`SetOnEnteredForeground` calling `Background`/`Foreground`, `Lock(LockReasonQuit)` on quit, the scrim on lock, and the "unsaved changes were discarded" notice after the next unlock; wire syslock in `main.go`
- [X] T083 [US5] Update `docs/features/locking.md`, `docs/howitwork/auto-lock.md`, `docs/threat-model.md` (T36), `docs/glossary.md`, `docs/README.md`

---

## Phase 8: User Story 6, don't lose changes made on another device (Priority: P2)

**Goal**: notice before saving that the file changed on disk, and let the user choose.

**Independent test**: open the same vault in two app instances, save in one, then save in the
other, and see the second one ask.

- [X] T084 [P] [US6] Write `internal/domain/vault/repository/vault_repository/conflict_test.go`: `TestReplace_ChangedOnDiskBlocksSave` (T20), `SaveOver` writes their bytes to `.bak`, `SaveCopy` names `<name> (conflict YYYY-MM-DD HHMM).sandi` and adds a counter rather than overwrite, `Reload`, and `TestLeak_NoPlaintextInSiblings` (T02: `.bak`, conflict copies, a `.tmp` from a killed save)
- [X] T085 [P] [US6] Add to `internal/domain/vault/vault_test.go` and write `internal/usecase/safekeeping/conflict_test.go`: state Saving → Conflict on `VAULT_CHANGED_ON_DISK`; `ReloadTheirs` reports the dropped change; `KeepMine`; `SaveCopy` opens the copy and makes it the last vault; `ResolveConflict` refused outside Conflict
- [X] T086 [P] [US6] Write `tests/conflict_test.go`: Story 6 acceptance scenarios 1–4 with two app instances on one temp vault
- [X] T087 [US6] Implement `internal/domain/vault/repository/vault_repository/conflict.go`: `SaveOver`, `SaveCopy`, `Reload` (research R10)
- [X] T088 [US6] Implement `internal/domain/vault/conflict.go`: the pending change and its description, `ReloadTheirs`, `KeepMine`, `SaveCopy`, the Conflict state
- [X] T089 [US6] Implement `internal/usecase/safekeeping/conflict.go`: `ResolveConflict`; for "Save mine as a copy" also call `IPreference.SetLastVault` (add `preference` to safekeeping's domains in contracts/usecases.md)
- [X] T090 [US6] Implement `internal/ui/conflict.go`: the ConflictDialog over a scrim with three equal choices, opened when any save returns `VAULT_CHANGED_ON_DISK`, and the message for the dropped change
- [X] T091 [US6] Update `docs/features/conflicts.md`, `docs/howitwork/save.md` (the fingerprint check and the three choices), `docs/threat-model.md` (T02, T20), `docs/glossary.md`, `docs/README.md`

---

## Phase 9: User Story 7, adjust settings (Priority: P3)

**Goal**: change the auto-lock time, the clipboard time and the generator defaults; they travel
with the vault.

**Independent test**: set auto-lock to 1 minute and the clipboard to 10 seconds, open the vault
elsewhere, and see both apply.

- [X] T092 [P] [US7] Add to `internal/domain/vault/vault_test.go` and write `internal/usecase/setting/setting_test.go`: `UpdateSettings` accepts and rejects (`SETTINGS_OUT_OF_RANGE`) per data-model.md `Settings.AutoLock`, `Settings.ClipboardClear`, `Settings.Generator.Length`, `Settings.Generator.Upper`/`.Lower`/`.Digits`/`.Symbols`; a saved change takes effect at once
- [X] T093 [P] [US7] Write `tests/settings_test.go`: Story 7 acceptance scenarios 1–3
- [X] T094 [US7] Implement `internal/domain/vault/settings.go`: `Settings` and `UpdateSettings` with the data-model.md ranges above, saving through the repository
- [X] T095 [US7] Implement `internal/usecase/setting/`: `usecase.go` (struct, `New`, `IUsecase`) and `setting.go` (`Settings`, `UpdateSettings`)
- [X] T096 [US7] Implement `internal/ui/settings.go` (the fields and chips from design-system/project/screens.md, the allowed range on error) and wire `setting` in `main.go`
- [X] T097 [US7] Update `docs/features/settings.md`, `docs/glossary.md`, `docs/README.md`

---

## Phase 10: Android platform (FR-016, FR-026, FR-027, research R8, R12, R15)

**Purpose**: the same features on Android. Depends on Phase 2 and the spikes T011–T013; can run
alongside Phases 4–9.

- [X] T098 [P] Write `internal/pkg/filestore/journal_test.go`: the R8 journal against a fake document provider: a crash after each step recovers on open; the no-rename fallback leaves a good `.bak` (the journal logic lives in a file without a build tag so it can be tested on desktop)
- [X] T099 Implement `internal/pkg/saf/` (build tag `android`, cgo + JNI through `driver.RunNative`): `createDocument`, `renameDocument`, `deleteDocument`, child queries (research R8)
- [X] T100 Implement `internal/pkg/filestore/journal.go` and `android.go` (build tag `android`): the save journal, recovery on open, the no-rename fallback, as recorded by spike T011
- [X] T101 [P] Implement `internal/pkg/clipboard/android.go` (build tag `android`): `ClipData` with `IS_SENSITIVE` (FR-016), `clearPrimaryClip`, an unconditional clear at the timeout (plan.md Complexity Tracking), and the timer mechanism chosen by spike T012
- [X] T102 [P] Implement `internal/pkg/androidx/androidx.go` (build tag `android`): `SecureWindow()` sets `FLAG_SECURE` (FR-027), called from `internal/ui/app.go` at start on Android
- [X] T103 In `internal/ui/welcome.go` and `internal/ui/create.go`: on Android, pick the folder with the system folder picker (`ACTION_OPEN_DOCUMENT_TREE`, persisted permission) and type the file name; refuse a tree whose authority is not `com.android.externalstorage.documents` with the FR-002a message; show the location as a readable path (FR-003a: document id `primary:Documents/x.sandi` → "Internal storage › Documents › x.sandi", any other volume → "SD card › …") after create, on the unlock screen and in Settings
- [X] T104 Build with `make apk`; run `make apk-check` (no permissions, T38) and the Android walkthrough in quickstart.md §3; record the unlock time in research.md R4
- [X] T105 Update `docs/system/android.md` (SAF journal, clipboard behaviour, secure window, no permissions), `docs/howitwork/clipboard.md`, `docs/threat-model.md` (T38), `docs/README.md`

---

## Phase 11: Polish and cross-cutting checks

- [X] T106 [P] Write `tests/sideleak_test.go`: `TestSideLeak_Logs` (T30: a full UI session prints no fixture secret to logs or stderr) and `TestSideLeak_WindowTitle` (T37: only the file name)
- [X] T107 [P] Write `tests/memscan_linux_test.go`: `TestSideLeak_ProcessMemory` (T34: the child is a test helper that does not call `hardening.Apply`; no fixture password or note in its memory after unlock, after a reveal and after lock; no titles after lock)
- [X] T108 [P] Add `build/darwin/entitlements.plist` (no `get-task-allow`) and a macOS release signing step with `codesign --options runtime`; make `make mac-check` verify both (T72)
- [ ] T109 Run the no-network proof in quickstart.md §4 on macOS, Linux and Android (T42), and the desktop walkthrough in quickstart.md §2 on macOS and Linux.

  Windows verification for T109 is deferred as of 2027-01-01.

- [X] T110 Write the root `README.md`: what Sandi is, install, usage, and a link to `docs/README.md` (Principle XI)

---

## Phase 12: Documentation (`docs/`)

**Purpose**: one last pass so `docs/` describes the system exactly as built (CLAUDE.md). The docs
tasks at the end of each phase write the pages; this phase checks them all together against the
finished code.

- [ ] T111 [P] Check every page in `docs/features/` against the finished app: one page per feature (create vault, open vault, entries, search and copy, generator, locking, conflicts, settings), each with what it does, how to use it on desktop and Android, and its limits; fix any page that differs from the code
- [ ] T112 [P] Check every page in `docs/howitwork/` (encryption, sealing, unlock, save, clipboard, auto-lock) against the code; each names the package that does the work and links to the research item for the why
- [ ] T113 [P] Check `docs/system/` (architecture, build, conventions, android) and `docs/CONVENTIONS.md` against the code, `Makefile` and `.golangci.yml`
- [ ] T114 [P] Check `docs/vault-format.md` byte by byte against `cryptobox/header.go`, `vault_repository/codec.go` and `testdata/vault-v1.sandi`; `contracts/vault-format.md` only links there
- [ ] T115 Finish `docs/threat-model.md`: every scenario T01–T75 with its test name and whether it passes, the R21 limits, and "Not covered"
- [ ] T116 Finish `docs/glossary.md` (every term used in `docs/`) and `docs/README.md` (a link to every page; no page left unlinked)
- [ ] T117 Check `docs/` for secrets, real passwords, personal data and local paths (`grep -rnE '/Users/|/home/|C:\\Users' docs/`, and only `test-only-not-a-real-password` as a password); fix any hit

---

## Dependencies & execution order

### Phases

| Phase | Depends on | Blocks |
|---|---|---|
| 1 Setup | — | everything |
| Spikes T011–T013 | T001 | Phase 10 only |
| 2 Foundational | Phase 1 | every story |
| 3 US1 (P1, MVP) | Phase 2 | — |
| 4 US2 (P1) | Phase 2; reuses US1's Open and unlock screen | — |
| 5 US3 (P2) | US2 (`details.go`, `Reveal`) | — |
| 6 US4 (P2) | US1 (`form.go`) | — |
| 7 US5 (P2) | US1 | — |
| 8 US6 (P2) | US1 (`save.go` already returns `VAULT_CHANGED_ON_DISK`) | — |
| 9 US7 (P3) | US1 | — |
| 10 Android | Phase 2 and T011–T013 | T104 |
| 11 Polish | every phase above | — |
| 12 Documentation | Phase 11 | the feature's "done" |

### Inside each story

- Tests are written first and fail; then repository → domain → usecase → ui → `main.go` wiring.
- The docs task closes the story.
- Tasks that touch the same file run in order: `internal/domain/vault/vault.go` and `entry.go`
  are touched in US1, US2, US3; `internal/ui/app.go` in Phase 2, US5 and Phase 10.

### Parallel opportunities

- Phase 1: T002–T009 and the three spikes.
- Phase 2: T014, T015, T016, T018, T020, T022 are separate packages; T026 and T029, T030 too.
- After US1: US3 (after US2), US4, US5, US6 and US7 touch mostly different files and can be split
  between people; the shared files above are the merge points.
- Phase 10 runs alongside Phases 4–9 once the spikes are done.

## Parallel example: User Story 1

```text
# Tests first, together:
T034 internal/pkg/strength/strength_test.go
T035 internal/domain/vault/repository/vault_repository/create_save_test.go
T036 internal/domain/vault/repository/vault_repository/crash_test.go
T037 internal/domain/vault/vault_test.go
T038 internal/usecase/access/vault_access_test.go, internal/usecase/safekeeping/entry_test.go
T039 tests/create_test.go

# Then the screens, together, once T044 and T045 exist:
T046 internal/ui/welcome.go, internal/ui/create.go
T047 internal/ui/unlock.go
T048 internal/ui/list.go, internal/ui/form.go
```

## Implementation strategy

### MVP first (User Story 1 only)

1. Phase 1, then Phase 2.
2. Phase 3 (US1).
3. **Stop and check**: the US1 independent test passes on desktop; `make test test-crypto
   test-threats test-crash lint nonet` pass.

### Incremental delivery

1. Setup + Foundational: the crypto core, tested.
2. US1: create and save (MVP).
3. US2: open anywhere, search, copy. The daily use.
4. US3, US4, US5, US6 (P2) in any order, then US7 (P3).
5. Android (Phase 10), then Polish (Phase 11) and the full quickstart.
6. Documentation (Phase 12): the final `docs/` pass, then the feature is done.

## Notes

- Commit after each task or logical group: `feat: 001 <what>` (constitution conventions).
- Use only fake entries and `test-only-not-a-real-password` in tests and fixtures.
- A task that changes a contract (T019, T021, T024, T089) updates `contracts/usecases.md` in the
  same change.
