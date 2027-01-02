# Threat model

What Sandi protects against today, the test for each scenario, and what it does not cover.
The scenarios and their reasons are in
[specs/001-vault-basics/threat-scenarios.md](../specs/001-vault-basics/threat-scenarios.md).
`make test-threats` runs every test named below.

**Status** says where the test has passed: **macOS** (`go test` on a Mac), **Linux** (the same
tests in a Linux container), **CI** (runs only in the GitHub workflow), **manual** (a step in
[quickstart.md](../specs/001-vault-basics/quickstart.md)), or **not written** yet.

Test vaults hold fake items only, with the master password `test-only-not-a-real-password`.

## If the vault file leaks, what does the attacker get?

| They learn | They do not learn |
|---|---|
| It is a Sandi vault, and its format version: 3 supports items with several credentials and folders | Any title, credential or folder name, type, URL, username, password, note, text, file or file name |
| The KDF settings (64 MiB, 3 iterations) and this save's salt and nonce | How many items there are, to within the 1 KiB padding |
| The file size, rounded to 1 KiB | When items were made or changed (timestamps are inside the ciphertext) |

To read anything, they must guess the master password. The file holds no password hash, so each
guess costs one full Argon2id run: 64 MiB of memory and a fixed amount of work. The table below
is **illustrative**: it assumes an attacker with a GPU farm doing 10,000 guesses per second.

| Master password | Combinations | Time to try them all |
|---|---|---|
| A leaked or common password | in their list | seconds (the app refuses these) |
| 8 random lowercase letters | 26⁸ ≈ 2.1 × 10¹¹ | ≈ 240 days (the app refuses fewer than 12 characters) |
| 12 random lowercase letters | 26¹² ≈ 9.5 × 10¹⁶ | ≈ 300,000 years |
| 4 random common words | 7,776⁴ ≈ 3.7 × 10¹⁵ | ≈ 11,700 years |

**What the user should do after a leak**: if the master password is strong, nothing is
urgent. If the user suspects it was weak or reused elsewhere, they should change the passwords
of their most important accounts. Changing the master password does not protect a copy that
has already leaked, and that feature is a follow-up anyway.

## A. Leaked file: nothing readable

| ID | Scenario | Test | Status |
|---|---|---|---|
| T01 | Search a leaked vault for its own contents | `TestLeak_NoPlaintextInFile` | macOS, Linux |
| T02 | The same for `.bak`, conflict copies and a `.tmp` left by a killed save | `TestLeak_NoPlaintextInSiblings` | macOS, Linux |
| T03 | A password hash or verifier in the header | `TestLeak_HeaderHasNoVerifier` | macOS, Linux |
| T04 | A wrong guess costs a full key derivation | `TestTamper_SameErrorSameTime`: a wrong password takes at least 90% of the key derivation and decryption of a right one (decoding and sealing, which only follow success, are left out of the comparison) | macOS, Linux |
| T05 | 1,000 saves of the same content give 1,000 different salts, nonces and ciphertexts | `TestLeak_FreshSaltNoncePerSave` (skipped by `-short`; about 35 s) | macOS |
| T06 | Vaults with 1 and 3 short items have the same size | `TestLeak_PaddingHidesCount` | macOS, Linux |
| T07 | The writer never writes less than 64 MiB / 3 iterations | `TestLeak_ParamsAtLeastFloor` | macOS, Linux |

## B. Tampered file: refuse, and say the same thing

