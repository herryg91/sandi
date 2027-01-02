# Build, test and check

How to build Sandi and run its checks. The design and the reasons are in
[specs/001-vault-basics/plan.md](../../specs/001-vault-basics/plan.md) and research R17, R18.

## Prerequisites

| Tool | Version | For |
|---|---|---|
| Go | 1.27.5 (`go.mod`) | everything |
| C toolchain | Xcode Command Line Tools (macOS), gcc (Linux), MinGW-w64 (Windows) | Fyne needs CGO |
| Linux packages | `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` | building on Linux (GLFW 3.4 builds X11 and Wayland) |
| golangci-lint | v2 | `make lint` |
| fyne tool | `go install fyne.io/tools/cmd/fyne@v1.7.5` | `make apk` |
| Android SDK with build-tools and a platform (35 or later), NDK r27 | `ANDROID_HOME`, `ANDROID_NDK_HOME`, `ANDROID_JAR` | `make apk`, `make apk-check` |
| JDK with javac (Android Studio's is enough) | `JAVA_HOME` | `make apk` and `make release-android` (`apksigner`) |

## Make targets

| Target | What it does |
|---|---|
| `make test` | every unit, repository and UI test, with slow tests skipped (`-short`) |
| `make test-crypto` | known-answer, header, codec and fixture tests, plus 10 s of each fuzz target |
| `make test-threats` | every test named after a threat scenario (`TestLeak_*`, `TestTamper_*`, …) |
| `make test-crash` | the interrupted-save loop (SC-006) and, on a Mac, the interrupted first save of a new vault |
| `make lint` | golangci-lint (layer rules, network and printing bans, gosec) and `go vet` |
| `make logscan` | fails if the Java or Objective-C code logs or prints |
| `make nonet` | the import-edge check: no new path to a networking package (research R3) |
| `make notices` | writes `THIRD_PARTY_NOTICES.txt` from the linked modules' license files ([licensing](licensing.md)) |
| `make notices-check` | fails if `THIRD_PARTY_NOTICES.txt` is out of date. Needs a Go from go.dev: Homebrew's has no `LICENSE` in its `GOROOT` |
| `make bench` | `BenchmarkUnlock` (one login, and 1,000 items of all types) and `BenchmarkSearch1000` |
| `make build` | a reproducible desktop binary, `./sandi` (`-trimpath`, no build ID) |
| `make run` | builds, then runs with a throwaway home folder, so no real preference is touched |
| `make apk` | a test Android package `Sandi.apk` (app ID `io.github.herryg91.sandi`): the fyne tool builds the code, `scripts/apk-relink.sh` links the repository's `AndroidManifest.xml`, the icon and target SDK `TARGET_SDK` (default 35), then it is checked, aligned and signed with the debug key (`~/.android/debug.keystore`, made if missing; [android](android.md#build-and-permissions)). Only for arm64 by default (about 17 MB); `APK_ARCH=arm`, `amd64` or `386` picks another CPU type, `APK_ARCH=` puts all four in one APK |
| `make apk-check` | fails if the APK (`APK`, default `Sandi.apk`) declares any permission (research R15), has a target SDK other than `TARGET_SDK`, has no app name or icon, or is debuggable |
| `make emulator` | starts the Android emulator (`AVD`, default: the first one Android Studio made) and waits until it has booted; it keeps running in its own window |
| `make apk-install` | installs `Sandi.apk` on the running emulator or a phone on USB (`adb`), then opens Sandi |
| `make mac-app` | packages `Sandi.app` with the fyne tool |
| `make mac-sign SIGN_ID=…` | signs it with the hardened runtime and `build/darwin/entitlements.plist` (no entitlements) |
| `make mac-check` | fails unless the entitlements file and the signed app have no `get-task-allow`, and the app has the hardened runtime |

## Screen readers and the build tag

Windows builds have the Go build tag `accessibility`, which turns on Fyne's bridge to Narrator. The
Makefile adds it to `make build` and `make test` on Windows and to `make release-windows`. A plain
`go build` on Windows makes an app that a screen reader cannot read. The other systems use Sandi's own
bridges, need no tag and must not have it: Fyne's bridge would run beside them
([screen readers](../howitwork/screen-readers.md)).

## Android checks in CI

On pull requests and pushes to main, the Android job builds a test arm64 APK and
runs `make apk-check` on the final signed file as well as the relinked package.
The check fails if permission inspection fails or the APK requests any permission,
including `android.permission.INTERNET`. The check also verifies provider flags, that the file picker activity is private, and that Sandi's Java classes and Fyne's
activity are in DEX. Relinking needs javac, d8 and dexdump. The job uses a debug key and needs no
release credentials.

## Release builds

`make release` runs on macOS and writes every release file to `release/v<version>/`, where
`<version>` is `Version` in `FyneApp.toml`. Git ignores `release/`; the files are uploaded to the
GitHub Release of the matching tag, never committed.

| File | Platform | Target |
|---|---|---|
| `Sandi-v<version>-macos-universal.dmg` | macOS, Apple Silicon and Intel in one universal binary; open it and drag Sandi to Applications | `make release-mac` |
| `Sandi-v<version>-windows-amd64.exe` | Windows 10 and 11, 64-bit | `make release-windows` |
| `Sandi-v<version>-android-arm64.apk` | Android phones with a 64-bit ARM CPU (almost every phone today), signed with the release keystore | `make release-android` |
| `Sandi-v<version>-android-arm.apk` | older 32-bit ARM phones, signed the same way | `make release-android` |
| `SHA256SUMS` | the checksums of the files above | `make release-sums` |

`make release-check` runs first and stops the release unless the working tree is clean, the tag
`v<version>` points at `HEAD`, `android:versionName` in `AndroidManifest.xml` equals the version, the
Install section of `README.md` names that version and links to its files, and `Icon.png` and the
fyne tool are present.

| Needs | For | Setting |
|---|---|---|
| Xcode Command Line Tools | macOS build, `lipo`, `codesign` | `SIGN_ID` (optional): a Developer ID identity; without it the app is signed ad hoc |
| MinGW-w64 (`brew install mingw-w64`) | Windows build | `MINGW_CC` |
| Android SDK with build-tools, NDK r27, Java (Android Studio's is enough), the release keystore | `make release-android` | `ANDROID_HOME`, `ANDROID_NDK_HOME`, `KEYSTORE` (default `release/sandi-release.jks`), `KEY_NAME` (default `sandi`) |

Each Android APK holds the code for one CPU type only, so it is about a quarter of an APK that
holds all four. `ANDROID_ARCHS` (default `arm64 arm`) sets which ones are built. `fyne release`
would make a Play Store bundle (`.aab`, which needs bundletool), so `make release-android` builds
each APK with `fyne package` without debug info, relinks its manifest, icon and target SDK with
`scripts/apk-relink.sh`, refuses it if `make apk-check` fails (a permission, a wrong target SDK, no
name or icon, debuggable), then aligns it with `zipalign` and signs it with `apksigner` from the
Android build-tools. It asks for the keystore password once, on the terminal. The keystore is
`release/sandi-release.jks` by default; git ignores `release/` and every `.jks` file, so it is never
committed, and deleting `release/` deletes it too: keep a copy elsewhere. `apksigner` needs Java:
the system's, or Android Studio's own runtime, found by default (`JAVA_HOME` sets another).
`fyne package -release` rewrites `FyneApp.toml`; the release targets put it back after every fyne
call.

Without paid signing certificates the first launch shows a warning: Gatekeeper on macOS (System
Settings → Privacy & Security → Open Anyway) and SmartScreen on Windows (More info → Run anyway).
Linux is not in the release. iOS is not built: it needs an Apple Developer account.

- The tag and `Version` in `FyneApp.toml` carry the same number. `version.go` embeds that file, so
  Welcome and Unlock show the same version in every build.
- `Icon.png` is the app icon for every platform, except Android 8 and later, which use the
  [adaptive icon](android.md#build-and-permissions) in `scripts/android/res`. `Icon.png` is
  `design-system/project/assets/logo-sandi-light.webp` on a dark rounded tile. The Welcome
  and Unlock screens show the same logo without the tile, from `internal/ui/images/logo.png`.
  The adaptive icon's `icon_foreground.png` is the logo without the tile too, 232 px high in the
  middle of a transparent 432 px square. None of these PNGs is generated by the build: when the
  logo changes, replace all three.
- The screenshots in `README.md` are in `docs/images/`. Use made-up items only, and retake them
  when a screen they show changes.
- Signing keys (`*.jks`, `*.keystore`, `*.p12`, `*.pem`) live outside the repository, and git
  ignores them in case one is copied in by mistake.
- `build/` is ignored except `build/darwin/entitlements.plist`, which `make mac-sign` and
  `make mac-check` read.

## Continuous integration

`.github/workflows/ci.yml` runs on every pull request, on Linux, macOS and Windows:

- `go mod verify`, the tests above, `make nonet` and `make logscan`;
- golangci-lint, `govulncheck`, `make licenses-check` for GPL-3.0-or-later compatibility,
  and `make notices-check` ([licensing](licensing.md)).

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
| `testdata/vault-v1.sandi`, `vault-v2.sandi`, `vault-v3.sandi` | one fixture per file format, which every release must keep opening | `TestFixture_V1Opens`, `TestFixture_V1Frozen` and the same for V2 and V3. They are never written again |

A test that relies on the home folder (Create suggests `.sandi` in it on a Mac and the folder itself
elsewhere; `harness.defaultVaultParent` tells which) points it at a temp dir by setting both
`HOME` and `USERPROFILE`: Go reads the home folder from `USERPROFILE` on Windows. Such tests do
not run in parallel.
