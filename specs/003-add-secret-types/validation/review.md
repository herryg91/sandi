# Final checks and review

**Date** 2026-12-30 · **Task** T081 · **Machine** macOS 14.7.2, Apple M3 Pro, Go 1.27.5 · **Tree** uncommitted
work on `1a15c8b`

## Checks

| Check | Result |
| --- | --- |
| `make test`, `test-threats`, `test-crash`, `test-crypto` with both fuzz targets | pass, see note 1 |
| Race detector on `tests` and `internal/...`, with `-short` | pass. Without `-short`: **not finished**, note 2 |
| `golangci-lint`, `go vet`, `make logscan` | no findings |
| `make nonet`, `make licenses-check`, `go mod verify` | pass. No module was added |
| `make notices-check` | pass with the official Go image; fails on this Mac, note 3 |
| `govulncheck` | no vulnerable code is called. One required module has a finding in a part that Sandi does not use |
| `make apk`, `make apk-check` | pass: no permission, target SDK 35, private picker activity |
| `TestSideLeak_ProcessMemory`, Linux container | pass, 5 of 5 |
| Windows build with the `accessibility` tag | `go vet` clean. Its tests run in CI only |
| `testdata/vault-v1.sandi` | unchanged, sha256 `74d58e8b…ddaed9` |

1. `TestTamper_SameErrorSameTime` failed twice (ratios 1.13 and 1.23, limit 1.10) while an emulator and other
   suites used the machine. Alone it gave 0.996 to 1.014 in three runs, the code before this feature 0.993 to
   1.023, and the later full runs passed. It measures time, so do not run it beside heavy work.
2. `TestLeak_FreshSaltNoncePerSave` makes 1,000 key derivations and takes many minutes under the race detector.
   It passes without it.
3. Homebrew's Go has no `LICENSE` in its `GOROOT`, which the script reads.

The Go tests and lint were repeated after the last code change. The crash, threat and race runs came before it: it
only moved three private functions into their callers, in the UI and in the download code.

## Principles

| Principle | Finding |
| --- | --- |
| I Offline | No new network edge or permission. The Linux screen reader bridge talks over a local socket only and refuses other addresses |
| II One file | Everything is in the vault file. A download is a copy that the user asks for |
| III Zero knowledge | The header tells only the version. Types, names and sizes are encrypted |
| IV Cryptography | Same algorithms, parameters and header. New salt and nonce on every write, in both versions |
| V Integrity | Atomic saves only, checked again right before the replacement. An upgrade needs consent and a verified copy. Killed saves and upgrades leave a complete vault |
| VI Secrets at runtime | New owners for text, file name and file. Found and fixed: the processor's vector registers kept the last bytes of a file, which could reach memory later. String copies are listed as S1–S7 |
| VII Tests | Format, tampering, migration, leaks and locks have tests |
| VIII Layers | Enforced by lint. `transfer` is a new business case. `internal/pkg/a11y` is used by the UI only |
| IX Functions | Private functions of this feature that had one caller in the UI were written inline. In `internal/pkg` a few remain, where the rule does not apply |
| X Documentation | `docs/` describes the code as it is, with a new page on screen readers |
| XI Open source | No secret, personal data or local path in the change. Licenses are compatible |

## Before a release

Scope update, 2027-01-01. Windows verification is deferred. The unrun VoiceOver and Narrator
checks in [the compatibility record](compatibility.md) no longer block release.

| Blocker | Task | What is needed |
| --- | --- | --- |
| A secret text cannot be copied on Android | T040 | A decision: ship without it, as built now, or find a way to clear on time without erasing another app's clip |
| No timing on a mid-range phone | T076 | A physical phone |
| No first-time user or physical phone walkthrough | T080 | People and devices, see [acceptance](acceptance.md) |

A later look is worth it, but it does not block: the app keeps one processor core busy on Android while nothing
happens. It did so before this feature ([performance](performance.md)).
