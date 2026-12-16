# Implementation Plan: Rebrand OnePass to Sandi, and Relicense under GPL-3.0

**Branch**: `feat/rebrand-sandi` | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/002-rebrand-sandi/spec.md`

## Summary

Rename the product to Sandi everywhere, in one change, with no trace of the old name left in
the code, and publish it under GPL-3.0-or-later.

- **Code**: module path `github.com/herryg91/sandi`; app ID `io.github.herryg91.sandi`; every
  identifier, string, comment, test, build file and config renamed per
  [contracts/naming.md](contracts/naming.md).
- **Vault file**: the 8-byte signature becomes `SANDI\0\0\0`; format version stays 1 (never
  released). Any other signature is refused as `VAULT_NOT_SANDI`. New vaults default to
  `.sandi`; conflict copies keep the original's extension. Crypto is untouched.
- **License**: `LICENSE` becomes the GPL-3.0 text; `NOTICE` states GPL-3.0-or-later and adds a
  section 7 permission for the embedded OFL and Bitstream Vera fonts; a generated
  `THIRD_PARTY_NOTICES.txt` carries every linked module's notice; CI checks licenses against an
  allow-list.
- **Docs**: every `docs/` page, README, CLAUDE.md and the design system say Sandi; a new
  `docs/system/licensing.md` explains the license files.

**Visuals** (Constitution X):

| What | File |
|---|---|
| Vault file format with the Sandi signature, and what 002 changed | [diagrams/vault-format.html](diagrams/vault-format.html) |
| Every name, old → new | [contracts/naming.md](contracts/naming.md) |
| License files and what each holds | [contracts/license-files.md](contracts/license-files.md) |

The layer architecture and every crypto and file flow are unchanged, so 001's
[architecture](../001-vault-basics/diagrams/architecture.html) and sequence diagrams still hold;
only the names in them are old.

## Technical Context

**Language/Version**: Go 1.26.5 (unchanged)

**Primary Dependencies**: Fyne v2.8.4, `golang.org/x/crypto` (unchanged; no dependency added).
Tooling only: `go-licenses` pinned to an exact version in CI (R9).

**Storage**: One vault file; Fyne device preferences under the new app ID.

**Testing**: `go test` (unit, Fyne headless UI tests, crash loop, fixtures), `make nonet`,
`golangci-lint` with depguard, `make notices-check` (new).

**Target Platform**: macOS, Windows, Linux desktop; Android.

**Project Type**: desktop and mobile app, one Go codebase.

**Performance Goals**: none new; unlock time unchanged (SC-004).

**Constraints**: zero matches of the old name in the code (FR-012); no change to crypto or any
other header field (FR-009); no network (Principle I).

**Scale/Scope**: about 120 files renamed, 1 byte-level format change, 3 license files, 1 new
generator script, every `docs/` page.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | Before research | After design | How the design meets it |
|---|---|---|---|---|
| I | Offline-only (NN) | ✅ | ✅ | No new runtime code path; `scripts/nonet` allow-list keeps the same edges under the new module path; `scripts/notices` is a build tool, not linked into the app |
| II | One portable file | ✅ | ✅ | Still one file plus `.bak`; recognised by the Sandi signature, default `.sandi` (R1, R3) |
| III | Zero-knowledge (NN) | ✅ | ✅ | Only the signature bytes change; header stays the AAD, so an edited signature fails authentication |
| IV | Proven crypto (NN) | ✅ | ✅ | No algorithm or parameter changes (FR-009) |
| V | Integrity & durability | ✅ | ✅ | Opens every *released* format (none were released); format doc and fixture updated in the same change, per the never-released-format rule (R1) |
| VI | Secret hygiene | ✅ | ✅ | Unchanged |
| VII | Tested security | ✅ | ✅ | Fixture regenerated as `vault-v1.sandi`; signature table tests updated; all existing tests kept (quickstart Q2, Q3) |
| VIII | Clean architecture | ✅ | ✅ | No layer or package moves; depguard rules renamed only |
| IX | Purposeful functions | ✅ | ✅ | Conflict copy uses `filepath.Ext` inline; no new wrappers |
| X | Visual-first | ✅ | ⚠️ one deviation | Plan: vault-format diagram (before/after in its cards) and contract tables. **Deviation:** the spec has no requirements page, user-flow diagrams or screen mockups (Complexity Tracking) |
| XI | Open-source ready | ✅ | ✅ | GPL-3.0-or-later in `LICENSE`, `NOTICE`, README; every linked module and asset checked (R6); section 7 font permission (R7); generated third-party notices (R8); no personal names (R11) |
| Stack | Go + Fyne + x/crypto | ✅ | ✅ | Unchanged. Distribution: direct download, Google Play, F-Droid |

**Gate result**: PASS, with one recorded deviation outside the NN principles (X).

## Project Structure

### Documentation (this feature)

```text
specs/002-rebrand-sandi/
├── spec.md
├── plan.md                  # this file
├── research.md              # R1–R12
├── data-model.md            # header signature, file naming, app identity
├── quickstart.md            # Q1–Q6 validation
├── contracts/
│   ├── naming.md            # every name, old → new
│   └── license-files.md     # LICENSE, NOTICE, THIRD_PARTY_NOTICES.txt
├── diagrams/
│   ├── vault-format.html
│   └── src/vault-format.json
├── checklists/requirements.md
└── tasks.md                 # /speckit-tasks
```

### Source Code (repository root)

What changes, by area. No file moves between packages.

| Area | Files | Change |
|---|---|---|
| Module | `go.mod`, every `*.go` import, `.golangci.yml`, `scripts/nonet/main.go` | module path (R4) |
| Vault format | `internal/pkg/cryptobox/header.go`, `header_test.go`, `fuzz_test.go` | signature bytes, error name; fuzz seed uses the new signature (R1, R2) |
| Errors | `internal/pkg/apperror/apperror.go` | `VaultNotSandi` / `VAULT_NOT_SANDI`; three messages say Sandi |
| File naming | `internal/ui/create.go`, `internal/domain/vault/repository/vault_repository/conflict.go` | `.sandi` default; conflict copy keeps the original extension (R3) |
| Screens | `internal/ui/app.go`, `welcome.go`, `unlock.go`, `list.go`, `create.go`, `theme.go` | titles, wordmark, theme names |
| Platform | `main.go`, `internal/pkg/syslock/darwin.go`, `internal/pkg/hardening/*.go`, `internal/pkg/clipboard/*.go` | app ID, cgo function, comments |
| Tests | every test naming vault files or the env vars; `testdata/vault-v1.onepass` → `testdata/vault-v1.sandi` | rename; regenerate the fixture with `-update` (R1) |
| Build | `Makefile`, `FyneApp.toml`, `AndroidManifest.xml`, `build/darwin/entitlements.plist`, `.gitignore`, `.github/workflows/ci.yml` | artifact names, app ID, license check (R5, R9); new `notices` and `notices-check` targets |
| License | `LICENSE`, `NOTICE`, new `THIRD_PARTY_NOTICES.txt`, new `scripts/notices/main.go` | R6–R11 |
| README | `README.md` | Done ahead of the code: Sandi name, pitch, comparison and features (FR-020), how it works, how it keeps passwords safe, covered and not covered (FR-019), disclaimer (FR-021); build output `./sandi` becomes true with step 2 |
| Community | `SECURITY.md`, `CONTRIBUTING.md` | Done ahead of the code (FR-022). Enable GitHub private vulnerability reporting when the repository goes public |
| Docs | CLAUDE.md, every `docs/` page, new `docs/system/licensing.md`, `docs/README.md` index, `docs/glossary.md` | Sandi name, signature, license; `licensing.md` carries the license reasoning without mentioning the old name |
| Design system | `design-system/project/**` | name, samples, `op-` → `sd-` (R12) |
| Spec 001 | every file in `specs/001-vault-basics/`, diagrams rendered again | rewritten to Sandi, Sandi signature, `.sandi`; Artifact link removed (R12) |

**Structure Decision**: Existing layout from 001 (`main.go`, `internal/{ui,usecase,domain,pkg}`,
`tests/`, `scripts/`), unchanged.

### Work order

The rename must land in one commit series on this branch; each step leaves the build green.

1. **Module path** (mechanical) → `go build ./... && make test`.
2. **Identifiers, strings, comments, env vars, theme names, app ID, build files** → tests, lint,
   `make nonet`.
3. **Vault signature + error code + file naming**, test-first: update the header and conflict
   tests to expect the Sandi signature and extension, see them fail, change the code, regenerate
   the fixture, see them pass.
4. **License files**: `LICENSE`, `NOTICE`, `scripts/notices`, `THIRD_PARTY_NOTICES.txt`, CI
   allow-list.
5. **Docs, CLAUDE.md, design system, spec 001 rewrite and diagram renders**.
6. **Quickstart Q1–Q6**, including the packaged apps.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Principle X: the spec has no requirements Artifact page, user-flow diagrams or screen mockups | The only visible screen change is the product name in titles and the welcome wordmark; every layout and flow is the 001 one, whose mockups and flows stay valid | Redrawing 001's flows and mockups with only the name swapped adds review effort and no information; the naming contract lists every text that changes |

## Going public (at launch, not in this feature)

Decided now (FR-023), done when the code is ready to publish:

1. Rename this private repository (for example to `sandi-private`); it keeps its full history and
   spec 002.
2. Create a new public repository `herryg91/sandi` and push one commit: a snapshot of the
   finished code without `specs/002-rebrand-sandi/`.
3. Run quickstart Q1 on the public repository; enable private vulnerability reporting.

A squash in this same repository is not enough: the closed pull request #2 and its commits stay
visible on GitHub, and only GitHub support can delete them.

## Risks

| Risk | Check |
|---|---|
| Android `lib_name` and the built native library name disagree after the rename, and the app crashes at launch | Quickstart Q6 on a device or emulator |
| A leftover old name in a generated or binary file (fixture, icon metadata, design export) | Quickstart Q1 searches binary files too (`git grep -a`) and file names (`git ls-files`) |
| `go-licenses` names a license differently from the allow-list spelling | Run the pinned version locally before pushing; record its output in `docs/system/licensing.md` |
| A contributor's local checkout keeps the old module in the Go build cache | `go clean -cache` is not needed for correctness; mention in the PR description |
