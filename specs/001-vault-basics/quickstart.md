# Quickstart: Validate Vault Basics

How to prove feature 001 works end to end once it is implemented. It links to the
[contracts](contracts/) and the [data model](data-model.md) instead of repeating them.

## Prerequisites

| Tool | Version | For |
|---|---|---|
| Go | 1.27.5 (from `go.mod`) | everything |
| C toolchain | Xcode CLT (macOS), gcc (Linux), MinGW-w64 (Windows) | Fyne needs CGO |
| Linux packages | `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` | building on Linux (GLFW 3.4 builds X11 and Wayland) |
| fyne tool | `go install fyne.io/tools/cmd/fyne@v1.7.5` | packaging |
| golangci-lint | v2 | `make lint` |
| Android SDK + NDK r27 | with `ANDROID_HOME` and `ANDROID_NDK_HOME` set | the APK |
| An Android 10+ phone or emulator | — | Android checks |

## 1. Automated checks (every merge)

```bash
make test          # unit, usecase (fakes), repository (temp dirs), UI integration (Fyne test driver)
make test-crypto   # KATs, tamper tests, fixtures, fuzz seeds
make test-threats  # threat-scenarios.md: leaked, tampered, replaced file, side leaks, process hardening (T01–T75)
make test-crash    # SC-006: 100 interrupted saves, each vault opens with old or new contents
make lint          # depguard layers, forbidigo bans, gosec
make mac-check     # macOS release app: hardened runtime, no get-task-allow (T72)
make nonet         # research R3: import-edge check for darwin, windows, linux, android
make bench         # BenchmarkUnlock (prints ms), BenchmarkSearch1000 (< 100 ms)
```

Expected result: everything passes. `make bench` prints the unlock time to compare with SC-003.

## 2. Desktop walkthrough (macOS and Linux)

```bash
make run           # go run . with a fresh, throwaway preferences folder
```

Use only the test password `test-only-not-a-real-password` and fake entries.

| # | Do | Expect | Spec |
|---|---|---|---|
| 1 | Create new vault in a temp folder; try `abc123` | the meter shows Weak with a reason; Create is disabled | Story 1 #2 |
| 2 | Use the test password twice, tick the box, create | an empty list showing "No entries yet" | Story 1 #1 |
| 3 | Add **GitHub** with the username `sam@example.com` and a generated password | it appears in the list; the `.sandi` file exists | Story 1 #5, Story 4 |
| 4 | `grep -c GitHub <file>` and `grep -c sam@example <file>` | `0` and `0` | SC-009 |
| 5 | Copy the password, paste it into a text editor, wait 30 s, paste again | the second paste is empty | SC-007 |
| 6 | Copy, then copy other text within 30 s; wait | the other text is still on the clipboard | Story 2 #8 |
| 7 | Quit, start again | the unlock screen for the same vault | Story 2 #2 |
| 8 | Unlock with a wrong password; then flip one byte of the file and unlock with the right one | the same message both times | FR-008 |
| 9 | Set auto-lock to 1 min in Settings; leave the app | it locks after 1 min | Story 5 #2, Story 7 |
| 10 | Lock the screen (or sleep the laptop) with the vault unlocked | the unlock screen on return | Story 5 #4 |
| 11 | Unlock; in a second copy of the app, add an entry; then edit in the first | the "changed on another device" dialog; try each choice | Story 6 |
| 12 | Check the folder | `<name>.sandi` and `<name>.sandi.bak`, and nothing else | FR-024, Principle II |

## 3. Android walkthrough

```bash
make apk           # fyne package -os android, with our AndroidManifest.xml
make apk-check     # aapt2 dump permissions: must print no permissions (research R15)
adb install -r Sandi.apk
```

| # | Do | Expect | Spec |
|---|---|---|---|
| 1 | Copy the vault from step 2 above into a folder on the phone (for example Documents); Open vault, choose that folder | unlock works; the entries match the laptop; a Dropbox folder is refused (FR-002a) | SC-004 |
| 2 | Time the unlock (timing build) | ≤ 2 s | SC-003 |
| 3 | Take a screenshot; open recent apps | the screenshot is blocked; the preview is blank | FR-027 |
| 4 | Copy a password; open the clipboard preview | the content is hidden | FR-016 |
| 5 | Copy, switch to the browser, wait 30 s, paste | empty (see research R12 for the spike result) | SC-007 |
| 6 | Send the app to the background for more than 30 s, come back | the unlock screen | Story 5 #3 |
| 7 | Add an entry on the phone, copy the file to the laptop's synced folder, save an edit on the laptop | the laptop asks, and nothing is overwritten | SC-008 |
| 8 | Turn on airplane mode, repeat 1–4 | everything works | FR-004 |

## 4. No-network proof (SC-005)

| Platform | Command during a full walkthrough | Expect |
|---|---|---|
| Linux | `strace -f -e trace=network ./sandi 2>&1 \| grep -v AF_UNIX` | no `connect` other than `AF_UNIX` (D-Bus) |
| macOS | `nettop -p $(pgrep sandi) -L 0` | no rows |
| Windows (deferred) | Resource Monitor → Network → sandi.exe | no TCP connections |
| Android | no `INTERNET` permission (step 3, `make apk-check`) | the OS blocks all sockets |

## 5. Done when

- Sections 1–4 pass on macOS, Linux and one Android 10+ device. Windows verification is deferred.
- The measured unlock times and the Android clipboard result are written back into
  [research.md](research.md) (R4, R12).
