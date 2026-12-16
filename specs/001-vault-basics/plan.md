# Implementation Plan: Vault Basics (MVP)

**Branch**: `feat/vault-basics` | **Date**: 2026-12-15 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-vault-basics/spec.md`

## Summary

Sandi MVP: one master password unlocks one encrypted vault file that the user keeps anywhere.
It is one Go + Fyne codebase for macOS, Windows, Linux and Android.

- **Encryption**: the file is an 80-byte plaintext header plus an XChaCha20-Poly1305 ciphertext.
  Its key comes from Argon2id (64 MiB, t=3, p=4). The header is the AAD, and the salt and nonce
  are new on every save.
- **Saving**: the file is saved atomically, with a `.bak`. A change made on another device is
  caught by the SHA-256 of the file bytes before every save.
- **In memory while unlocked**: passwords, notes and the master password are **sealed again**
  under a random session key. Reveal and Copy open one field at a time.
- **Architecture**: `ui → usecase → domain → repository` (the repository is the encrypted file),
  with infrastructure in `internal/pkg`.
- **Networking**: Fyne brings networking packages into the build. They are neutralised and
  fenced in, and Android ships with no permissions at all.

**Visuals** (Constitution X):

| What | File |
|---|---|
| Threat scenarios and their tests: leaked, tampered, replaced file, side leaks | [threat-scenarios.md](threat-scenarios.md) |
| How encryption works, in plain language (save, unlock, sealed memory, reveal) | [diagrams/encryption-explained.html](diagrams/encryption-explained.html) |
| Layer architecture: packages, interfaces, what may import what | [diagrams/architecture.html](diagrams/architecture.html) |
| Create a vault | [diagrams/seq-create.html](diagrams/seq-create.html) |
| Unlock and the in-memory sealing (R6) | [diagrams/seq-unlock.html](diagrams/seq-unlock.html) |
| Save: change check, KDF, atomic write, backup | [diagrams/seq-save.html](diagrams/seq-save.html) |
| Changed on another device: the three choices | [diagrams/seq-conflict.html](diagrams/seq-conflict.html) |
| Reveal and copy one secret | [diagrams/seq-reveal-copy.html](diagrams/seq-reveal-copy.html) |
| Vault file format v1 | [diagrams/vault-format.html](diagrams/vault-format.html) · [contracts/vault-format.md](contracts/vault-format.md) |

There is no "before" view: this is the first code in the repository.

## Technical Context

**Language/Version**: Go 1.26 (`toolchain go1.26.5`), one release behind the latest (research R1)

**Primary Dependencies**:

| Module | Version | Why | Network? | License |
|---|---|---|---|---|
| `fyne.io/fyne/v2` | v2.8.4 | the UI on desktop and Android (constitution) | has `net/http` code, neutralised (R3) | BSD-3 |
| `golang.org/x/crypto` | v0.61.0 | `argon2`, `chacha20poly1305` (constitution) | no | BSD-3 |
| `golang.org/x/sys` | (pinned by `go.sum`) | `RLIMIT_CORE`, `prctl`, `mlock`/`VirtualLock`, the Windows process DACL (R21), Windows `OpenInputDesktop` | no | BSD-3 |
| `github.com/godbus/dbus/v5` | (already pulled in by Fyne) | Linux screen-lock signal (R11) | local Unix socket only | BSD-2 |
| `fyne.io/tools/cmd/fyne` | v1.7.5 | packaging (build tool, not linked) | — | BSD-3 |

Every one is pinned in `go.mod`/`go.sum`. There are no others.

**Storage**: one encrypted vault file per vault, plus `<name>.bak`. Fyne `Preferences` holds the
last vault's location only (R16). No database.

**Testing**:

- `go test`: table-driven unit tests with fakes.
- Repository tests in `t.TempDir()`.
- Fyne headless UI tests.
- Known-answer, tamper, fixture and fuzz tests.
- A crash-loop test for interrupted saves (R17).

**Target Platform**: macOS 12+, Windows 10+, Linux (X11/Wayland, glibc), Android 10+ (API 29).

**Project Type**: a desktop and mobile app from one Go module.

**Performance Goals**:

| Goal | Target | Measured by |
|---|---|---|
| Unlock, laptop | 0.2–1 s | `BenchmarkUnlock` |
| Unlock, phone | ≤ 2 s | an Android timing build (R4) |
| Search, 1,000 entries | < 100 ms | `BenchmarkSearch1000` |
| Save | ≤ 2 s, because each save runs the KDF again (R5) | — |

**Constraints**:

- Zero network.
- Secrets held as `[]byte`, sealed in memory.
- The idle and background lock rules from the spec.
- File ≤ 64 MiB; 10,000 entries at most.

**Scale/Scope**: one user, one vault open at a time, 1,000 or more entries, 7 screens
(design-system `screens.md`).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | Before research | After design | How the design meets it |
|---|---|---|---|---|
| I | Offline-only (NN) | ✅ | ✅ with documented exception | Fyne's networking packages are on a documented allow-list; `netguard` makes every HTTP call fail; `forbidigo` bans the network APIs; `make nonet` checks import edges; Android has no permissions (R3, R15) |
| II | One portable file | ✅ | ✅ | vault + `.bak` only; the preference holds a location only; SAF folder access (R8, R16) |
| III | Zero-knowledge (NN) | ✅ | ✅ | the whole payload is encrypted; header = AAD; one error for a wrong password and for tampering; no recovery path |
| IV | Proven crypto (NN) | ✅ | ✅ | Argon2id at the floor, XChaCha20-Poly1305, a fresh salt and nonce per save, `crypto/rand.Int` for the generator (R4, R5, R14) |
| V | Integrity & durability | ✅ | ✅ | atomic save + `.bak`, SAF journal, a SHA-256 change check, a fixture per version (R8, R9) |
| VI | Secret hygiene | ✅ | ⚠️ one deviation | sealed secrets bound to their owner, zeroing, process hardening (no same-user memory reads, locked pages, core dumps off), idle/sleep/screen/background lock (R6, R11, R21). **Deviation:** an Android clipboard clear that cannot read the clipboard (Complexity Tracking) |
| VII | Tested security | ✅ | ✅ | KATs, tamper tests, fixtures, fuzzing, a crash loop, the no-network check, Fyne UI tests (R17) |
| VIII | Clean architecture | ✅ | ✅ | the layout below; usecases `access`, `safekeeping`, `setting`; domains `vault`, `preference`; depguard |
| IX | Purposeful functions | ✅ | ✅ | contracts list only interface methods; helpers one level deep, in `helpers.go`; enforced in review |
| X | Visual-first | ✅ | ✅ | 7 archify diagrams (table above) |
| XI | Open-source ready | ✅ | ✅ | the licenses above; fonts under OFL with their license file; zxcvbn list (MIT) in `NOTICE`; test-only passwords marked |
| Stack | Go + Fyne + x/crypto | ✅ | ⚠️ one deviation | Go 1.26, not the latest 1.27 (Complexity Tracking); no other crypto; every secret-to-string conversion is named (contracts/usecases.md S1–S6) |

**Gate result**: PASS. There are two recorded deviations outside the NN principles (VI, and the
Go version in the Technology Stack) and one documented exception the constitution allows (I).

## Project Structure

### Documentation (this feature)

```text
specs/001-vault-basics/
├── spec.md · checklists/ · mockups/       # /speckit-specify
├── plan.md                                # this file
├── research.md                            # R1–R19
├── data-model.md
├── quickstart.md
├── threat-scenarios.md                   # T01–T75: attack → expected result → test name
├── contracts/
│   ├── vault-format.md                    # file format v1 (→ docs/vault-format.md)
│   ├── usecases.md                        # layer interfaces, secret-to-string list
│   └── errors.md                          # apperror codes
├── diagrams/                              # spec diagrams + the 7 plan diagrams, src/*.json
└── tasks.md                               # /speckit-tasks (not created here)
```

### Source Code (repository root)

```text
main.go                       netguard.Install → hardening.Apply → repositories → domains → usecases → ui.Run
go.mod · go.sum · Makefile · .golangci.yml · FyneApp.toml
AndroidManifest.xml           ours: no permissions, allowBackup=false (R15)
NOTICE                        third-party notices (zxcvbn list, IBM Plex)
docs/
  CONVENTIONS.md              reservin conventions adapted: no DB, GUI, ui instead of api
  vault-format.md             from contracts/vault-format.md
  threat-model.md             what Sandi protects against and what it does not (incl. R6 limits)
