# Secret Text

**Date** 2026-12-30 · **Task** T044 · **Machines** macOS 14.7.2 (Apple M3 Pro), disposable Android 15
(API 35) arm64 emulator with a target SDK 35 build

| Check | Desktop | Android |
| --- | --- | --- |
| Save, lock, reopen: every sample byte for byte (`TestSecretText_ExactRoundTrip`) | pass | pass: tab, NBSP, emoji with joiner, CJK, CRLF and trailing space pasted, saved, and read back on desktop |
| 1 byte, 4 KB, 64 KB, one byte over | pass | shared code, sizes not repeated on the device |
| Masked at first, Show, Hide, cleared on save, cancel and lock | pass | pass |
| Long masked text | covered instead of dots | same |
| Copy with timer, lock and quit | pass (`TestDesktop_*`) | **off**, see below |
| No system copy or cut from the field | pass | shared code, the long-press menu was not opened |
| Upgrade question on a version 1 vault | pass | the dialog is shared, Save as a copy not repeated on the device |

## Android keyboard

Read with `dumpsys input_method` and by tapping the keys on the screen:

- a masked and a shown secret field both ask for a password keyboard with no suggestions;
- `IME_FLAG_NO_PERSONALIZED_LEARNING` is set for every field;
- Enter adds a line in a secret text; deleting, typing after Show and typing twice in a row neither
  lose nor repeat a character.

Two problems were found and fixed on the way. The keyboard field that Fyne makes drops tabs and
emoji, so `SecureInput` takes its place. A masked field of 64 KB drew one dot per character on every
line and took over a second per key, so long texts are covered while masked.

## Clipboard gate on Android: failed

T004 found that an app in the background can neither read nor recognize its own clip
([platforms](platforms.md)). `Clipboard.Guarded()` is false on Android, the usecase refuses the copy,
and the details screen says why. T040 stays open. This is a release decision: ship without Copy for
Secret Text on Android, or find another mechanism.

## Missing evidence

- Any physical phone and every Android version but 15.
- Emoji typed directly from an on-screen keyboard; only pasted ones were checked.
- Windows and Linux desktops: covered by headless tests only.
