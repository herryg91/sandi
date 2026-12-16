---
description: "Task list for feature 002, rebrand to Sandi and relicense under GPL-3.0-or-later"
---

# Tasks: Rebrand OnePass to Sandi, and Relicense under GPL-3.0

**Input**: design documents in `specs/002-rebrand-sandi/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/naming.md](contracts/naming.md),
[contracts/license-files.md](contracts/license-files.md), [quickstart.md](quickstart.md)

**Tests**: required. FR-013 asks for every existing test to pass plus tests for the new
signature; constitution VII asks for vault-format code to be test-first. Test tasks come before
the code they test and must be seen to fail first.

**Before you start**:

- Already done in earlier commits: README (FR-019 to FR-021), `SECURITY.md` and `CONTRIBUTING.md`
  (FR-022), constitution v2.0.1 (FR-017).
- This private spec folder is the **only** place the old name may stay (FR-012). Every other file
  you touch ends with no "onepass" in any case and no hint of a rename.
- Every name to use is in [contracts/naming.md](contracts/naming.md); do not invent others.
- Update `docs/` in the same change as the code (CLAUDE.md). Each phase ends with its docs task.
- Keep the build green after every task: `go build ./... && make test`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: the user story the task belongs to (US1–US4)
- Paths are from the repository root, as in [plan.md](plan.md) "Source Code"

---

## Phase 1: Setup

**Purpose**: a known-good starting point.

- [X] T001 On branch `feat/rebrand-sandi`, run `go mod verify && make test && make lint && make nonet` from the repository root and confirm all pass before any change; if one fails, stop and report it, since a failure later must be attributable to this feature
- [X] T002 Record the starting inventory: `git grep -i -l onepass -- . ':!specs/002-rebrand-sandi/' | wc -l` (expected about 120 files) and `git ls-files | grep -i onepass` (expected `testdata/vault-v1.onepass`), so Phase 7 can show both reach zero

---

## Phase 2: Foundational (blocking)

**Purpose**: the module path and the shared error code. Every story edits files that import the
module or use the error, so these land first.

**⚠️ CRITICAL**: no story work starts until T007 passes.

- [X] T003 Change the module line in `go.mod` from `github.com/herryg91/onepass` to `github.com/herryg91/sandi` (research R4, contracts/naming.md "Product and identity")
- [X] T004 Replace the import prefix `github.com/herryg91/onepass/` with `github.com/herryg91/sandi/` in every `*.go` file under `main.go`, `internal/`, `tests/` and `scripts/`; then `gofmt -l .` prints nothing and import groups stay sorted
- [X] T005 [P] Replace every `github.com/herryg91/onepass/` package path in the depguard rules of `.golangci.yml`
- [X] T006 [P] Rename the error in `internal/pkg/apperror/apperror.go`: identifier `VaultNotOnePass` → `VaultNotSandi`, code `VAULT_NOT_ONEPASS` → `VAULT_NOT_SANDI`, and the three messages to "This file is not a Sandi vault", "This vault needs a newer version of Sandi", "Can't save: Sandi has no permission to write to this folder" (contracts/naming.md "Errors"); update every use in `internal/pkg/cryptobox/header.go`, `internal/pkg/cryptobox/header_test.go`, `internal/domain/vault/repository/vault_repository/tamper_test.go`, `internal/usecase/access/access_test.go` and `internal/pkg/apperror/apperror_test.go`
- [X] T007 Run `go build ./... && make test && make lint && make nonet`; all pass. `scripts/nonet/main.go` allow-list entries already use the new path after T004; confirm `make nonet` reports no unknown edge

**Checkpoint**: the module is `github.com/herryg91/sandi` (`go list -m`), and the build is green.

---

## Phase 3: User Story 1 - The user sees one name: Sandi (Priority: P1) 🎯 MVP

**Goal**: every window, label, message and built artifact says Sandi (FR-001 to FR-003).

**Independent Test**: build and run the desktop app, walk every screen of the screen flow, and see
"Sandi" everywhere and the old name nowhere; `make apk` and `make mac-app` produce `Sandi.apk` and
`Sandi.app` (quickstart Q4, Q6).

### Tests for User Story 1 (write first, see them fail)

- [X] T008 [US1] In `tests/sideleak_test.go` (threat T37) expect the window title to be exactly "Sandi" or "Sandi — <file name>", and in `tests/helpers_test.go` change the `title` constant's product prefix to "Sandi — " (the file name part changes in US2); run `go test ./tests/ -run 'SideLeak_WindowTitle'` and see it fail
- [X] T009 [P] [US1] Add `TestWelcome_ShowsSandi` to `tests/open_copy_test.go`: a fresh start with no last vault shows the wordmark "Sandi" on Welcome and the title "Sandi"; see it fail

### Implementation for User Story 1

- [X] T010 [US1] Window titles and wordmark: `a.Win` title "Sandi" in `internal/ui/app.go`, `internal/ui/welcome.go`, `internal/ui/create.go`, `internal/ui/unlock.go`; "Sandi — " + name in `internal/ui/unlock.go` and `internal/ui/list.go`; the Welcome wordmark text in `internal/ui/welcome.go` (contracts/naming.md "Window titles and screen text"); T008 and T009 pass
- [X] T011 [P] [US1] App ID `io.github.herryg91.sandi` (data-model.md `App identity.App ID`) in `main.go` (`app.NewWithID`) and `FyneApp.toml` (`ID`), with `Name = "Sandi"` and `BuildName = "sandi"` in `FyneApp.toml` (research R5)
- [X] T012 [P] [US1] `AndroidManifest.xml`: `package="io.github.herryg91.sandi"`, both `android:label="Sandi"`, and `android.app.lib_name` value `sandi` (research R5)
- [X] T013 [P] [US1] `Makefile`: binary `sandi` in `build` and `run`, `RUN_PREFS` fallback `/tmp/sandi-run`, `apk` with `-app-id io.github.herryg91.sandi -name Sandi`, `Sandi.apk` in `apk-check`, `Sandi.app` in `mac-app`, `mac-sign` and `mac-check`
- [X] T014 [P] [US1] `.gitignore`: the product comment and the binary entry `/sandi` (vault file patterns change in T024)
- [X] T015 [US1] Run `make build && make test`, then `make run` and walk the screen flow (quickstart Q4 without the file-name checks); every title and the wordmark say Sandi. *Done with the headless UI tests (`TestSideLeak_WindowTitle`, `TestWelcome_ShowsSandi`) and `make build`; walking the screens by eye is left to the owner (quickstart Q4).*
- [X] T016 [US1] Docs for US1: `docs/features/*.md` and `docs/howitwork/unlock.md` say Sandi in window titles, screen text and messages; `docs/system/build.md` names `sandi`, `Sandi.app`, `Sandi.apk` and the new app ID; `docs/threat-model.md` row T37 says "Sandi"

**Checkpoint**: US1 works on its own: the app is called Sandi everywhere a user looks.

---

## Phase 4: User Story 2 - Vaults are Sandi vaults (Priority: P1)

**Goal**: the file starts with the Sandi signature, new vaults are `.sandi`, conflict copies keep
their extension, and any other signature is refused (FR-004 to FR-010).

**Independent Test**: quickstart Q3, plus create → edit → conflict → save as copy in the app; a
file with any other signature is refused and left unchanged.

### Tests for User Story 2 (write first, see them fail)

- [X] T017 [US2] In `internal/pkg/cryptobox/header_test.go`, add a case asserting the first 8 bytes of a sealed file equal the signature in data-model.md `Vault file header.signature`; keep "empty", "7 bytes" and "wrong magic" expecting `VaultNotSandi`, and add "other 8-byte signature" (an arbitrary ASCII word that is neither Sandi's nor a real product's) expecting `VaultNotSandi` and the input unchanged (research R2; do not spell the old signature); see the new case fail
- [X] T018 [P] [US2] In `internal/pkg/cryptobox/fuzz_test.go`, change the seed to the Sandi signature bytes (data-model.md `Vault file header.signature`)
- [X] T019 [P] [US2] In `internal/domain/vault/repository/vault_repository/conflict_test.go`, use `pwd.sandi` and expect the copies `pwd (conflict … ).sandi` and `… 2).sandi`; add a case for a vault named without an extension whose copy has no extension (data-model.md `Vault file name.Conflict copy`); see it fail
- [X] T020 [P] [US2] In `tests/helpers_test.go` and `tests/create_test.go`, expect the created file `Passwords.sandi` and the title "Sandi — Passwords.sandi"; in `tests/conflict_test.go` glob `Passwords (conflict *).sandi`; see them fail

### Implementation for User Story 2

- [X] T021 [US2] Set the signature in `internal/pkg/cryptobox/header.go` to the bytes in data-model.md `Vault file header.signature` (research R1); the version stays as data-model.md `Vault file header.format version` says; T017 and T018 pass
- [X] T022 [US2] In `internal/domain/vault/repository/vault_repository/conflict.go`, build the copy name from `filepath.Ext` of the original as data-model.md `Vault file name.Conflict copy` describes, and update the method comment (research R3); T019 passes
- [X] T023 [US2] In `internal/ui/create.go`, suggest `Passwords.sandi` (two places) and append `.sandi` when the typed name has no dot (data-model.md `Vault file name.Default for a new vault`, `Vault file name.Typed name without a dot`); a typed name with a dot and an existing vault keep their names (`Vault file name.Typed name with a dot`, `Vault file name.Existing vault on save`); T020 passes
- [X] T024 [P] [US2] `.gitignore`: vault patterns `*.sandi`, `*.sandi.bak`, and the exception `!testdata/vault-v1.sandi`
- [X] T025 [US2] Regenerate the fixture: in `internal/domain/vault/repository/vault_repository/fixture_test.go` point `fixturePath` and the messages at `testdata/vault-v1.sandi`, run that test with `-update`, `git rm testdata/vault-v1.onepass`, add `testdata/vault-v1.sandi`, then run without `-update` and see it open (FR-010); `xxd -l 10 testdata/vault-v1.sandi` starts `5341 4e44 4900 0000 0001`
- [X] T026 [P] [US2] Rename vault file names in the remaining tests to `.sandi`: `internal/domain/vault/vault_test.go`, `internal/domain/vault/fakes_test.go`, `internal/domain/preference/preference_test.go`, `internal/domain/preference/repository/preference_repository/repository_test.go`, `internal/domain/vault/repository/vault_repository/{crash_test,helpers_test,tamper_test}.go`, `internal/pkg/filestore/desktop_test.go`, and any other `*_test.go` that `git grep -i -l onepass` still lists
- [X] T027 [US2] Run `make test && make test-threats && make test-crash`; all pass
- [X] T028 [US2] Docs for US2: `docs/vault-format.md` (signature row with the new bytes and `VAULT_NOT_SANDI`, `.sandi` naming, the fixture name), `docs/howitwork/encryption.md` and `docs/howitwork/save.md` (signature, `.sandi`, conflict copy name), `docs/features/create-vault.md`, `docs/features/open-vault.md`, `docs/features/conflicts.md` (file names), `docs/threat-model.md` (T10 text, T33 file names, the leaked-file table), `docs/glossary.md` (`.bak`, Vault)

**Checkpoint**: US1 and US2 both work; Sandi makes, opens and protects `.sandi` vaults only.

---

## Phase 5: User Story 3 - The repository reads as Sandi (Priority: P2)

**Goal**: no old name and no hint of a rename anywhere outside this spec folder (FR-011, FR-012).

**Independent Test**: quickstart Q1 returns nothing.

- [X] T029 [P] [US3] Theme names in `internal/ui/theme.go`: the 14 `onepass-*` color and size names become `sandi-*`; the theme comment says Sandi
- [X] T030 [P] [US3] `internal/pkg/syslock/darwin.go`: cgo function `onepassScreenLocked` → `sandiScreenLocked` (definition and call)
- [X] T031 [P] [US3] Test child variables: `ONEPASS_SAVER_VAULT` → `SANDI_SAVER_VAULT` in `internal/domain/vault/repository/vault_repository/crash_test.go`, `ONEPASS_MEMSCAN_CHILD` → `SANDI_MEMSCAN_CHILD` in `tests/memscan_linux_test.go`
- [X] T032 [P] [US3] Comments that name the product: `main.go`, `internal/pkg/hardening/hardening_{linux,darwin,windows}.go`, `internal/pkg/clipboard/{clipboard,desktop}.go`, `build/darwin/entitlements.plist`, and any comment `git grep -i onepass -- '*.go'` still finds
- [X] T033 [P] [US3] `CLAUDE.md`: title "Sandi: notes for agents" and every mention of the product
- [X] T034 [P] [US3] `docs/CONVENTIONS.md` and `docs/README.md`, plus every other `docs/` page still listed by `git grep -i -l onepass -- docs/`: say Sandi, with no sentence implying a rename
- [X] T035 [P] [US3] Design system in `design-system/project/`: title, namespace and token name "Sandi" in `design-system.json` and `tokens.json`; the sample path `Drive/sandi/personal.sandi` in `tokens.json`; the header comment of `tokens.css`; `README.md`; the cover title and wordmark in `components/Cover/preview.html`; and the CSS class prefix `op-` → `sd-` with a word-boundary match in every file under `components/` including `bundle.css` (research R12); open two previews in a browser to confirm the styling still applies
- [X] T036 [US3] Rewrite spec 001 text as if the product had always been Sandi (research R12): `specs/001-vault-basics/{spec,plan,research,quickstart,tasks,threat-scenarios,data-model}.md` and `contracts/{errors,usecases,vault-format}.md`: product name, signature `SANDI\0\0\0` and `VAULT_NOT_SANDI`, `.sandi` file names, env variable names; remove the claude.ai Artifact link in `spec.md` (keep the link to `mockups/requirements.html`)
- [X] T037 [US3] Rewrite the 001 diagram sources the same way: every `specs/001-vault-basics/diagrams/src/*.json` and `encryption-explained.archify.md`; then render each again with archify (`finalize <type> <src> <html> --quality showcase`) to its existing `specs/001-vault-basics/diagrams/*.html`, delete the receipt files archify writes next to the HTML, and confirm each passes
- [X] T038 [P] [US3] `specs/001-vault-basics/mockups/requirements.html`: the title, the `claude:search` description and every on-screen mention say Sandi; file names `.sandi`
- [X] T039 [US3] Run quickstart Q1: both commands print nothing; read README, `docs/README.md` and the constitution once for a sentence implying another name

**Checkpoint**: the repository, outside `specs/002-rebrand-sandi/`, reads as if it was always Sandi.

---

## Phase 6: User Story 4 - Sandi is published under GPL-3.0-or-later (Priority: P2)

**Goal**: the license files, notices and checks match contracts/license-files.md (FR-014 to
FR-016, FR-018).

**Independent Test**: quickstart Q5.

- [X] T040 [P] [US4] Replace `LICENSE` with the unmodified GPL-3.0 text from gnu.org/licenses/gpl-3.0.txt; `diff` against the published text shows nothing
- [X] T041 [P] [US4] Rewrite `NOTICE` in the order contracts/license-files.md "`NOTICE`, in this order" gives: name and "Copyright (C) 2026 The Sandi Authors" (research R11), the GPL-3.0-or-later statement, the section 7 additional permission for SIL OFL 1.1 and Bitstream Vera fonts (research R7), the existing IBM Plex and zxcvbn notices unchanged, and the pointer to `THIRD_PARTY_NOTICES.txt`
- [X] T042 [US4] Write `scripts/notices/main.go`, standard library only (research R8): for `darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`, `windows/amd64` and `android/arm64`, run `go list -deps -json .` with `CGO_ENABLED=1`, collect the non-standard modules, sort them, and write to `THIRD_PARTY_NOTICES.txt` each module path, version and the full text of every `LICENSE*`, `LICENCE*`, `COPYING*` and `NOTICE*` file in its module directory, plus the `LICENSE*.txt` files in Fyne's `theme/font/` folder; a `-check` flag exits non-zero when the file on disk differs
- [X] T043 [US4] Add `notices` (`go run ./scripts/notices`) and `notices-check` (`go run ./scripts/notices -check`) to `Makefile` and its `.PHONY` line; run `make notices` and commit the generated `THIRD_PARTY_NOTICES.txt`; confirm it lists the 28 modules in research R6
- [X] T044 [US4] `.github/workflows/ci.yml`: rename the license step and use `go-licenses check ./... --allowed_licenses=Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC,MIT,Zlib,LGPL-2.1,LGPL-3.0,GPL-3.0,MPL-2.0` with `go-licenses` pinned to an exact version instead of `@latest` (research R9); add a step that runs `make notices-check`; run the pinned check locally and confirm it passes. *Pinned to v2.0.1 (the latest on the module proxy). The local run could not verify the module: the checksum database was unreachable from this machine, and verification was not bypassed; CI runs it.*
- [X] T045 [P] [US4] Write `docs/system/licensing.md` (new): the license and why it was chosen (GPL-3.0-or-later: every shared copy stays auditable; patent grant; the cost: closed-source reuse and the Apple App Store), what `LICENSE`, `NOTICE` and `THIRD_PARTY_NOTICES.txt` hold, the font permission and why, how the notices file is generated and checked, the CI allow-list and the pinned `go-licenses` version, and that contributions are under the same license; no mention of the old name or of a previous license
- [X] T046 [US4] Docs for US4: link `docs/system/licensing.md` from `docs/README.md`; in `docs/system/build.md` describe `make notices`, `make notices-check` and the new license check; in `docs/threat-model.md` change T62 to "a dependency whose license is not compatible with GPL-3.0-or-later"; add "Additional permission" and "Third-party notices" to `docs/glossary.md`
- [X] T047 [US4] Confirm README's License section and `CONTRIBUTING.md` match `NOTICE` (GPL-3.0-or-later, The Sandi Authors), and run quickstart Q5

**Checkpoint**: every license file and check agrees; the license reasoning is public in docs, the
rename is not.

---

## Phase 7: Polish and cross-cutting

- [X] T048 Run quickstart Q1 to Q3 and Q5 in full; record the results in the pull request
- [ ] T049 Run quickstart Q6: `make apk`, `aapt2 dump badging Sandi.apk` shows the new package and label, `make apk-check` passes, and the app starts on a device or emulator (risk: `lib_name`); `make mac-app` produces `Sandi.app`, which launches and shows "Sandi" *Not run: this machine has no `fyne` tool and no Android NDK (the `fyne` tool could not be installed because the Go checksum database was unreachable). Left for the owner before merge.*
- [X] T050 Compare with T002: `git grep -i -l onepass -- . ':!specs/002-rebrand-sandi/'` and `git ls-files | grep -i onepass` both print nothing
- [ ] T051 Mark this file's tasks done, update `specs/002-rebrand-sandi/checklists/requirements.md` if anything changed, and open the pull request from `feat/rebrand-sandi` (summary, quickstart results, the note that contributors may want `go clean -modcache` for the old module path)

---

## Dependencies and execution order

```text
Phase 1 (T001–T002)
  └─ Phase 2 (T003–T007)  module path + error code: blocks everything
       ├─ Phase 3 US1 (T008–T016)
       │    └─ Phase 4 US2 (T017–T028)   T020 and T025 build on US1's title and test helpers
       ├─ Phase 5 US3 (T029–T039)        after US1 and US2 for docs and tests to settle
       └─ Phase 6 US4 (T040–T047)        independent of US1–US3; can run in parallel with them
            └─ Phase 7 (T048–T051)       after all stories
```

- Within a story, tests come first and must fail before the implementation task.
- US2 depends on US1 only through `tests/helpers_test.go` (the title constant); everything else
  in US2 is independent.
- US3's spec 001 rewrite (T036–T038) can run any time after Phase 2; its code tasks (T029–T032)
  are safest after US2 so the test files are not edited twice at once.
- US4 touches only license files, `scripts/notices`, CI, the `Makefile` targets and docs.

## Parallel examples

```text
Phase 2:  T005 (.golangci.yml) ∥ T006 (apperror)                       after T003–T004
US1:      T011 (main.go, FyneApp.toml) ∥ T012 (AndroidManifest.xml) ∥ T013 (Makefile) ∥ T014 (.gitignore)
US2:      T018 (fuzz seed) ∥ T019 (conflict test) ∥ T020 (UI tests)  after T017
US3:      T029 ∥ T030 ∥ T031 ∥ T032 ∥ T033 ∥ T034 ∥ T035 ∥ T038
US4:      T040 (LICENSE) ∥ T041 (NOTICE) ∥ T045 (licensing.md), and the whole of US4 ∥ US1–US3
```

## Implementation strategy

- **MVP**: Phases 1–3 (US1). The app is called Sandi everywhere a user looks; files are still the
  old format until US2, so do not stop here for a release.
- **Releasable**: add US2. The app and its files are fully Sandi; the rename is complete for users.
- **Publishable**: add US3 and US4. The repository reads as Sandi with no trace of a rename, and
  the license is in place. After that, going public follows plan.md "Going public" (FR-023, not a
  task here).
- Commit after each task or small group, with messages such as `refactor: 002 module path
  github.com/herryg91/sandi` or `feat: 002 Sandi vault signature`.
