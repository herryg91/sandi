# Vault Backup rollout evidence

| Scope | Evidence and remaining checks |
| --- | --- |
| Desktop | macOS file and headless Settings checks passed. The Linux GUI saved, retried and reopened offline. Windows GUI and test executables cross-compiled. Windows runtime and external browser or sync-client tests remain unverified. |
| Android | The emulator passed offline MediaStore save, same-name contention, cancellation, full storage and retry. Delayed Sharesheet reads passed across a prior provider restart and in a separate run with the wall clock shifted both ways. After reboot, the old URI denied ungranted access. The project owner accepted the physical-phone Drive checks. |
| Earlier version | Desktop and Android opened a working copy offline with the original missing or present in a newer version. Edits and next-launch selection stayed with the working copy. Local transfers passed in both directions for macOS and Linux. Windows and real Drive routes remain unverified in the six-direction matrix. |
| User trials | The project owner moved participant trials out of this development scope and closed T054. No timed participant trials have been run. See [backup usability trials](usability.md). |
| Regression | Crash, race, lint, import and notices checks passed. The final vulnerability and license checks passed after the dependency and license-check updates. See [security verification](security.md). |

## Task acceptance

The project owner accepted T002, T030 and T052 based on the available evidence.
The Windows runtime, unsupported writable volumes, desktop browser and sync-client
routes, and remaining transfer-matrix cases are recorded as unverified in the
[desktop publication](desktop-probe.md), [desktop quickstart](desktop.md) and
[portability](portability.md) records. T003 passed the Android MediaStore probe.
The project owner confirmed T004 and T043. The Android and Sharesheet records
note that confirmation. The project owner also accepted the laptop and emulator
measurements for T053 and removed the T054 participant trials from the development
scope.

## Constitution checks

- **I–II** · Import check passes across macOS, Windows, Linux and Android. The
  debug and release-form APKs built using a disposable key and passed manifest
  and DEX inspection. Android transfers only using the user's selected app.
- **III–IV** · Transfer tests used byte-identical ciphertext and opened the
  existing format with the backup-time password. No cryptographic or format
  implementation changed.
- **V** · macOS and Linux checked collision and cancellation. Staging and
  after-publish interruption checks passed on macOS and the Linux container.
  Android pending publication preserved the independent writer during the emulator run.
- **VI–VII** · Tests cover lock during a repository read, saved-revision checks,
  the restricted URI and delayed recipient reads. The shared Go and headless
  UI suites pass under the race detector.
- **VIII–IX** · Settings calls the backup usecase. Authorizations stay in the
  vault domain and ciphertext I/O stays behind the repository.
- **X–XI** · The mockup, product overview and three affected diagrams describe
  the Android location and desktop folder choice. Archify browser checks passed.
  No dependencies were added. Notices and lint passed.

## Wiki pass

Feature and mechanism pages link from the [documentation index](../../../docs/README.md).
The feature page distinguishes confirmed local file creation from a transfer the
receiving app controls. The Android page records the new build requirements and
private provider. Platform gaps remain visible in the task list and evidence.
