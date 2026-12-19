# Research: Vault Basics (MVP)

**Plan**: [plan.md](plan.md) · **Spec**: [spec.md](spec.md) · **Date**: 2026-12-15

Each item records a decision, why it was chosen, and what else was considered. Items marked
**verified** were checked against the real modules (Fyne v2.8.4, fyne.io/tools v1.7.5,
golang.org/x/crypto v0.61.0) in a throwaway probe program, not taken from memory.

## R1. Go version

- **Decision (2026-12-15, owner)**: Go **1.26** (`go1.26.5`). `go.mod` declares `go 1.26.0` and
  `toolchain go1.26.5`, so every contributor and CI builds with the same compiler.
- **Rationale**:
  - It is the toolchain the owner already has installed.
  - Go 1.26 is still supported: it gets security fixes until Go 1.28 is released.
  - Every dependency builds with it: `golang.org/x/crypto` v0.61.0 and `golang.org/x/sys` need
    `go 1.26.0`; Fyne v2.8.4 and fyne.io/tools v1.7.5 need `go 1.22.0` (checked in their
    `go.mod`).
  - A pinned toolchain is also part of reproducible builds (R17).
- **Deviation**: the constitution asks for the latest stable Go at plan time, which is 1.27
  (go1.27.5). Recorded in plan.md, Complexity Tracking.
- **Alternatives**: Go 1.27.5, the latest stable release (rejected by the owner for now; moving up
  is a one-line `go.mod` change).
- **Toolchain follow-up (2026-12-19, owner)**: Use Go 1.27.5 for builds and CI.
  This supersedes the original Go 1.26 decision.

## R2. UI toolkit: Fyne v2.8.4 (verified)

- **Decision**: `fyne.io/fyne/v2` **v2.8.4**, packaged with `fyne.io/tools/cmd/fyne` **v1.7.5**.
- **Verified in the probe**:
  - `widget.NewPasswordEntry()` reports `mobile.PasswordKeyboard` on Android, so the soft keyboard
    does not learn or suggest its input (FR-028).
  - `App.Lifecycle().SetOnExitedForeground / SetOnEnteredForeground` exist (Android background
    lock, FR-021).
  - `App.Clipboard()` exists for desktop copy.
  - `driver.RunNative` with `driver.AndroidContext{VM, Env, Ctx}` exists, so Android-only calls
    (secure window, sensitive clips, missing SAF operations) can be made through JNI.
  - The Android folder picker uses `ACTION_OPEN_DOCUMENT_TREE` and calls
    `takePersistableUriPermission`, and writes go through `ContentResolver.openOutputStream`.
- **Rationale**: Fyne is the toolkit the constitution names, and v2.8.4 is the latest stable release.
- **Alternatives**: none; the toolkit is fixed by the constitution.

## R3. Networking code inside Fyne (verified) → `netguard` + an edge-based CI check

**Finding.** The import graph of any Fyne app contains `net`, `net/http` and `crypto/tls` on every
platform:

| Importer | Imports | Why |
|---|---|---|
| `fyne.io/fyne/v2` (root) | `net/http` | `LoadResourceFromURLString` calls `http.Get` |
| `fyne.io/fyne/v2/internal/repository` | `net/http` | the `http`/`https` URI repository, registered by `app.New()` |
| `fyne.io/fyne/v2/storage/repository` | `net` | URI parsing helpers |
| `github.com/godbus/dbus/v5` (Linux/BSD only) | `net` | D-Bus over a local Unix socket, used for XDG portals |
| `golang.org/x/sys/windows` (Windows only) | `net` | socket types in its Winsock wrappers; Sandi calls only its security, memory and `user32` functions (found when the Windows packages were written) |

So the constitution's first check ("fail if `go list -deps` contains `net` or `net/http`")
would fail on day one. The constitution allows an exception only where the UI toolkit needs the
package without opening connections and the plan documents why. This is that record.

