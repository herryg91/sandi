# Vault Backup validation baseline

- Branch `feat/drive-backup`, based on the reviewed Vault Backup specification.
- Go 1.26.5, Fyne 2.8.4. Module verification passed.
- Available runtime hosts were macOS arm64, a local Linux container and an isolated
  Android 15 arm64 emulator. The Windows filestore compiled for amd64.
- No physical Android phone, signed-in Drive test account, Windows runtime or
  timed participant group was available.
- A clean-branch baseline run surfaced the existing timing-test variance in the
  vault repository. The later full serial test run passed. No vault-format,
  unlock, or encryption behavior changed.

The [desktop probe](desktop-probe.md), [Android storage probe](storage-probe.md)
and [share probe](share-probe.md) establish the implemented adapters. Android uses
MediaStore Downloads because a SAF rename is insufficient for this copy flow.