| ID | Scenario | Test | Status |
|---|---|---|---|
| T10 | One bit flipped at every header byte, and at sampled ciphertext and tag bytes | `TestTamper_BitFlips` | macOS, Linux |
| T11 | The file cut at every length | `TestTamper_Truncate` | macOS, Linux |
| T12 | Bytes appended | `TestTamper_Append` | macOS, Linux |
| T13 | KDF settings lowered in the header | `TestTamper_DowngradeRejectedFast` | macOS, Linux |
| T14 | KDF settings raised to 4 GiB / 2³² iterations | `TestTamper_ParamBombRejectedFast` | macOS, Linux |
| T15 | A version above 3 gives “needs a newer version” and leaves the file intact. Swapping supported versions fails authentication | `TestTamper_NewerVersionUntouched`, `TestTamper_VersionSwapped` | macOS, Linux |
| T16 | Header from one vault, ciphertext from another | `TestTamper_Splice` | macOS, Linux |
| T17 | Wrong password and tampered file: same code, same message, times within 10% | `TestTamper_SameErrorSameTime` | macOS, Linux |
| T18 | Random bytes into the header and payload decoders | `FuzzDecodeHeader`, `FuzzDecodePayload` | macOS (10 s each in `make test-crypto`) |

**T10, as built**: a flipped bit gives "Wrong master password or damaged vault file" everywhere
except in two places, which give their own message as [vault-format.md](vault-format.md) says:
the signature bytes ("This file is not a Sandi vault") and the version bytes when the result is
higher than 3 ("This vault needs a newer version of Sandi"). Neither reveals anything about the
contents.

**T04 and T17, how they are timed**: the test runs the three cases (right password, wrong
password, tampered file) in turn for 15 rounds and compares the median of each round's ratios.
A shared CI runner that slows down for a while then slows a whole round alike, and one lucky or
unlucky run does not decide the result. A run's place in its round changes its time by a few
percent, so the order turns every round and each case runs as often in each place; each run
starts with the freed memory handed back to the system, so none reuses the pages the previous
Argon2 run left mapped. What is measured is the processor time of the process, because other
packages' tests run on the same machine and stretch the clock's time by chance. The thresholds
stay as the [threat scenarios](../specs/001-vault-basics/threat-scenarios.md) set them.

## C. Replaced file: never overwrite silently

| ID | Scenario | Test | Status |
|---|---|---|---|
| T20 | The file is swapped while the vault is open | `TestReplace_ChangedOnDiskBlocksSave`, `TestStory6_*` | macOS, Linux |
| T21 | The file is swapped for a vault made with another password | `TestReplace_ForeignVault` | macOS, Linux |
| T22 | **Rollback** to an older genuine copy opens normally (known limit, pinned by the test) | `TestReplace_RollbackKnownLimit` | macOS, Linux |
| T23 | The `.bak` is swapped or deleted | `TestReplace_BackupTampered` | macOS, Linux |
| T24 | On a Mac, another program takes the name of a new vault first, with a file or a link | `TestInitialPublicationFailures`, `TestInitialCompetingCreators` | macOS |
| T25 | On a Mac, `~/.sandi` is a link to a folder of someone else, or the folder is swapped while the vault is written | `TestInitialDestinations`, `TestInitialPublicationFailures` | macOS |