- **Decision**:
  1. **`internal/pkg/netguard`**, called first in `main.go`, replaces `http.DefaultTransport`
     and `http.DefaultClient.Transport` with a transport that always fails with
     `network disabled`. All of Fyne's HTTP calls (`http.Get`, `http.Head`) go through the
     default client, so they fail closed even if a `http(s)://` URI ever reached them.
  2. **Lint bans** (`forbidigo`) in our code: `fyne.LoadResourceFromURLString`,
     `App.OpenURL`, `widget.NewHyperlink*`, `storage.ParseURI` outside `internal/pkg/filestore`,
     and any import of `net`, `net/*` (except `net/url`), `crypto/tls`.
  3. **CI check by import edge** (`scripts/nonet`): for each of darwin, windows, linux and
     android, list every edge *importer → networking package* and fail on any edge not in the
     allow-list above. A new dependency, or our own code, that reaches the network fails the
     build, while Fyne's known edges pass.
  4. **Android**: the OS blocks network access because the manifest has no `INTERNET`
     permission (R15).
  5. **Runtime proof for SC-005**: one full UI test session per platform under a network monitor
     (Linux `strace -f -e trace=network` shows only `AF_UNIX`; macOS `nettop`; Android: no
     permission), recorded in `quickstart.md`.
- **Rationale**: These five layers together meet Principle I without forking the toolkit.
- **Alternatives**: forking Fyne to remove the HTTP repository (heavy to maintain, still leaves
  godbus); build tags (Fyne has none for this).

## R4. Vault cryptography

- **Decision**:
  - KDF: Argon2id v1.3 (`golang.org/x/crypto/argon2.IDKey`), **64 MiB, 3 iterations,
    parallelism 4**, 32-byte random salt, 32-byte key.
  - Cipher: **XChaCha20-Poly1305** (`golang.org/x/crypto/chacha20poly1305.NewX`) with a 24-byte
    random nonce. The whole plaintext header is the AAD.
  - **Bounds on open**: before running the KDF, the app checks memory 64 MiB–1 GiB, iterations
    3–32 and parallelism 1–4. A header outside these bounds gets the same
    `wrong password or damaged` error. This blocks both downgrade attacks (parameters below the
    floor) and denial-of-service attacks (huge parameters).
- **Rationale**:
  - The parameters are the constitution's floor. A vault is opened on both laptop and phone, so
    it must unlock within 2 s on a mid-range phone (SC-003). A laptop then unlocks in about
    0.2–0.4 s, below the 0.5–1 s *SHOULD*. That is an acceptable trade: the phone is the binding
    constraint.
  - `BenchmarkUnlock` measures the laptop. An Android timing build on a reference phone measures
    the phone. If the phone unlocks in under 1 s, iterations are raised for new vaults.
  - XChaCha20's 24-byte nonce is safe to pick at random on every save, and it is constant-time in
    software on phones without AES instructions.
- **Measured on Android** (T104, 2026-12-16): the Android 15 arm64 emulator on an Apple Silicon
  Mac unlocks in under 0.7 s, screen included. An emulator on a laptop is not a mid-range phone,
  so the iterations stay as they are; the reference phone measurement is still to do.
- **Alternatives**: AES-256-GCM (also allowed; its 12-byte random nonce has a smaller safety
  margin and depends on hardware AES for constant time).

## R5. A fresh salt on every save means the master password is needed while unlocked

- **Finding**: The constitution requires a fresh salt and nonce on **every save**. A new salt means
  running Argon2id again, which needs the master password. A derived key cannot be reused.
- **Decision**:
  - The master password is held **sealed** (R6) for as long as the vault is unlocked, and zeroed
    when it locks.
  - Each save runs the KDF in a background goroutine: about 0.3 s on a laptop, up to 2 s on a
    phone. The UI shows "Saving…" and disables further edits until the save finishes.
  - Saves are serialized.
- **Rationale**: This follows Principle IV as written.
- **Alternatives**:
  - Keep the derived key and change only the nonce per save. This makes saves instant, but needs
    a constitution amendment: "a fresh salt when the master password changes".
  - The decision is left to the owner. This plan follows the current text.

## R6. A second layer in memory: sealed secrets (answers "can everything be scraped after unlock?")

