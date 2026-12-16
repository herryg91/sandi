# Android

**Why**: [plan.md, spike results](../../specs/001-vault-basics/plan.md) · [research R8, R12](../../specs/001-vault-basics/research.md) · spec FR-002a, FR-003a, FR-016, FR-027

The Android app is the same Go program as the desktop app, built with the fyne tool. Four things
differ: where the vault can live, how it is saved, the clipboard, and the secure window. The rest
(encryption, sealing, screens, usecases) is shared.

## Where the vault lives

- **On the phone's own storage only**, for now: internal storage or an SD card (FR-002a). A
  folder from another app, such as Dropbox, is refused with a message that says to copy the file
  to Google Drive or Dropbox by hand. Google Drive offers apps no folders at all; Dropbox works
  but needs more work, as the spike found.
- **The user picks a folder, not a file**, through Android's folder picker. Saving needs the
  folder, for the `.tmp` and `.bak` next to the vault. Right after the pick, Sandi takes a read
  and write **folder grant** that lasts across restarts (Fyne's picker keeps only read access).
- **A location** is a document URI inside that folder:
  `content://com.android.externalstorage.documents/tree/<folder id>/document/<document id>`. The
  document id of local storage is a path, `primary:Documents/Passwords.sandi`, so `saf` builds a
  file's location, its siblings and its folder from text, and `saf.Readable` turns it into
  "Internal storage › Documents › Passwords.sandi" for the screens (FR-003a).

## Saving

`filestore.Android` saves with the journal described in [save](../howitwork/save.md): write
`.tmp`, delete `.bak`, rename the vault to `.bak`, rename `.tmp` to the vault, checking the name
after every step. Reading the vault first finishes a save that stopped after step 3. The journal
itself (`filestore/journal.go`) has no build tag and is tested on desktop against a fake folder.

## Clipboard and secure window

- [Clipboard](../howitwork/clipboard.md#android): sensitive clips, a timer plus an exact alarm,
  an unconditional clear.
- The window has `FLAG_SECURE`: screenshots and screen recordings are black and the recent-apps
  preview is blank (FR-027). It is set through the NDK (`ANativeActivity_setWindowFlags`), with
  the `ANativeActivity` read from `NativeActivity.mNativeHandle`, and set again every time the app
  returns to the foreground, because Android makes a new window after a rotation.

## Packages

| Package | What it does |
|---|---|
| `internal/pkg/androidx` | The JNI bridge: `Run` calls Java on a JVM thread through `driver.RunNative`; `J` calls methods and makes strings and byte arrays. Keeps its own reference to the application context, because Fyne replaces its activity reference on every resume. `SecureWindow` |
| `internal/pkg/saf` | `location.go` (all platforms): locations, siblings, readable paths. `saf_android.go`: folder grant, list, create, rename, delete, read, rewrite |
| `internal/pkg/filestore` | `journal.go` (all platforms), `android.go`: the `Store` on Android |
| `internal/pkg/clipboard` | `android.go`: the Android clipboard |
| `internal/ui` | `platform_android.go`: no default folder, the folder check, Open vault by folder, the secure window |
| `main` | `platform_android.go`: the Android store and clipboard |

## Build and permissions

- `make apk` builds a test APK for arm64, `make release-android` one signed APK per CPU type,
  arm64 and arm ([build](build.md)). Without debug info and with one CPU type each, a release APK
  is about 26–27 MB; a debug APK with all four types is about 128 MB.
- The APK declares **no permissions**; `make apk-check` fails if one appears. Without the
  `INTERNET` permission the system blocks every network socket.
- The fyne tool writes target SDK 29 into the APK. The exact clipboard alarm needs no permission
  only below SDK 31.
- `android:allowBackup="false"` keeps the app's data out of Android backups. The fyne tool
  refuses `android:fullBackupContent`, so the manifest does not have it.

## Testing on an emulator

- `make emulator` starts the emulator and waits until it has booted; `make apk apk-install`
  builds a test APK, installs it and opens Sandi. `AVD=<name>` picks another emulator.
- A release APK is signed with another key than a test APK, so Android refuses one over the
  other: uninstall Sandi first (`adb uninstall io.github.herryg91.sandi`), which deletes the
  app's settings but not the vault files.
- Screenshots of the real app are black (the secure window). To look at the screens during a
  manual test, build once with `secureWindow` doing nothing, and never commit that change.
- `adb shell input text` typed into a Fyne field can come out doubled; the on-screen keyboard
  types correctly. Type the test master password the same way every time, or tap the keys.

## Limits

- Tested on the Android 15 emulator only. A test on a physical phone, and the unlock time on a
  mid-range phone (SC-003), are still to do.
- `mNativeHandle` is a non-SDK field. Android 15 allows it at target SDK 29; check it on every
  new Android release.
- A vault on Google Drive or Dropbox is copied to and from the phone by hand.
