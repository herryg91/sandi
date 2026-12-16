# Build, test and check

How to build Sandi and run its checks. The design and the reasons are in
[specs/001-vault-basics/plan.md](../../specs/001-vault-basics/plan.md) and research R17, R18.

## Prerequisites

| Tool | Version | For |
|---|---|---|
| Go | 1.26.5 (`toolchain` in `go.mod`) | everything |
| C toolchain | Xcode Command Line Tools (macOS), gcc (Linux), MinGW-w64 (Windows) | Fyne needs CGO |
| Linux packages | `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` | building on Linux (GLFW 3.4 builds X11 and Wayland) |
| golangci-lint | v2 | `make lint` |
| fyne tool | `go install fyne.io/tools/cmd/fyne@v1.7.5` | `make apk` |
| Android SDK + NDK r27 | `ANDROID_HOME`, `ANDROID_NDK_HOME` | `make apk`, `make apk-check` |

## Make targets

| Target | What it does |
|---|---|
| `make test` | every unit, repository and UI test, with slow tests skipped (`-short`) |
| `make test-crypto` | known-answer, header, codec and fixture tests, plus 10 s of each fuzz target |
| `make test-threats` | every test named after a threat scenario (`TestLeak_*`, `TestTamper_*`, …) |
| `make test-crash` | the interrupted-save loop (SC-006) |
| `make lint` | golangci-lint (layer rules, network bans, gosec) and `go vet` |
| `make nonet` | the import-edge check: no new path to a networking package (research R3) |
| `make notices` | writes `THIRD_PARTY_NOTICES.txt` from the linked modules' license files ([licensing](licensing.md)) |
| `make notices-check` | fails if `THIRD_PARTY_NOTICES.txt` is out of date |
| `make bench` | `BenchmarkUnlock` and `BenchmarkSearch1000` |
| `make build` | a reproducible desktop binary, `./sandi` (`-trimpath`, no build ID) |
| `make run` | builds, then runs with a throwaway home folder, so no real preference is touched |
| `make apk` | the Android package `Sandi.apk` (app ID `io.github.herryg91.sandi`), with the repository's `AndroidManifest.xml` |
| `make apk-check` | fails if the APK declares any permission (research R15) |
| `make mac-app` | packages `Sandi.app` with the fyne tool |
| `make mac-sign SIGN_ID=…` | signs it with the hardened runtime and `build/darwin/entitlements.plist` (no entitlements) |
| `make mac-check` | fails unless the entitlements file and the signed app have no `get-task-allow`, and the app has the hardened runtime |

## Release builds

- Release files (`.app` zip, `.exe`, `.apk`) go in `release/<version>/`, for example
  `release/v0.1.0/`. Git ignores `release/`; the files are uploaded to the GitHub Release of the
  matching tag, never committed.
- The tag and `Version` in `FyneApp.toml` carry the same number.
- Signing keys (`*.jks`, `*.keystore`, `*.p12`, `*.pem`) live outside the repository, and git
  ignores them in case one is copied in by mistake.
- `build/` is ignored except `build/darwin/entitlements.plist`, which `make mac-sign` and
  `make mac-check` read.

## Continuous integration

`.github/workflows/ci.yml` runs on every pull request, on Linux, macOS and Windows:

- `go mod verify`, the tests above, and `make nonet`;
- golangci-lint, `govulncheck`, a license check (`go-licenses` v2.0.1) that fails on any license
  not compatible with GPL-3.0-or-later, and `make notices-check` ([licensing](licensing.md)).

## No network

The app never opens a network connection (Principle I). `scripts/nonet` lists every import edge
to `net`, `net/http` or `crypto/tls` for macOS, Windows, Linux and Android, and fails on any edge
not on its allow-list: Fyne's own edges, `godbus` (D-Bus over a local socket on Linux),
`golang.org/x/sys/windows` (socket types only) and `netguard`. Lint (`depguard`, `forbidigo`)
bans networking imports and calls in our code. Details: [threat model](../threat-model.md#e-leaking-over-the-network).

## Tests

| Where | What | How |
|---|---|---|
| next to the code (`*_test.go`) | packages, domains with fakes, repositories on files in `t.TempDir()` | `go test` |
| `tests/` | one file per user story, driving the real app through Fyne's test driver | `go test ./tests/` |
| `testdata/vault-v1.sandi` | the v1 fixture that every release must keep opening | `TestFixture_V1Opens`; regenerate with `go test -run TestFixture ./internal/domain/vault/repository/vault_repository/ -args -update` |