- **Decision**:
  - On unlock, a random 32-byte **session key** is created. It lives in memory only, is not
    derived from the master password, and is never written to disk.
  - Right after the file is decrypted, each entry's **password** and **notes**, and the master
    password itself, are re-encrypted with XChaCha20-Poly1305 under the session key. Each field
    gets its own random nonce.
  - Each sealed value is **bound to its owner**: the entry ID and the field name are the AEAD's
    associated data. A sealed value moved to another entry or field does not open. A bug that
    would show the wrong entry's password fails with an error instead.
  - The decrypted file buffer is then zeroed.
  - Only title, URL and username stay readable in memory, because the list and search need them.
  - Reveal, Copy and Save open **one field at a time**. The caller zeroes the plaintext right
    after use.
  - Lock zeroes the session key.
  - At start the process is hardened, so other programs cannot read its memory and the session
    key and opened fields never reach swap or a core dump (R21).
- **What it protects against**: memory dumps, crash reports, swap and hibernation files, and
  untargeted memory scraping. In these cases a password is in plaintext for milliseconds, not for
  the whole session.
- **What it cannot protect against** (stated in the threat model): an attacker who controls the
  OS or can debug the process can read the session key and open every field. Principle III's
  threat model already excludes a compromised OS. R21 narrows who can debug the process.
- **Alternatives**:
  - Ask for the master password again before every Reveal. This is stronger, but changes the UX
    the spec describes. It is a candidate setting for later.
  - Keep everything decrypted (rejected: one scrape gets everything).

## R7. Payload encoding: our own length-prefixed binary, not JSON

- **Decision**: The decrypted payload is a simple length-prefixed binary layout
  ([contracts/vault-format.md](contracts/vault-format.md)). Secret fields are decoded into
  `[]byte` slices that are sealed (R6) and then zeroed.
- **Rationale**: `encoding/json` and `encoding/gob` decode into `string`, which cannot be zeroed,
  and copy data through reflection. A fixed layout is small, auditable and easy to fuzz.
- **Alternatives**: JSON (strings), protobuf (a new dependency and string fields), CBOR (a new
  dependency).

## R8. File access and atomic save

**Desktop** (`internal/pkg/filestore`, using the `os` package):

1. Write the new bytes to `.<name>.tmp-<random>` in the same folder, then `fsync` and close.
2. Write the backup `<name>.bak` the same way (temp file, then rename), from the bytes read during
   the change check (R9).
3. Rename the temp file over the vault. Go's `os.Rename` uses `MoveFileEx(REPLACE_EXISTING)` on
   Windows.
4. `fsync` the folder (POSIX).

**Android** (SAF). Fyne gives a folder picker with a persisted permission and `openOutputStream`,
but has no create, rename or delete (verified).

- **Decision**: add `internal/pkg/saf` (build tag `android`, cgo + JNI through `driver.RunNative`)
  for `DocumentsContract.createDocument`, `renameDocument`, `deleteDocument` and child queries.
- Save sequence, as a small journal:
  1. Write `<name>.tmp`.
  2. Delete the old `.bak`.
  3. Rename the vault to `.bak`.
  4. Rename `.tmp` to the vault.
- Recovery on open: if the vault is missing, and `.tmp` exists with a valid header, finish step 4
  first.
- Some providers do not offer rename (`FLAG_SUPPORTS_RENAME` absent). On those, the app first
  writes the backup in full, then rewrites the vault with mode `"wt"`. A crash then leaves a good
  `.bak`, and the vault can be restored from it.
- **Spike first** (task 0): test the journal on local storage, Google Drive and Dropbox providers
  before building on it.
- **Spike result, local storage** (T011, 2026-12-16, Android 15 emulator, `ExternalStorageProvider`,
  APK target SDK 29):
  - The journal works: steps 1–4, a second save with an existing `.bak`, recovery after a crash
    after step 3 (rename `.tmp` to the vault), a crash after step 1 (the vault is untouched; the
    next save removes the leftover `.tmp`), the no-rename fallback (`.bak` rewritten in full, then
    the vault with `"wt"`), and `openFileDescriptor(uri, "wt")` with `FileDescriptor.sync()`.
    Each step took 4–170 ms.
  - Documents report `FLAG_SUPPORTS_WRITE | DELETE | RENAME` (`0x146`).
  - **Names never overwrite.** `createDocument` with a name that exists returns `dup (1).sandi`;
    `renameDocument` onto a name that exists gives `ren-b (1).sandi`. So the journal deletes a
    leftover `.tmp` before step 1 and the `.bak` before step 3, and checks the display name after
    every create and rename; a different name is a save failure.
  - The provider reports `.bak` as `application/x-trash` (it goes by the extension). Harmless.
  - **Write permission.** Fyne's folder picker persists only `FLAG_GRANT_READ_URI_PERMISSION`
    (`GoNativeActivity.onActivityResult`), and right after the pick no persisted grant was listed.
    `internal/pkg/saf` calls `takePersistableUriPermission(tree, READ | WRITE)` itself right after
    the pick. With that, after a restart the tree is `read=true write=true` and the journal runs.
  - **Context.** Fyne makes a new global reference to the activity on every `onResume` and
    deletes the old one, so `AndroidContext.Ctx` is valid only during one `RunNative` call.
    `internal/pkg/saf` keeps its own global reference to `getApplicationContext()` for the
    `ContentResolver`.
