# Secret File

**Date** 2026-12-30 · **Task** T065 · **Machines** macOS 14.7.2 (Apple M3 Pro), disposable Android 15
(API 35) arm64 emulator with a target SDK 35 build. All files were generated for the test.

## Automated

| Area | Tests | Result |
| --- | --- | --- |
| Selection order, reserved ID, refused replacement, late answers, one approval per download | `TestUpload_*`, `TestDownload_*` in `internal/domain/vault` | pass, race detector on |
| Usecase results and password clearing | `internal/usecase/transfer` | pass, race detector on |
| Short reads, wrong size hints, limits, names, links, collisions, 16 competing creators, cleanup | `internal/pkg/filestore/transfer*_test.go` | pass, race detector on |
| Password proof, owners, lock before the file, before the first byte and half way, moved or replaced output | `TestTransfer_*` in `vault_repository` | pass, race detector on |
| Form, details, download dialogs, lock at each step | `TestSecretFile_*`, `TestSideLeak_SecretFile` | pass, race detector on |
| Android locations | `internal/pkg/saf/transfer_test.go` | pass |

## On the Android emulator

The steps are in [tests/android/transfer.md](../../../tests/android/transfer.md).

| Step | Result |
| --- | --- |
| 256 KB + 1 byte refused, Save stays disabled | pass |
| 256 KB saved and downloaded, compared with `cmp` | identical |
| Access to the destination | owned by `TransferPicker` only, `persisted=0x0`, gone after the download. The vault folder's access unchanged |
| Name taken in another letter case | refused, first copy unchanged |
| Picker's Downloads shortcut | refused with a message; the same file through internal storage accepted |
| Away over 30 seconds with the folder picker open, then an answer | locked, nothing written, access ended |
| Away over 30 seconds at the name dialog | locked, nothing written, access ended |
| Process ended with the picker open, then an answer | unlock screen, no crash, nothing written |
| Android vault downloaded on desktop (256 KB and 11 bytes) | identical |
| Desktop vault downloaded on Android (200,001 bytes, name with a space) | identical |
| Save after the transfers | works without picking the folder again |

## Found and fixed

- **Saving a file failed on Android.** An app may lock 64 KB of memory there, and `memseal.Box.Use`
  gave up when it could not lock the opened file. It now falls back to ordinary memory that is zeroed
  after use, as `WithLocked` already did. A secret text of 64 KB was affected too.
  `TestMemseal_BeyondTheLockLimit` pins it and was run on the emulator.
- **The fyne tool refuses a manifest with a second activity.** `scripts/apk-relink.sh` adds
  `scripts/android/activity.xml`, and `make apk-check` fails if the activity is missing or open to
  other apps.

## Missing evidence

- A lock in the middle of a write on the device: the write is too short to hit by hand. The headless
  tests cover it on desktop storage.
- A document provider that renames, an SD card, and a folder whose access is withdrawn while open.
- Physical phones, Android versions other than 15, and Windows and Linux desktops in person.
