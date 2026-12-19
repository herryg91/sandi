# Validate Vault Backup

[Plan](plan.md) · [Acceptance criteria](spec.md) · [File contract](contracts/backup.md) · [Share contract](contracts/android-share.md)

## Review now

Review the [stories and acceptance criteria](mockups/overview.html) or open
[the interactive preview](mockups/requirements.html) in a browser. Try desktop
Save backup as… and Android Share backup. Under Preview options disable Drive and
repeat with Save to device. The preview uses sample data and performs no file I/O
or uploads. The remaining checks require the implemented feature.

## Prepare an isolated test

Use [the repository setup](../../CONTRIBUTING.md), the pinned Go toolchain and Fyne
build dependencies. For Android use a test device, the Android SDK, NDK, JDK,
build-tools including d8, Fyne packaging tool and adb. Use only synthetic entries
and a throwaway password. Use a dedicated test account for any remote trial.

Run from the repository root in a disposable checkout.

```sh
go version
go mod verify
make test test-crypto test-threats test-crash
make lint nonet licenses-check notices-check
go test -race ./internal/domain/vault/... ./internal/usecase/... ./internal/pkg/filestore/... ./tests
make bench
make run
```

On the Android build host, with one disposable device attached, run

```sh
make apk
make apk-check APK=Sandi.apk
make apk-install
```

Expect an installable APK with the provider, the original activity and no requested
permissions. Repeat the manifest and DEX checks for the release variant in the
release pipeline. Check no connections originate from Sandi, including during
Share. Account for network traffic from the external recipient separately.

Create a vault with synthetic entries A and B and non-default settings. Save
twice so a previous version exists. Record the working file and previous version
digests, path and last-used selection. Use a new empty directory for each run.

## Scenarios

| Check | Actions | Pass condition |
| --- | --- | --- |
| Desktop without Drive | On each of macOS, Windows and Linux, disconnect networking and save to a local folder. Repeat in the same minute. | Two complete files with distinct names match the source digest. Actual paths and browser guidance are available. |
| Desktop upload | Reconnect. Upload a test copy via the browser, download on Android and disconnect. Repeat via an available sync client. | Both downloaded copies match the original saved version. Sandi claimed only the local save. Record unavailable client routes separately. |
| Unsupported or disconnected folder | Try a writable synced volume without exclusive publication, then a disconnected one. Retry locally. | Explain the limitation and offer local save plus browser upload. No replacement, partial final file or false success. |
| Android Share | On a physical phone select Drive, choose a test destination and verify in Drive. Download on each desktop system. | Each download matches the original file. Only the receiver reports upload completion. |
| Android local | Remove the receiver from the test setup, go offline and save twice to Downloads → Sandi. Repeat with a full test volume. | Android reports both actual names. Local save works independently. Failure leaves existing files intact and allows retry. |
| Use later | In all six directions, change A, remove B and add C in the source after backup. Duplicate the downloaded archive, open the duplicate offline, edit and restart. | A and B and all saved settings match the earlier state. C is absent. The duplicate is remembered. The archive and later source state remain unchanged. |
| Failed open | Try a wrong password, then a deliberately corrupted duplicate. | Ordinary unlock error, no exposed contents, no change to last successful selection. |

Check the working path, last-used selection, source and previous version immediately
after every backup attempt, before editing or intentionally opening a different copy.

## Failure and security tests

- Let BeginLocal return, keep the picker open and confirm later. Verify exactly
  one successful save. Repeat with dismissal, a picker error and an old callback
  arriving during a newer request. Only the matching request may be cleared.
- Force two confirmed name collisions, then success. Expect one complete file
  from the same snapshot. Repeat with cancellation between attempts, all candidates
  occupied and an uncertain move. No retry after cancellation, success or uncertainty.
- Vary wall time in both directions and change time zone on a test emulator.
  Simulate sleep and process death. With a valid grant, age 3,599,999 ms is eligible
  and 3,600,000 ms is expired. Fail closed on reboot, missing boot evidence and
  invalid readings. Local backup remains available.
- In the CI Android job check both the relinked and final test APK. In an isolated
  negative test, verify `make apk-check` rejects an APK requesting INTERNET and
  fails when manifest inspection fails. Never ship the negative fixture.

- Exercise a dirty Settings draft, retained failed save, pending conflict, source
  deletion or replacement, oversized input, stale picker response and repeated tap.
  Assert zero publications and no chooser launch. Test lock and re-unlock at the
  same path before a delayed callback, including after 30 seconds in background.
- With controllable fakes, pause reads, writes and publication. Lock must still
  complete. Simulate a crash before and after each stage. Race another writer
  against the same filename. Include existing files, symlinks, the working file,
  its previous version and unrelated temporary files. Verify no old bytes change.
- Test a second Android app with no grant, then a selected test receiver. Attempt
  write, enumeration, malformed URI, expired token, duplicate read and delayed read
  after lock or process recreation. Check returned name, size and exact contents.
  Verify an earlier URI never returns newer bytes. Check cleanup and cache eviction.
- Cancel before selection, cancel inside the receiver and return after auto-lock.
  No upload claim or session revival. Check logs, errors, intents and staging
  files for synthetic plaintext markers. Review Android glue and both DEX builds.
- Run existing CI vulnerability and license checks plus a secret/logging scan.
  Capture any failure with synthetic evidence only.

## Record results

Use one row per platform, device, version and route. Record elapsed time, expected
and actual outcome, digest match, unchanged working files and upload evidence.
Mark blocked or unavailable routes explicitly. A local run cannot establish Drive
compatibility. For the user trials follow [SC-001 and SC-004](spec.md#success-criteria)
with ten first-time testers per OS. Exclude transfer time. Record laptop benchmarks
and phone unlock/search timings against the [plan](plan.md#technical-context).