- **Spike result, Dropbox** (T011, same day, Dropbox app with a signed-in account):
  - **Fyne rejects the folder.** The provider authority is
    `com.dropbox.product.android.dbapp.document_provider.documents`; Fyne's `ParseURI` refuses the
    `_` in the host ("failed to validate host"), so the folder picker returns an error. Fyne uses a
    repository's own parser when it has one, so Sandi wraps Fyne's `content` repository
    (`repository.ForScheme("content")`) in one that adds a lenient `ParseURI` and forwards every
    other method. With that, the pick works and the tree is `read=true write=true`.
  - **Uploads are asynchronous.** A new document reports `flags=0x0` for about 2.5 s, until its
    upload is done; renaming or deleting it before then fails with `FileNotFoundException:
    invalid path`, and a run that did not wait lost the vault once.
  - **With a wait** (poll the folder until the new or renamed name reports non-zero flags), the
    whole journal works: two saves, the crash after step 3 and its recovery, the crash after step
    1. A rename takes about 2.3 s, so one save takes about 10 s.
  - **Never write in place on Dropbox.** Rewriting an existing document with `"wt"` made it drop
    out of the listing for a while and left a stray `spike.sandi (1).tmp`. The journal only writes
    new documents, so it is not affected; the no-rename fallback is not needed (rename works).
  - Name clashes give `dup_8060721200878478303.sandi`, not `dup (1).sandi`; the name check after
    every create and rename catches both.
- **Spike result, Google Drive** (T011, same day, Drive app with a signed-in account):
  - **Drive offers no folders to apps.** It is missing from the `ACTION_OPEN_DOCUMENT_TREE` picker;
    only device storage and Dropbox are listed. So no `.tmp` or `.bak` next to the vault, and the
    R8 journal cannot run on Drive.
  - Through `ACTION_CREATE_DOCUMENT` (a single file, `flags=0x1c7`), writing in place with
    `"wt"` and `openFileDescriptor` with `sync()` work and read back.
  - `renameDocument` returns, but afterwards the app has lost its grant to the file: queries
    return nothing and `deleteDocument` fails with `SecurityException` (needs `MANAGE_DOCUMENTS`).
    Sandi never renames a single-file document.
- **Decision (2026-12-16, owner)**: for now, Sandi on Android creates and opens vaults **only in
  folders on the device's own storage** (`com.android.externalstorage.documents`, internal storage
  or an SD card), where the journal is proven. Google Drive and Dropbox are not used directly: the
  user copies the file to or from them by hand. The app always shows where the file is, as a path
  the user can find again in a file manager (FR-003a). Dropbox could be added later with the two
  changes recorded above; Drive needs a different save design or an exception to Principle II.
- **Alternatives**:
  - Write in place with no journal (breaks SC-006).
  - Copy to app-private storage and sync back (a hidden side file, which breaks Principle II).

## R9. Detecting a change made on another device

- **Decision**: The app keeps the **SHA-256 of the file bytes** as it last read or wrote them.
  Before each save it reads the file again and compares. A different hash, or a missing file,
  means the vault changed on another device.
- **Rationale**: Cloud clients and SAF providers report modification times unreliably, or not at
  all. Vault files are small (under 2 MB for 1,000 entries), so reading them again is cheap.
- **Alternatives**: mtime and size (unreliable), file-system watchers (not available on SAF, and
  noisy with cloud clients).

## R10. Conflict choices (Story 6)

- **Reload theirs**: decrypt the file on disk with the sealed master password, then replace the
  in-memory vault. The UI shows which unsaved change was dropped.
