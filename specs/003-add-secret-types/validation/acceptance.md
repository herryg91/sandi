# Acceptance

**Date** 2026-12-30 · **Task** T080

T080 stays open. Everything below was run by the implementer or by tests. No first-time user took part, and no
physical phone and no Windows machine was used.

## Stories

| Scenario | macOS, headless window | Linux container | Android 15 emulator |
| --- | --- | --- | --- |
| Login and upgrade | pass ([compatibility](compatibility.md)) | login tests pass | covered by tests of shared code only |
| Text | pass ([text](text.md)) | domain and storage tests pass | pass, but Copy is off |
| File | pass ([files](files.md)) | domain and storage tests pass | pass |
| Portability | pass, both versions | domain and storage tests pass | vaults with files carried to and from desktop: identical |
| Protection | pass | process memory test passes 5 of 5 | lock while a picker is open or the app is away: pass |
| Layout, keyboard, labels | pass | pass, also through AT-SPI | on-screen keyboard and TalkBack: pass |

The real window was also opened on macOS and in the Linux container to read the screen reader tree.
The app was not walked through by hand on any desktop. The APK asks for no network permission, but networking
was not switched off on the test machines.

## Success criteria

| Criterion | State |
| --- | --- |
| SC-001 First-time users | **not tested** |
| SC-002 Exact texts and files | texts: pass on desktop at every sample size. Files: pass on desktop at 1 and 262,144 bytes; between desktop and emulator at 262,144, 200,001 and 11 bytes. **1 byte between devices was not tried**, and texts cannot be copied on Android |
| SC-003 No partial entries, no files after a stop | pass in `TestSecretFile_*`, `TestTransfer_*`, `TestCrash_*`; on the emulator for the two locks before the file is made |
| SC-004 Old samples, old app, search time | pass on a laptop. **Mid-range phone not tested** |

## Controlled failures

Wrong password, damage, unknown versions, capacity, refused rename, killed saves and upgrades, conflicts,
short reads, taken names, links and failed cleanup run as automated tests with injected faults. A really full
disk was not used: the full-storage case is an injected `ENOSPC`.

## Missing evidence

This records the original coverage. As of 2027-01-01 Windows verification is deferred and
dedicated screen reader checks are outside the scope of T080.

- One first-time user per platform (SC-001).
- A physical phone, and any Android version but 15.
- Windows in person: transfers, layout, Narrator. CI builds it and runs the tests.
- VoiceOver itself, and a Linux desktop in person.
- An SD card, a provider that renames, access withdrawn while a vault is open, a lock in the middle of a write
  on the device.
