# Baseline before typed entries

**Date** 2026-12-30 · **Revision** `1a15c8b` on `feat/add-secret-types` · **Task** T001–T003

| Check | Result |
| --- | --- |
| `go version` | go1.27.5 darwin/arm64, as `go.mod` pins |
| `go mod verify` | all modules verified |
| `TestFixture_V1Opens`, `TestUsecasesAreBusinessCases` | pass |
| `make test` | pass, every package |
| `make nonet` | pass on darwin/arm64, windows/amd64, linux/amd64, android/arm64 |
| `testdata/vault-v1.sandi` | unchanged, sha256 `74d58e8b…ddaed9`, now asserted by `TestFixture_V1Frozen` |

## Targets available for this feature

| Target | Available |
| --- | --- |
| macOS 14.7.2, Apple M3 Pro | yes |
| Android 15 (API 35) arm64 emulator, disposable AVD | yes |
| Any other Android version | no |
| A physical Android phone, mid-range or other | no |
| Windows and Linux desktops | no interactive machine. Compile checks only, CI runs their tests |

## Test inputs

- `tests/typed_samples_test.go` makes every text and file sample in memory or in a test-owned folder.
- The previous-release sample was made by code of tag `v0.2.3` in a temporary folder outside Git,
  driven through its domain and repository rather than its window. It holds the three fictional
  entries of the [quickstart](../quickstart.md#previous-release-sample).
- No writer in the repository can regenerate the v1 fixture any more: the `-update` flag is gone.