- **Keep mine**: write *their* bytes to `.bak`, then save ours with the atomic path (R8). Their
  version stays restorable.
- **Save mine as a copy**:
  - Write ours to `<name> (conflict 2026-12-15 1430).sandi` next to the original, and never
    overwrite an existing file (a counter is added if needed).
  - The copy becomes the open vault and is remembered as the last vault.
  - The original is not touched.

## R11. Auto-lock signals

| Signal | Desktop | Android |
|---|---|---|
| Idle time (setting, default 5 min) | every usecase call and every key event counts as activity; a 1 s UI ticker calls `access.CheckIdle` | same |
| Sleep | `internal/pkg/syslock` compares wall-clock time with monotonic time between ticks. Monotonic time stops while the machine sleeps, so a gap of more than 5 s means the machine slept | covered by background lock |
| Screen lock | macOS: poll `CGSessionCopyCurrentDictionary` → `CGSSessionScreenIsLocked` every 2 s. Windows: poll `OpenInputDesktop`, which fails while the workstation is locked. Linux: logind `Lock` and `PrepareForSleep` signals over the system D-Bus (godbus, local socket; on the R3 allow-list) | screen off sends the app to the background |
| Background | not used: a desktop window losing focus is normal use | `SetOnExitedForeground` records the time. `SetOnEnteredForeground` locks if more than 30 s have passed. A 30 s timer also locks while the process is still running |

- **Rationale**: These need no new dependencies, and each platform's signal is documented.
- **Limitation**: on Android 14+, the system may freeze a cached app before the 30 s timer fires.
  The vault then locks on return, before any content is drawn. Sealed secrets (R6) limit what a
  frozen process holds.

## R12. Clipboard (risk: Android)

**Desktop**: Fyne's clipboard.

- Copy stores the value as `[]byte` and starts a timer.
- At the timeout, the app reads the clipboard and clears it only if it still holds that value
  (`subtle.ConstantTimeCompare`).
- Lock and quit clear it the same way.

**Android**: Fyne's clipboard cannot mark a clip sensitive, so `internal/pkg/clipboard` uses JNI.

- **Copy**: `ClipData` with the `android.content.extra.IS_SENSITIVE` extra (FR-016). Clearing uses
  `clearPrimaryClip`.
- **Finding 1**: Android 10+ does not let an app read the clipboard while it is in the
  background. Users copy a password and switch to the browser, so Sandi is almost always in
  the background when the timeout comes and cannot check what the clipboard holds.
  - **Decision**: on Android, the timeout **clears unconditionally**. This deviates from
    Principle VI's "only if the clipboard still holds the copied value"; see
    plan.md, Complexity Tracking.
- **Finding 2**: Android 14+ may freeze the process, so the 30 s Go timer may not fire on time.
  - **Decision**: spike task 0 tests the options, in this order:
    1. An `AlarmManager` alarm that fires Fyne's existing receiver.
    2. A short foreground service while a clip is pending.
    3. Fallback: clear on return to the foreground and on lock, and rely on Android 13+
       auto-clear. This fallback would mean amending SC-007 for Android.
  - The spike result is recorded here before implementation.
