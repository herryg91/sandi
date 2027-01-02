# Android

**Why**: [plan.md, spike results](../../specs/001-vault-basics/plan.md) · [research R8, R12](../../specs/001-vault-basics/research.md) · spec FR-002a, FR-003a, FR-016, FR-027

The Android app is the same Go program as the desktop app, built with the fyne tool. Six things
differ: where the vault can live, how it is saved, the clipboard, the secure window, the keyboard, and how
files and screen readers are reached. The rest
(encryption, sealing, screens, usecases) is shared.

## Where the vault lives

- **Internal storage, SD card or Google Drive** through the system folder picker. Drive must
  expose a tree with persistent read and write access and allow file creation. A single-file
  grant is insufficient. Other cloud providers and shortcuts remain unsupported.
- **The user picks a folder, not a file**, through Android's folder picker. Saving needs the
  folder, for the `.tmp` and `.bak` next to the vault. Right after the pick, Sandi takes a read
  and write **folder grant** that lasts across restarts (Fyne's picker keeps only read access).
- **A local location** is a document URI inside that folder:
  `content://com.android.externalstorage.documents/tree/<folder id>/document/<document id>`. The
  document id of local storage is a path, `primary:Documents/Passwords.sandi`, so `saf` builds a
  file's location, its siblings and its folder from text, and `saf.Readable` turns it into
  "Internal storage › Documents › Passwords.sandi" for the screens (FR-003a).

- **Drive** uses opaque document IDs. Sandi remembers the granted tree and file name as
  `content://com.google.android.apps.docs.storage/tree/<tree id>/vault/<name>`. This is an
  internal reference. Each operation lists the tree to find the actual document URI.
  A rename may return a new ID. The folder label is cached in memory for display.
  Secret file transfers still use local storage only.

## Saving

`filestore.Android` saves with the journal described in [save](../howitwork/save.md): write
`.tmp`, delete `.bak`, rename the vault to `.bak`, rename `.tmp` to the vault, checking the name
after every step. Reading the vault first finishes a save that stopped after step 3. The journal
itself (`filestore/journal.go`) has no build tag and is tested on desktop against a fake folder.

For Drive, `filestore/drive.go` checks for duplicate names, waits for newly written documents
to appear with rename and delete support, and checks the encrypted bytes before rotating the
vault and after publication. It also waits until a deleted `.bak` has left the listing. A partial
listing or ambiguous identity stops a save. A read needs only the vault's own name to be unique.
A pre-existing temporary file beside the vault might belong to another device, so Sandi leaves
it in place. Wait for Drive to finish syncing. If the temporary file remains, preserve it in
a separate folder before retrying. A successful save confirms what the Android provider can
read back. Only Drive can report when the remote upload finishes.

When a Drive save fails, `settle` looks at the folder once more. If the new version is in place,
because it was listed late or another device finished the save from the `.tmp`, the save counts as
done. If the old vault is in place, the save removes its own `.tmp`, so the next one can start. If
there is no vault, the `.tmp` stays, and the next read finishes the save. An app that is killed
during the upload can still leave a `.tmp` that has to be moved by hand.

Listing and reading a Drive folder can take seconds. Choosing a folder, opening a vault, saving and
unlocking run off the UI thread. The check of the last vault at launch still runs before the
first screen, so a slow Drive delays the start.

## Clipboard and secure window

- [Clipboard](../howitwork/clipboard.md#android): sensitive clips, a timer plus an alarm (exact
  below Android 12, inexact from Android 12 on), an unconditional clear.
- The window has `FLAG_SECURE`: screenshots and screen recordings are black and the recent-apps
  preview is blank (FR-027). It is set through the NDK (`ANativeActivity_setWindowFlags`), with
  the `ANativeActivity` read from `NativeActivity.mNativeHandle`, and set again every time the app
  returns to the foreground, because Android makes a new window after a rotation.

## Java classes

The fyne tool compiles no Java, so `scripts/apk-relink.sh` adds the classes in `scripts/android`:

| Class | What it does |
|---|---|
| `BackupProvider` | Serves one encrypted snapshot to the app chosen in Share |
| `SecureInput` | The hidden field that the keyboard types into: exact text, password mode, no learning, nothing for accessibility services. Tells Fyne when the keyboard comes or goes ([sealing](../howitwork/sealing.md#copies-outside-sandis-control)) |
| `TransferPicker` | A private activity that opens the system's file or folder picker and holds its one-time access ([files in and out](../howitwork/file-transfer.md)) |
| `ScreenReader` | One empty view over each thing on screen, for TalkBack ([screen readers](../howitwork/screen-readers.md)) |

The fyne tool also refuses a manifest with a second activity. `TransferPicker`'s entry is in
`scripts/android/activity.xml` and goes into the manifest at the relink.

## Packages

| Package | What it does |
|---|---|
| `internal/pkg/androidx` | The JNI bridge: `Run` calls Java on a JVM thread through `driver.RunNative`; `J` calls methods and makes strings and byte arrays. Keeps its own reference to the application context, because Fyne replaces its activity reference on every resume. `SecureWindow` |
| `internal/pkg/saf` | `location.go` (all platforms): locations, siblings, readable paths. `saf_android.go`: folder grant, list, create, rename, delete, read, rewrite |
| `internal/pkg/filestore` | `journal.go` (all platforms), `android.go`: the `Store` on Android |
| `internal/pkg/clipboard` | `android.go`: the Android clipboard |
| `internal/ui` | `platform_android.go`: no default folder, the folder check, Open vault by folder, the secure window |
| `main` | `platform_android.go`: the Android store and clipboard |

## Backup

The active vault is read through its existing SAF grant. Save to device writes
a pending MediaStore Downloads item on Android 10 and later, verifies it, then
publishes it in Downloads → Sandi. Share serves a private snapshot through the
non-exported BackupProvider and a one-URI read grant. See [the backup mechanism](../howitwork/backup.md).

## Build and permissions

- `make apk` builds a test APK for arm64, `make release-android` one signed APK per CPU type,
  arm64 and arm ([build](build.md)). The native code is compressed in the APK: a test APK for
  arm64 is about 17 MB, and a release APK, without debug info, is smaller.
- **Relink.** The fyne tool builds the code (`classes.dex`, `lib/`) but writes target SDK 29 and
  its own resource table, which launchers on recent Android cannot read: the app showed Android's
  robot icon and the name `org.golang.app.GoNativeActivity`. `scripts/apk-relink.sh` keeps only the
  code, compiles the Java classes with javac and merges them with SDK d8. It links the repository's `AndroidManifest.xml`, the app icon (`@mipmap/icon`) and the target SDK with `aapt2`. The fyne tool refuses `android:icon` and
  `uses-sdk` in the manifest, so the script adds the icon and `aapt2` the SDK versions.
- **App icon.** Android 8 and later use the adaptive icon in `scripts/android/res`: a dark
  background that fills the launcher's shape, and the shield inside the 66 dp safe zone so that no
  shape cuts it. Android 5 to 7 use `Icon.png`. With `Icon.png` alone, launchers shrank it and put
  it on a white shape.
- **Target SDK 35** (`TARGET_SDK`), minimum SDK 21. Play Protect warns at install ("built for an
  older version of Android and doesn't include the latest privacy protections") about an app whose
  target SDK is more than two below the newest Android; that is what target SDK 29 did. Linking
  needs the `android.jar` of an installed SDK platform (`ANDROID_JAR`, default: the newest).
- The native code is built for 16 KB memory pages (`-z max-page-size=16384`), which newer phones
  use; with 4 KB pages Android 15 and later warn or run the app in a compatibility mode.
- The APK declares **no permissions**. `make apk-check` fails if one appears, if the target SDK is
  not `TARGET_SDK`, if the app name or icon is missing, or if the APK is debuggable. Without the
  `INTERNET` permission the system blocks every network socket.
- Without a permission, an app that targets SDK 31 or later may not set an exact alarm, so from
  Android 12 on the clipboard alarm is inexact ([clipboard](../howitwork/clipboard.md#android)).
- `android:allowBackup="false"` keeps the app's data out of Android backups. The fyne tool
  refuses `android:fullBackupContent`, so the manifest does not have it.

## Testing on an emulator

- `make emulator` starts the emulator and waits until it has booted; `make apk apk-install`
  builds a test APK, installs it and opens Sandi. `AVD=<name>` picks another emulator.
- A test APK is signed with the debug key, `~/.android/debug.keystore` (`DEBUG_KEYSTORE`), the one
  Android Studio uses; `make apk` makes it if it is missing. A release APK is signed with another
  key, and APKs built before the relink were signed with the fyne tool's own debug key, so Android
  refuses one over the other: uninstall Sandi first (`adb uninstall io.github.herryg91.sandi`),
  which deletes the app's settings but not the vault files.
- Screenshots of the real app are black (the secure window). To look at the screens during a
  manual test, build once with `secureWindow` doing nothing, and never commit that change.
- `adb shell input text` typed into a Fyne field can come out doubled; the on-screen keyboard
  types correctly. Type the test master password the same way every time, or tap the keys.

## Limits

- Testing covered the Android 15 emulator and the maintainer's own Android phone.
  Unlock time on a mid-range phone (SC-003) still needs to be measured.
- **Only a short secret text on one line can be copied on Android.** On Android 15 the clipboard could not be proven
  to clear on time while another app is in front ([clipboard](../howitwork/clipboard.md)).
- Fyne reads how much room the keyboard takes only when the layout changes, and from Android 15 on the keyboard changes no layout.
  `SecureInput` therefore makes Fyne read it again each time the keyboard comes or goes, and `Page` scrolls the field in use into view.
  It calls Fyne's private method `updateLayout`: check it with every new Fyne version.
- Fyne gives a field the focus, and so opens the keyboard, when the finger touches it, and gives a movement that starts there to the
  scroll inside the field. In Sandi a field takes the focus when a tap ends (`Entry.TouchDown`), and `fieldDrag` hands the movement
  to the page. Notes with more text to show that way scroll first.
- Fyne opens the on-screen keyboard for anything that has the focus, also a button, and the next tap then only
  closes the keyboard. So on Android Sandi gives the focus to text fields only (`focusButton` in `internal/ui`).
- `mNativeHandle` is a non-SDK field. Android 15 allows it at target SDK 35 (the window has
  `FLAG_SECURE` on the emulator); check it on every new Android release and every new target SDK.
- Target SDK 35 was tested on the Android 15 emulator: icon and name in the launcher, the screens
  inside the system bars, creating and saving a vault in a picked folder, copying with the alarm.
- Direct Drive access depends on the installed provider. Automated tests use simulated folders.
  When folder access is unavailable, use a local vault and **Share backup**.