**T24 and T25**: a new vault is moved to its name by a rename that cannot replace a file, inside a
folder that is kept open. Sandi refuses a link in place of `~/.sandi`, for creating a vault and for
the **Sandi folder** button, and reads the file back before it says that the vault exists. These
tests are not in `make test-threats`; `make test` runs them. Only encrypted bytes are ever written,
so a program that can already write in the user's home folder can get in the way of a new vault, not
read it ([the first save](howitwork/save.md#the-first-save-of-a-new-vault-on-a-mac)).

## D. Leaks outside the file

| ID | Scenario | Test | Status |
|---|---|---|---|
| T30 | No fixture secret in stdout, stderr or the log during a full UI session | `TestSideLeak_Logs` | macOS, Linux |
| T31 | No path, title or secret in any error message | `TestSideLeak_ErrorMessages` | macOS, Linux |
| T32 | The preferences hold only the vault location | `TestSideLeak_Preferences` | macOS, Linux |
| T33 | Only `name.sandi`, `name.sandi.bak` and an encrypted `.tmp` after killed saves, a first save included | `TestCrash_InterruptedSaves`, `TestCrash_InitialPublication` (macOS only) | macOS, Linux |
| T34 | No fixture password or note in the running app's memory after unlock, after a reveal and after lock | `TestSideLeak_ProcessMemory` | Linux |
| T35 | No core dumps; on Linux and Android, not dumpable | `TestSideLeak_NoCoreDump`, `TestSideLeak_NoCoreDumpNotDumpable` | macOS, Linux |
| T36 | The clipboard is cleared after the timeout, on lock and on quit (desktop) | `TestDesktop_ClearsAfterTimeout`, `TestSideLeak_ClipboardCleared`, `TestSideLeak_ClipboardClearedOnQuit` | macOS, Linux |
| T36a | What a session types, texts and files included, is in no file but the copy that was asked for | `TestSideLeak_Disk` | macOS |
| T36b | A screen reader, or an app posing as one, is told a secret, or anything of the vault after a lock | `TestSideLeak_Accessibility` | macOS, Linux |
| T37 | The window title is only "Sandi" or "Sandi — *the vault's file name*", on every screen | `TestSideLeak_WindowTitle` | macOS, Linux |
| T38 | Android: screenshots, recent apps, backup | `make apk-check` + manual | Android 15 emulator: no permissions; the window has `FLAG_SECURE` (screenshots black), also after a rotation, checked again at target SDK 35; `allowBackup="false"`. Not yet on a physical phone |

## E. Leaking over the network

| ID | Scenario | Test | Status |
|---|---|---|---|
| T40 | A dependency or our code adds network code | `make nonet` | passes for darwin, windows, linux and android |
| T41 | `http.Get` at run time fails with "network disabled" | `TestNetguard_BlocksHTTP` | macOS, Linux |
| T42 | A full session under a network monitor | manual (quickstart §4) | not run yet |

The import-edge allow-list in `scripts/nonet`: Fyne's own edges, `godbus` (D-Bus over a local
socket, Linux), `golang.org/x/sys/windows` (socket types only; Sandi calls its security,
memory and window-station functions), and `netguard` itself.

## F. Weak secrets

| ID | Scenario | Test | Status |
|---|---|---|---|
| T50 | Generated passwords are unbiased (chi-square, p > 0.001) | `TestPassgen_Unbiased` | macOS, Linux |
| T51 | Every enabled character type is present | `TestPassgen_EverySetPresent` | macOS, Linux |
| T52 | Weak master passwords are refused with a reason | `TestStrength_RejectsWeak` | macOS, Linux |

## G. Supply chain

| ID | Scenario | Test | Status |
|---|---|---|---|
| T60 | A dependency with a known vulnerability | `govulncheck` | CI |
| T61 | A dependency changed without review | `go mod verify`, exact versions | CI |
| T62 | A dependency whose license is not compatible with GPL-3.0-or-later | license check with an allow-list ([licensing](system/licensing.md)) | CI |

## H. Reading the running app

| ID | Scenario | Test | Status |
|---|---|---|---|
| T70 | Linux: same-user `/proc/<pid>/mem` read or `ptrace` attach | `TestHarden_LinuxNoSameUserRead` | Linux |
| T71 | Windows: same-user `OpenProcess(PROCESS_VM_READ)` | `TestHarden_WindowsDACL` | CI (Windows) |
| T72 | macOS release: hardened runtime, no `get-task-allow` | `make mac-check` (checks `build/darwin/entitlements.plist`, then the signed app) | not run: needs a Developer ID to sign (`make mac-app mac-sign SIGN_ID=…`) |
| T73 | Key pages are locked and excluded from core files (`/proc/self/smaps`) | `TestMemseal_LockedPages` | Linux |
| T74 | A sealed value opens only for its item or credential ID and field | `TestMemseal_BoundToOwner` | macOS, Linux |
| T75 | After a lock, sealed values do not open and the key page is zero | `TestMemseal_DestroyZeroes` | macOS, Linux |

**T71, as tested**: the helper process drops `SeDebugPrivilege` before it calls `OpenProcess`.
That privilege opens any process whatever its DACL, and GitHub's Windows runners run as an
elevated admin, which [Not covered](#not-covered) leaves out. Without the drop the test
would measure an admin, not another process of the same user.

How the in-memory protection works: [sealing](howitwork/sealing.md).

**T34, as built**: the scan reads every anonymous mapping of a child process (heap, stacks, locked
pages) that opens the v1 fixture, and then a vault with a text and a file, through the real domain and
repository. It reveals and downloads everything. Passwords, notes, texts and file contents are never found.
A file's **name** is not found until the download asks for it, and is a string from then on. Item **titles**, and the names of folders and credentials, are still found after lock: they are ordinary Go strings while the
vault is unlocked, and Go does not clear memory when it frees it. They stay until the memory is
reused. The test reports this rather than failing.

## Backup and handoff

A dated backup holds the same encrypted bytes as the saved vault. Keeping old
backups also keeps versions protected by their earlier master passwords.
Individual copies can be compared for byte equality. On Android, the grant
exposes only one cache snapshot. A selected receiver can retain its own copy.
External upload and retention depend on that receiver. See [the backup mechanism](howitwork/backup.md).

## Files in and out of the vault

A secret file is as protected as every other secret while it is in the vault. The master password
does **not** protect the original that was uploaded or a copy that was downloaded: both are ordinary
files, and whoever can read that folder, its backups or its sync account can read them. Sandi
therefore asks for the master password before each download, says so in the dialog, never writes a
file on its own, and never leaves a plaintext temporary file.

| Scenario | Test |
|---|---|
| The file or its name appears in the vault file, the clipboard, the list or the window title | `TestSideLeak_SecretFile` |
| Someone at an unlocked app downloads without the master password | `TestSecretFile_DownloadStops`, `TestDownload_OneApprovalOneFile` |
| A lock during a download leaves a readable file | `TestTransfer_LockDuringDownload`, `TestFilesDiscard_RemovesOnlyItsOwnFile` |
| A download replaces a file, follows a link or hits the vault itself | `TestFilesCreateOutput`, `TestTransfer_NeverTouchesTheVault` |
| A stored name leads out of the chosen folder or names a device | `TestSafeName`, `TestTransfer_OwnersAreDistinct` |
| An answer of a picker arrives after a lock | `TestUpload_LateAnswers`, `TestSecretFile_LockDropsEverything` |

How it works: [files in and out](howitwork/file-transfer.md).

The first version 3 save of an older vault requires approval. A save that replaces version 1 or 2 keeps an encrypted copy of that file.
[How upgrades save](howitwork/save.md#upgrading-an-older-vault)

## Not covered

- A downloaded copy, the original of an uploaded file, and what sync or backup tools keep of them.
- **Rollback**: someone with write access to the vault's folder can put back an older genuine
  copy. It opens without a warning, and changes made since then are lost ([research R20](../specs/001-vault-basics/research.md), T22).
  Users should protect their cloud account with a strong password and two-factor login.
- An app that the user allowed to read the screen as an accessibility tool sees titles, URLs,
  usernames and file names on screen while the vault is open. It is not told passwords, notes, texts or file contents.
- Malware running as admin or root, a kernel driver, or a rooted phone: it can read the
  temporary key or record the master password as it is typed ([research R21](../specs/001-vault-basics/research.md)).
- On Windows, malware written to target Sandi can change the process DACL back and read its
  memory. The DACL stops generic memory scrapers only ([research R21](../specs/001-vault-basics/research.md)).
- Hibernation files, and physical attacks on RAM (cold boot, DMA).
- Keyloggers: the master password is captured before it reaches Sandi.
- A master password the user reuses on another site that leaks.
- Someone who watches the screen while a password is revealed.
- Item titles, URLs, usernames, and folder and credential names left in freed memory after a lock, until it is reused (T34).