- **Spike result** (T012, 2026-12-16, Android 15 emulator, APK target SDK 29 as fyne tool v1.7.5
  writes it, cached-apps freezer on with a 10 s debounce):
  - `ClipData` with `IS_SENSITIVE` reads back as sensitive, and the system's clipboard preview
    shows `••••••`. `clearPrimaryClip` from the background works.
  - After Home only, the app is the "previous app", not cached, and is not frozen: the Go timer
    fires at 30.0 s.
  - After switching to two other apps, the app is cached and frozen 10 s later. The Go timer
    alone does not fire: the copied value was still there 67 s after the copy.
  - Option 1 with Fyne's `App.ScheduleNotification` (`setAndAllowWhileIdle`, inexact) wakes the
    process, but the timer fired 52.6 s after the copy: 22.6 s late, so SC-007 fails.
  - Option 1 with an **exact** alarm: `AlarmManager.setExactAndAllowWhileIdle(RTC_WAKEUP)` through
    JNI, with `PendingIntent.getBroadcast` to Fyne's `org.golang.app.FyneNotificationReceiver`
    (already in `AndroidManifest.xml`). `canScheduleExactAlarms` is true, the timer fired 30.1 s
    after the copy, and the clipboard was empty afterwards. SC-007 holds. No notification showed
    (Sandi declares no `POST_NOTIFICATIONS`), and reopening the app showed no permission prompt.
  - Option 2 is not possible: a foreground service needs the `FOREGROUND_SERVICE` permission
    (against R15) and a `Service` class the fyne packager cannot add.
  - **Decision**: option 1 with the exact alarm, plus option 3 as a backstop (clear on return to
    the foreground and on lock). SC-007 stays as it is.
  - **Limits**:
    - Exact alarms need no permission only while the APK targets SDK < 31. If a later fyne tool
      raises the target, they need `SCHEDULE_EXACT_ALARM` or `USE_EXACT_ALARM`, which breaks R15:
      revisit this decision then.
  - **Revisited** (2026-12-16): target SDK 29 made Play Protect warn at install, so the APK now
    targets SDK 35 (relinked with `aapt2`, see docs/system/android.md). **Decision**: keep R15 (no
    permission). The alarm is exact below Android 12 or when `canScheduleExactAlarms` is true, and
    otherwise inexact (`setAndAllowWhileIdle`). On Android 12+ a frozen Sandi may clear the
    clipboard late (the spike measured 52.6 s for a 30 s clear), so SC-007 is not met there;
    accepted, with option 3 and the system's own auto-clear as the backstop.
    - On Android 10–12, notifications are allowed by default, so Fyne's receiver posts an empty
      notification when the alarm fires. The woken app cancels it. Not tested: no emulator image
      below Android 15 here.
    - If the system kills the process rather than freezing it, no Go code runs until the app is
      opened again (option 3), and the clipboard relies on the system's own auto-clear.
    - Tested on an emulator only; a physical device test is part of T104.

## R13. Master password strength

- **Decision**: `internal/pkg/strength` is a pure function. It returns a level (Weak, Fair, Good,
  Strong) and a reason.
  - **Weak**, with its reason, if any of these holds:
    - shorter than 12 characters: "Use at least 12 characters";
    - it is, or starts with, one of the 10,000 most common passwords, checked case-insensitively
      and with trailing digits and symbols removed: "This is a commonly used password";
    - it is mostly one repeated character, a keyboard row or a sequence: "Avoid repeats and
      sequences like aaaa or 1234".
  - **Otherwise** an entropy estimate (length × log2 of the character pool, less a penalty for
    repeats) sets the level:

    | Estimate | Level |
    |---|---|
    | under 60 bits | Fair |
    | 60–89 bits | Good |
    | 90 bits or more | Strong |

  - Only **Weak** is rejected. The four levels map to the design system's four-segment meter.
  - The common-password list is the top 10,000 of the zxcvbn frequency list (MIT). It is embedded
    with `go:embed`, and its license is kept in `NOTICE`.
- **Rationale**: This needs no new dependency, every reason it gives is clear, and the rule is
  easy to test.
- **Alternatives**: Go ports of zxcvbn (`trustelem/zxcvbn`, `nbutton23/zxcvbn-go`). Both are a new
  dependency with little maintenance, and neither gives a reason in plain language.

## R14. Password generator

- **Decision**: `internal/pkg/passgen`.
  - Picks are unbiased: `crypto/rand.Int`, which uses rejection sampling.
  - The password has one character from each enabled set, and the rest from all enabled sets
    together. A Fisher–Yates shuffle driven by `crypto/rand` then mixes it.
  - The output is `[]byte`.
  - The sets are:

    | Set | Characters |
    |---|---|
    | Uppercase | `A–Z` |
    | Lowercase | `a–z` |
    | Digits | `0–9` |
    | Symbols | `!#$%&()*+,-./:;<=>?@[]^_{\|}~` |

    The symbol set leaves out quotes, the backslash, the backtick and the space, which sites
    often reject.
- **Rationale**: Principle IV: CSPRNG, no modulo bias. FR-018: at least one character of every
  enabled type.

## R15. Android hardening

- **Finding** (verified): the fyne tool's default `AndroidManifest.xml` declares `INTERNET`,
  `READ/WRITE_EXTERNAL_STORAGE` and, if enabled, `RECORD_AUDIO`. The tool uses an
  `AndroidManifest.xml` the app provides instead.
