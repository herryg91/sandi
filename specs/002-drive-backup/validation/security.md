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

The CI dependency scans ran on the pinned Go 1.26.5 toolchain. The vulnerability
scan reported 24 symbol findings on the feature and 23 on clean `main`. Both
scans included the existing `golang.org/x/image` dependency. The added report
was GO-2026-6604 for Windows `os.Root`, introduced into the scanner's call paths
by the desktop backup file operations. The Go advisory lists Go 1.26.9 as the
fixed version on the 1.26 line. Re-running with Go 1.26.12 left only four
`golang.org/x/image` findings. The spec preserves the owner's toolchain pin
and tracks toolchain upgrades as separate work.

The license command rejected the same `Unlicense` modules on both branches,
`github.com/go-text/render` and `github.com/go-text/typesetting`. The pinned
dependency and CI allowlist are unchanged. The CI scan findings keep T055 open.
