# Folders and items baseline

Measured on 2026-12-31 at revision `e31a186154da3d5fe1ece8c9784a703ab7bc7607`, with Go 1.27.5 on macOS 14.7.2 (Apple M3 Pro, arm64).

| Device or platform | Availability |
| --- | --- |
| macOS | Local desktop |
| Android | ADB found no attached phone. The SDK has a Medium Phone API 35 emulator profile. |
| Windows and Linux | No test device connected to this session |

Sandi 0.3.0 built from tag `v0.3.0` (`51a9821d680d66b5476af7cc21a9654ecb0272f7`). Its Fyne test harness exercised the tagged app's create and save screens with the five [quickstart examples](../quickstart.md#1-prepare), using the harness's test-only master password. The generated version 2 vault reopened in the tagged app with the expected URLs, note, secret text, and attachment bytes. It is kept outside the repository.

## Frozen fixtures

| Fixture | SHA-256 |
| --- | --- |
| `vault-v1.sandi` | `74d58e8b258b988cb33c9555bda3dcf2cb1e60d12d160519d1387e8419ddaed9` |
| `vault-v2.sandi` | `ff429f7fc71f5bc5aa4efee25adf01455f824b20002d1a3585f803282b7c9252` |

## Baseline checks

| Command | Result |
| --- | --- |
| `go mod verify` | Passed |
| `make test` | Passed |
| `make test-crypto` | Passed, including both 10-second fuzz runs |
| `make test-threats` | Passed |
| `make test-crash` | Passed |
| `go test -race ./...` | Failed on unchanged code. Repository, cryptobox and UI integration packages reached the 10-minute limit. The conflict-copy test also crossed a minute boundary between its two saves and got different timestamps. |
| `go test -race -short ./...` | Passed as a follow-up to the full race run |
| `make lint` | Passed with golangci-lint v2.16.0 built using Go 1.27.5 |
| `make nonet logscan` | Passed |
| `make licenses-check` | Passed using the cached module proxy |
| `make notices-check` | Passed with Homebrew's Go license linked into a temporary GOROOT |
| `make bench` | Passed |

## Benchmarks

Each benchmark ran five iterations.

| Benchmark | ns/op |
| --- | ---: |
| `BenchmarkSearch1000` | 1,922,592 |
| `BenchmarkUnlock/one_login` | 106,170,367 |
| `BenchmarkUnlock/mixed_1000` | 210,045,683 |