- **Decision**:
  - The repository has its own `AndroidManifest.xml` with **no permissions at all**. SAF needs
    none.
  - It sets `android:allowBackup="false"`, so the device's backup does not copy the preferences.
  - CI runs `aapt2 dump permissions` on the APK and fails if any permission is declared.
  - At start, `internal/pkg/androidx` sets `FLAG_SECURE` on the activity window through JNI. This
    blocks screenshots and screen recording, and blanks the recent-apps preview (FR-027).
- **Rationale**: The OS then enforces Principle I on Android.

## R16. Recent vault and other device preferences

- **Decision**: Fyne `Preferences` stores one value: the last vault's location, as a URI
  (`file://…` on desktop, `content://…` on Android), with its persisted permission. It holds no
  vault content.
- **Rationale**: Principle II allows non-secret preferences, and Fyne already provides the store.

## R17. Testing and lint

**Tests**

- Domain and usecase tests are table-driven, with in-memory fakes.
- UI integration tests use Fyne's headless driver (`fyne.io/fyne/v2/test`), against vaults in
  `t.TempDir()`.
- Known-answer tests:
  - Argon2id: vectors from the reference implementation without secret or associated data,
    because `x/crypto/argon2` has neither parameter. A note says how they were made.
  - XChaCha20-Poly1305: vector A.3.1 of draft-irtf-cfrg-xchacha-03.
- Tamper tests flip a bit in the header, in the ciphertext and in the tag. Each must fail with
  the same error.
- Fixture `testdata/vault-v1.sandi`, with the test-only master password
  `test-only-not-a-real-password`.
- Fuzzing: `FuzzDecodeHeader` and `FuzzDecodePayload`.
- Interrupted save (SC-006): the test binary re-runs itself as a child that saves in a loop. The
  parent kills it with `SIGKILL` at random times, 100 times. After each kill the vault must open
  with the old or the new contents.

**Lint** (golangci-lint v2):

- `depguard`: the layer rules (Principle VIII).
- `forbidigo`: the network bans (R3), and `fmt.Print*` and `log.*` outside `main.go`.
- `gosec`, `errcheck`, `staticcheck`.
- `internal/usecase/cases_test.go` fails when a usecase folder has a domain's name.

**Performance** (both budgets in the constitution):

- `BenchmarkUnlock` measures the laptop. The Android timing build on a reference phone measures
  the phone.
- `BenchmarkSearch1000` must stay under 100 ms. In practice it is far below.

## R18. Builds

- **Desktop**: `fyne package` / `go build -trimpath -ldflags=-buildid=` with CGO and the pinned
  toolchain.
  - Linux builds are reproducible in a pinned container.
  - macOS and Windows builds use the platform's C toolchain and SDK, so they are reproducible as
    far as that toolchain allows. The plan records this, as the constitution requires.
- **Android**: `fyne package -os android -release`, with Android NDK r27 pinned in CI. The
  signing keystore is kept outside the repository.
- Release checksums and signing belong to the release pipeline, not to this feature.

## R19. Fonts and theme

- **Decision**: a custom `fyne.Theme` in `internal/ui/theme.go` maps the design-system tokens
  (`design-system/project/tokens.json`). It embeds IBM Plex Sans and IBM Plex Mono.
- **License**: SIL OFL 1.1. The font files ship unmodified, with their license. OFL allows
  bundling with software under any license, and does not make the app copyleft.
- **Alternatives**: Fyne's default font (Noto Sans). It does not match the design system and has
  no monospace secret display.

## R20. Rollback: an older genuine copy of the vault

- **Decision (2026-12-15, owner)**: **not in the MVP.** It is recorded as a known limit in the
  threat model, and test T22 pins the current behaviour. The proposal below is kept for a later
  feature.

- **Finding**: Someone with write access to the folder (for example a compromised Drive
  account) can put back an **older genuine copy** of the vault. It decrypts with the user's
  password, so nothing looks wrong. A password the user changed since then would be silently
  reverted, which could be the attacker's own old copy of that password.
- **Proposal (deferred)**:
  - Add a `save counter` (u64) to the payload; it goes up by one on every save.
  - Each device remembers, in its preferences, the highest counter it has seen for this vault
    location. This is a number, not vault content (Principle II).
  - On unlock, a lower counter shows a warning: "This vault is older than the one you last opened
    on this device (save 42 vs 57)". The user can open it anyway, or stop.
