# Compatibility and screen readers

**Date** 2026-12-30 · **Tasks** T066–T075 · **Machine** macOS 14.7.2, Apple M3 Pro

VoiceOver and Narrator were not run. As of 2027-01-01 these checks are outside the scope of T075.

## Previous-release sample

The T003 sample, made by the code of tag `v0.2.3`, opened as a duplicate in the new app through its headless
window. "Old app" is the same `v0.2.3` code, which lists every field and setting of a file.

| Step | Result |
| --- | --- |
| Open in the new app | the file is not changed by one byte |
| Edit one login, open in the old app | opens, version 1. The other two entries, their empty fields, dates and the settings are the same |
| Add a secret text and agree to the upgrade | version 2. The old app answers "needs a newer version" |
| Save again, then open the kept copy in the old app | one kept copy, identical to the last version 1 file, opens with all entries |
| Unsafe folder: Save as a copy | the copy is version 2. The original is not changed and the old app opens it |

The script edited Demo Application instead of the Demo Portal that the quickstart names. The check is the same.

## Automated

| Area | Tests |
| --- | --- |
| Login fields, generator, owners, search | `login_test.go` in the vault domain and in `safekeeping` |
| Form, keyboard focus, recycled rows, labels | `TestLogin*`, `TestSideLeak_Accessibility` |
| Dated backup of both versions | `TestTypedBackup_*`, `TestBackupKeepsVersion` |
| Conflicts, refused upgrade, delete and cancel | `TestTypedConflict_*` |

## Screen readers

Fyne 2.8.4 has bridges for macOS, Windows and Android behind a build tag. On macOS it keeps old elements,
so titles stayed readable after a lock, and presses do nothing. On Android its views cannot be clicked.
Linux has none. Sandi therefore has its own bridges in `internal/pkg/a11y` and uses Fyne's only on Windows.
`accessibility_linux.go`, named in T073, became `accessibility_native.go` and that package.

| Reader | How it was checked | Result |
| --- | --- | --- |
| TalkBack, Android 15 emulator | switched on; explore by touch and double tap | reads rows, buttons and fields at the right place; opens Settings and an entry, locks, opens the keyboard |
| Orca 48.1, Debian 13 container | speech log while tabbing and typing; AT-SPI client for the tree and presses | speaks names and types; typed characters of a secret field are not spoken; the tree is replaced after a lock |
| VoiceOver, macOS | the native elements were read and pressed from inside the process | names, roles, frames, focus and presses correct, old elements gone. **VoiceOver itself was not started** |
| Narrator, Windows | compiled with the tag, `go vet` | **not run** |

After these runs notes were taken out of the labels too. That change is covered by
`TestSideLeak_Accessibility` and was not repeated with a reader.

## Known limits

- The desktop folder and file dialogs are Fyne's and cannot be read by any screen reader.
- What is scrolled out of view is not listed. Revealed secrets and notes are not read out.
