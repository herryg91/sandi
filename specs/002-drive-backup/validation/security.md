# Backup security verification

Both ARM64 APK variants were signed with a disposable test key. Manifest checks
found zero requested permissions and the non-exported BackupProvider with
read-grant support. DEX inspection independently found BackupProvider and the
existing GoNativeActivity. In an isolated negative trial, `make apk-check` rejected
an APK declaring INTERNET and a file with an unreadable manifest. ELF inspection
found GoNativeActivity JNI callbacks,
`JNI_OnLoad` and `ANativeActivity_onCreate` in each bundled `libsandi.so`.

On macOS arm64, module verification, the full regression, format checks,
threat tests, crash tests, race checks, lint, network import checks and notices
verification passed. The existing timing assertion failed intermittently on
earlier runs. Regression and threat tests passed on a serial rerun after the
emulator and builds finished. The timing assertion is unchanged.

The collision and interruption cases preserve existing files and withhold
confirmation for uncertain publication. Android tests verify row-scoped write
and cleanup. Receiver tests deny writes, descendant URIs and ungranted callers.
The UI asserts that only local creation yields a saved confirmation and that
Sharesheet handoff directs users to check the recipient. See the
[shared checks](foundation.md), [storage evidence](storage-probe.md) and
[receiver evidence](share-probe.md).

## Go patch follow-up

The initial Go 1.26.5 vulnerability scan reported 24 findings on the feature
and 23 on clean `main`. The additional finding was GO-2026-6604 for the Windows
standard library. The backup file operations use `os.Root`. The advisory lists
Go 1.26.9 as the first fixed patch on the 1.26 line.
[Go advisory](https://pkg.go.dev/vuln/GO-2026-6604)

The Go 1.26.12 source scans on macOS and Windows and the Windows binary scan
each reported four remaining `golang.org/x/image` findings. None reported
GO-2026-6604. A source scan of the Windows filestore package reported
no vulnerabilities.

Module verification and the regression, crypto, threat, crash, lint, networking
and notices checks passed on macOS. The macOS and Linux desktop binaries, the
Windows cross-build, and the Android arm64 test APK used Go 1.26.12. The Linux
filestore, backup and UI tests and the Android APK checks passed.

The license check still rejected `Unlicense` for `github.com/go-text/render`
and `github.com/go-text/typesetting`, matching the result on clean `main`.
The remaining dependency vulnerability and license findings kept T055 open at that point.

## Go 1.27.5 compatibility

The project owner selected Go 1.27.5 for local builds and CI. The existing
`setup-go@v5` workflow reads the `go` directive in `go.mod`. The existing
golangci-lint v2.14.0 release binaries support the Go 1.27 language version.

Module verification, regression, crypto, threat, crash, networking, notices,
and lint checks passed on macOS. The targeted race tests passed in the vault
domain, backup use case and filestore. The Linux desktop build, targeted tests,
and lint with the official v2.14.0 binary passed. The Windows amd64 desktop
and filestore test binaries cross-compiled.

The Android arm64 test APK and release-form arm64 and arm APKs passed APK
inspection. Their DEX files included BackupProvider and GoNativeActivity.
Their native libraries exported JNI_OnLoad and ANativeActivity_onCreate.
The arm64 test APK started on Android 15, opened a synthetic vault
offline and saved a backup with an identical SHA-256 digest.

The macOS source scan and Windows executable scan reported four
`golang.org/x/image` findings and no recurrence of GO-2026-6604. The Windows
filestore source scan found no vulnerabilities. The license check still
rejected `Unlicense` for the same two modules. Those findings kept T055 open
until the remediation below.

## Dependency and license remediation

Upgrading `golang.org/x/image` from v0.24.0 to v0.43.0 cleared the four reachable
findings. The macOS and Linux source scans and the Windows executable scan
returned success with zero reachable findings. The scanner still reports one
advisory in a required module for code that the application does not call.

`make licenses-check` keeps the original allowlist and checks the full
`go-licenses` report. It applies the BSD-3-Clause option only to the reviewed
root LICENSE files of `go-text/render` v0.2.1 and `go-text/typesetting` v0.3.5.
The module name, version, path and file digest must match. Other licenses,
including those in subdirectories, remain in the report. The license and
regenerated notices checks passed in the Linux CI container and on macOS.

The Windows desktop and filestore test binaries cross-compiled. The arm64 test
APK and the arm64 and arm release-form APKs passed manifest inspection. DEX
contained BackupProvider and GoNativeActivity, and the native libraries
exported JNI_OnLoad and ANativeActivity_onCreate. All three contain Go 1.27.5
and `golang.org/x/image` v0.43.0. The test APK saved a byte-identical backup
offline on the Android 15 emulator.

The full macOS regression, crypto, threat, leak, crash and race checks passed on
the final dependency graph. Lint, the cross-platform networking import check
and notices verification passed. The Linux container ran the CI lint and
dependency scan commands. The resulting evidence completes T055.