- **Limits**: A device that never saw the newer version cannot tell. Deleting the app's
  preferences also resets what it remembers.
- **Cost**: a payload field (format v1 is not released yet, so no migration is needed), one
  preference, one warning screen, and a new FR in the spec.
- **Alternatives**: document the attack as a known limit (no code), or sign each version with a
  key kept on the device (needs a device key store, which is out of scope for the MVP).

## R21. Process hardening: keep other programs out of the app's memory

- **Question (owner, 2026-12-15)**: At unlock and save the whole payload is plain for a few
  milliseconds, and the session key itself is in memory. Can another program read memory while
  it is being processed?
- **Finding**: Memory leaves the process by two different paths.
  - **Live reading**: another process asks the OS for our memory (`ReadProcessMemory` on
    Windows, `ptrace` or `/proc/<pid>/mem` on Linux, `task_for_pid` on macOS). On Windows any
    process of the same user can do this by default.
  - **Copies on disk**: the OS writes pages to swap, a core dump or a hibernation file.
  - `mlock` closes only part of the second path. It does nothing against the first, because a
    locked page is still in RAM and still readable.
- **Decision**: `internal/pkg/hardening.Apply()` runs in `main.go` right after
  `netguard.Install`, before any vault is opened. `memseal` keeps its memory in locked pages.

  | # | Platform | Measure | Closes |
  |---|---|---|---|
  | 1 | Linux, Android | `prctl(PR_SET_DUMPABLE, 0)` and `RLIMIT_CORE = 0` | `ptrace` and `/proc/<pid>/mem` by processes of the same user; core dumps |
  | 2 | Windows | a process DACL that gives no one but SYSTEM `PROCESS_VM_READ`, `PROCESS_VM_WRITE`, `PROCESS_VM_OPERATION`, `PROCESS_CREATE_THREAD` or `PROCESS_DUP_HANDLE` | `ReadProcessMemory` and code injection by processes of the same user |
  | 3 | macOS | `RLIMIT_CORE = 0`; release builds signed with the hardened runtime (`codesign --options runtime`) and without the `get-task-allow` entitlement | debugger attach and `task_for_pid` by processes that are not root; core dumps |
  | 4 | all | `memseal` keeps the session key and every opened field in pages outside the Go heap, locked in RAM: `mmap` + `mlock` (+ `MADV_DONTDUMP` on Linux), `VirtualAlloc` + `VirtualLock` on Windows. The decrypted payload during unlock and save is locked best effort: if the OS limit refuses, the operation continues, because it is plain for milliseconds only | swap; core dumps on Linux |

  On Android the sandbox already keeps other apps out, and release APKs are not debuggable.
  (1) is applied there too, at no cost.
- **Limits** (stated in the threat model):
  - Admin or root, a kernel driver, or a rooted phone can still read everything.
  - On Windows the owner of a process can always change its DACL. Malware written to target
    Sandi can give itself access again. (2) stops generic memory scrapers and raises the bar;
    it is not a wall.
  - Hibernation writes all of RAM to disk, locked pages included.
  - Physical attacks: cold boot, DMA.
  - Anything outside our process: keyloggers, the clipboard (SC-007 auto-clear), the screen
    (FR-027 on Android).
  - Copies Fyne makes while a value is typed or shown (S1–S6 in
    [contracts/usecases.md](contracts/usecases.md)) live in the Go heap. (1)–(3) protect them;
    (4) does not.
- **Testing**: T34 checks what memory holds, so its child is a test helper that does not call
  `hardening.Apply`, which lets the parent read it. T70–T75 check the hardening itself
  ([threat-scenarios.md](threat-scenarios.md), group H).
- **Cost**: `golang.org/x/sys`, already a dependency, for `prctl`, `setrlimit`, `mmap`, `mlock`,
  `madvise` and the Windows security APIs. No new module.
- **Alternatives**:
  - `mlock` only: rejected, it does not stop live reading.
  - Ask for the master password before every Reveal (R6): still a candidate setting for later.
  - Hardware-held keys (Android Keystore, Secure Enclave, TPM) for the session key: a large
    cost on each platform; later.