internal/
  ui/                         one file per screen; theme.go (design tokens + Plex fonts)
    app.go  welcome.go  create.go  unlock.go  list.go  details.go  form.go  generator.go
    settings.go  conflict.go  toast.go  theme.go  helpers.go
  usecase/
    cases_test.go             a usecase may not share a domain's name
    access/                   usecase.go  vault_access.go  lock.go  errors.go
    safekeeping/              usecase.go  entry.go  copy.go  generator.go  conflict.go  errors.go
    setting/                  usecase.go  setting.go
  domain/
    vault/                    domain.go  entity.go  vault.go  entry.go  settings.go  conflict.go
                              repository.go  errors.go
      repository/vault_repository/
                              repository.go  inspect.go  create.go  open.go  save.go  conflict.go
                              codec.go (payload layout)  seal.go (session key)
    preference/               domain.go  entity.go  preference.go  repository.go
      repository/preference_repository/  repository.go
  pkg/
    apperror/  cryptobox/  memseal/  passgen/  strength/  netguard/
    hardening/                hardening_linux.go (prctl, rlimit; also Android, which is linux to Go) · hardening_darwin.go (rlimit) · hardening_windows.go (process DACL)
    filestore/                store.go  desktop.go (os, atomic) · android.go (saf)
    saf/                      android only: JNI DocumentsContract
    clipboard/                desktop.go (Fyne) · android.go (JNI, sensitive clip)
    syslock/                  darwin.go · windows.go · linux.go (logind) · android.go (no-op)
    androidx/                 android only: FLAG_SECURE
