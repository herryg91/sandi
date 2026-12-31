# Final checks and review

2026-12-31 · macOS 14.7.2, Apple M3 Pro, Go 1.27.5 · uncommitted work on `e31a186` · T081 and T082

## Checks

| Check | Result |
| --- | --- |
| Short tests of all packages, `test-crypto` with fuzzing, `test-threats`, `test-crash` | Pass |
| `lint`, `nonet`, `logscan`, `licenses-check`, `go mod verify` | Pass. No module was added |
| `notices-check` | Pass with Go's license linked into a temporary GOROOT. Homebrew keeps that file elsewhere |
| `make bench` | Pass. Numbers in [performance](performance.md) |
| `make apk` | Pass: no permission, target SDK 35 |
| Short tests and `TestSideLeak_ProcessMemory` in a Linux container | Pass, run before the last fixes to dialogs, the notice and small moves in the domain |
| Race detector, full run | See below |

| Fixture | SHA-256 |
| --- | --- |
| `vault-v1.sandi` | `74d58e8b…ddaed9`, as in the [baseline](baseline.md) |
| `vault-v2.sandi` | `ff429f7f…7c9252`, as in the baseline |
| `vault-v3.sandi` | `5de54775…1afa74`, new. A separate reader written from the contract found every value where it should be |

The race detector found no data race in any package, without `-short`. While several parts and two emulators shared the machine, three tests
ran out of time: `TestSecretFile_RoundTrip`, `TestSecretText_Replace` and `TestCrash_InterruptedUpgrades`. Each passed when it was run again with less beside it.

## Principles

| Principle | Finding |
| --- | --- |
| I, II, IV, XI | No new network edge, permission, file or algorithm. No local path or personal data in the change |
| III, V, VII | [Foundation](foundation.md) and [upgrade](upgrade.md). Old writers exist in test files only. Version 3 is frozen |
| VI | [Readable](readable.md) |
| VIII | `tidy` is a new business case. Lint checks the layers |
| IX | **Not met everywhere**, see below |
| X | `docs/` was read against the code. All links in it resolve |

Principle IX: the domain no longer has private helpers that call each other, except `save` with `invalidate`, as in 0.3.0. Two groups remain:

- The codec: `decodePayload` picks the reader of a version, and that reader uses the field tables. One function for three formats would be harder to check.
- The UI: the parts of a page, the folder menu, move, merge and the form's generator are private methods, some with one caller. Written inline, `Main`, `Details` and `Form` would each hold several screens.

The separate commit for the rename (T002) was not made, so the rename and the feature are in one diff.