tests/                        UI integration tests (fyne test driver, temp vaults)
testdata/vault-v1.sandi     fixture, master password `test-only-not-a-real-password`
scripts/nonet/                go run ./scripts/nonet — the import-edge check (R3)
```

**Structure Decision**:

- This is one Go module at the repository root.
- The shape follows the constitution's Principle VIII and reservin's backend conventions, with
  three changes:
  - `ui` replaces `api`;
  - the repository is an encrypted file, not a database;
  - shared infrastructure is in `internal/pkg` (constitution), not a top-level `pkg/`.
- `docs/CONVENTIONS.md` and `.golangci.yml` are written in the first tasks, as the constitution
  deferred them to this feature.

### Layer rules (depguard)

| Files | May import | May not import |
|---|---|---|
| `internal/ui/**` | usecases, `fyne.io/**`, the `vault` domain for its types only, `internal/pkg/{apperror,strength,syslock}` | the `preference` domain, repositories, other `internal/pkg` |
| `internal/usecase/**` | domains (interfaces), `internal/pkg/{apperror,clipboard,syslock,passgen,strength}` interfaces | `fyne.io/**`, repositories, `crypto/*`, `os` |
| `internal/domain/*` (not repository) | `internal/pkg/{apperror,strength}` | `fyne.io/**`, `os`, `crypto/*`, usecases, other domains¹ |
| `internal/domain/*/repository/**` | its domain, `internal/pkg/{cryptobox,memseal,filestore,apperror}` | usecases, ui |
| everything | — | `net`, `net/*` except `net/url`, `crypto/tls`, `log`/`fmt.Print*` outside `main.go` |

¹ As built, `preference` stores the location as a string and imports no other domain (contracts/usecases.md).

## Complexity Tracking

| Deviation | Why needed | Simpler alternative rejected because |
|---|---|---|
| **VI**: on Android, the clipboard is cleared at the timeout **without checking** that it still holds Sandi's value | Android 10+ does not let an app in the background read the clipboard, and users switch to another app to paste. Without this the password would stay on the clipboard (R12) | Checking first means never clearing on Android, which leaves the password exposed. The cost of clearing blindly: something the user copied elsewhere in the meantime may be cleared |
| **I**: `net`, `net/http`, `crypto/tls`, godbus appear in the import graph | they are inside Fyne, which the constitution mandates; godbus is local D-Bus IPC only | Forking Fyne is a large maintenance cost. Instead: `netguard`, lint bans, the edge check, and no Android permission (R3) |
| **Stack**: Go 1.26.5 instead of the latest stable 1.27.5 | the owner's choice (2026-12-15): the installed toolchain; every dependency builds with it (research R1) | Go 1.27.5 is the default the constitution asks for. 1.26 still gets security fixes until Go 1.28 is released; move up then at the latest |
| Master password kept (sealed) while unlocked | Principle IV's fresh salt per save needs the KDF input on every save (R5) | Reusing the derived key needs a constitution amendment; that is the owner's call |

## Open risks (resolved by spikes before the main build)

| Risk | Spike | If it fails |
|---|---|---|
| SAF rename support differs between providers (Drive, Dropbox) | the R8 journal on 3 providers | write `.bak` first, then rewrite in place; document per provider |
| Android may freeze the process before the 30 s clipboard timer fires | the R12 options 1–3 | amend SC-007 for Android: clear on return and on lock, plus the system's auto-clear |
| Rollback: an older genuine copy opens silently (T22) | decided: a known limit for the MVP (research R20) | a save counter with a per-device warning in a later feature |
| JNI through `driver.RunNative` from Fyne's NativeActivity | one call each: FLAG_SECURE, sensitive clip, `createDocument` | Fyne ships its own Java activity; extending it would need a fork of the packager template |

**Spike results (2026-12-16, Android 15 emulator):**

| Risk | Result |
|---|---|
| SAF journal (T011) | **Local storage: resolved.** The journal, its recovery and the no-rename fallback work; names never overwrite, so the journal checks every display name; Sandi takes the READ and WRITE grant itself (R8). **Dropbox: resolved with two changes:** wrap Fyne's `content` repository with a parser that accepts `_` in the host, and wait after every create and rename until the provider reports the document (about 10 s a save). **Google Drive: not possible as designed.** Drive offers no folders to apps, only single files written in place. **Owner decision:** Android uses device storage only for now; the user moves the file to Drive or Dropbox by hand, and the app shows where the file is (R8, FR-003a) |
| Clipboard timer (T012) | **Resolved, SC-007 kept.** An exact alarm set through JNI wakes the frozen process on time (30.1 s); Fyne's own inexact alarm was 22.6 s late; a foreground service is not possible. Depends on the APK target SDK staying below 31 (R12) |
| JNI from NativeActivity (T013) | **Resolved, no fork.** System services, a sensitive `ClipData`, `DocumentsContract` and `AlarmManager` work through `driver.RunNative`. `Window.addFlags` from the Go thread throws `CalledFromWrongThreadException`; FLAG_SECURE works through `ANativeActivity_setWindowFlags`, with the `ANativeActivity*` read from `NativeActivity.mNativeHandle` (a non-SDK field, allowed on Android 15 at target SDK 29: re-test on each Android release). Screenshots, screen captures and the recents preview are black. Fyne replaces its activity reference on every `onResume`, so no code keeps `AndroidContext.Ctx` past one call |

Found on the way, for T104:

- fyne tool v1.7.5 rejects `android:fullBackupContent` in `AndroidManifest.xml` ("failed to find
  table ref by attr/fullBackupContent"). The attribute goes; `android:allowBackup="false"` alone
  turns backup off.
- fyne tool v1.7.5 writes `targetSdkVersion` 29 into the APK. The R12 decision depends on it.
