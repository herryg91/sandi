<img src="Icon.png" width="120" alt="Sandi logo: a mint shield with a padlock">

# Sandi

**One master password. One encrypted file. No servers, no accounts, no subscription.**

Sandi is a free, open-source password manager that works completely offline. You remember one
master password; Sandi keeps every other password in a single encrypted file that **you** own and
put wherever you like: your laptop, a USB drive, or a Google Drive, Dropbox or OneDrive folder
that keeps it in sync between your devices. The app never opens a network connection.

*Sandi* is Indonesian for "password" (*kata sandi*).

> [!IMPORTANT]
> Sandi is early, pre-release software and has not had an independent security audit yet.
> Keep a backup of your vault file, and read the [Disclaimer](#disclaimer) before you trust it
> with passwords you cannot afford to lose.

## See it in action

**What you see**, after you unlock with your master password. Passwords stay hidden until you press
**Reveal**, and you can copy one without ever showing it:

![An unlocked vault: the item list on the left with one item open to its three credentials, one of them on the right with its password hidden behind dots, and a notice that the copied password clears in 30 seconds](docs/images/vault.png)

**What a thief sees**, with a stolen copy of that same vault file:

```text
00000050: ac39 4947 043f 329e c05f 8403 2bdc 0a2b  .9IG.?2.._..+..+
00000060: 2904 5638 3a82 91bd d546 deab 40c3 3be1  ).V8:....F..@.;.
00000070: d12c 54a8 97d6 b758 18cd 890c 1375 e367  .,T....X.....u.g
00000080: 8c69 c09d d494 eef1 46fb cb9b 07ad 6bf0  .i......F.....k.
00000090: 9cd5 bddf 2b65 77c7 f9f5 b163 16a6 6ee3  ....+ew....c..n.
000000a0: 56b3 fc3b 9ad8 9023 eae0 43a0 0f7a 3c16  V..;...#..C..z<.
000000b0: cf4f 0b17 cf2c 236c 2688 2641 8bab 3441  .O...,#l&.&A..4A
000000c0: 7c81 6db9 4610 b8fd 86f4 9854 af88 7dba  |.m.F......T..}.
...
```

🔒 No titles, no websites, no usernames, no passwords: not even how many logins there are. All of it
is encrypted with XChaCha20-Poly1305, under a key made from your master password with Argon2id. The
only readable part is a short header with the settings needed to decrypt, skipped here.
[How it keeps your passwords safe](#how-it-keeps-your-passwords-safe) has the details.

### Three steps to start

| 1. Create or open a vault | 2. Unlock it | 3. Add a login, generate its password |
|---|---|---|
| ![Welcome screen with Create new vault and Open vault](docs/images/welcome.png) | ![Unlock screen asking for the master password](docs/images/unlock.png) | ![New item form with the password generator open](docs/images/generator.png) |

Every name and password in these pictures is made up.

## Install

**Latest version: 0.4.1** ([release notes and older versions](https://github.com/herryg91/sandi/releases))

**Update Sandi on all your devices** before you save with 0.4.1. Sandi 0.3.0 and earlier cannot
open vaults saved with 0.4.0 or later. The first save in an older vault asks before upgrading it.
[How upgrades save](docs/howitwork/save.md#upgrading-an-older-vault)

| Your device | Download |
|---|---|
| macOS, Apple Silicon and Intel | [Sandi-v0.4.1-macos-universal.dmg](https://github.com/herryg91/sandi/releases/download/v0.4.1/Sandi-v0.4.1-macos-universal.dmg) |
| Windows 10 and 11, 64-bit | [Sandi-v0.4.1-windows-amd64.exe](https://github.com/herryg91/sandi/releases/download/v0.4.1/Sandi-v0.4.1-windows-amd64.exe) |
| Android, almost every phone | [Sandi-v0.4.1-android-arm64.apk](https://github.com/herryg91/sandi/releases/download/v0.4.1/Sandi-v0.4.1-android-arm64.apk) |
| Android, older 32-bit phones | [Sandi-v0.4.1-android-arm.apk](https://github.com/herryg91/sandi/releases/download/v0.4.1/Sandi-v0.4.1-android-arm.apk) |
| Checksums of these files | [SHA256SUMS](https://github.com/herryg91/sandi/releases/download/v0.4.1/SHA256SUMS) |

The builds are not signed with a paid Apple or Microsoft certificate, so your system may warn you
the first time you open Sandi.

### macOS

**Copy and paste this into Terminal.** It downloads Sandi, checks it against `SHA256SUMS`, puts it in
Applications in place of any older Sandi, and opens it. Your vault is a separate file and is not
touched.

```sh
cd "$(mktemp -d)" &&
URL=https://github.com/herryg91/sandi/releases/download/v0.4.1 &&
curl -fLO $URL/Sandi-v0.4.1-macos-universal.dmg &&
curl -fLO $URL/SHA256SUMS &&
grep macos-universal.dmg SHA256SUMS | shasum -a 256 -c &&
hdiutil attach -quiet -nobrowse -mountpoint ./dmg Sandi-v0.4.1-macos-universal.dmg &&
rm -rf /Applications/Sandi.app &&
ditto ./dmg/Sandi.app /Applications/Sandi.app &&
hdiutil detach -quiet ./dmg &&
open /Applications/Sandi.app
```

macOS shows its warning only for files a browser downloaded, so there is none this way. That also
means Apple's check is skipped: use it only if you trust this repository.

**Or install by hand:**

1. Open the `.dmg` and drag **Sandi** to **Applications**.
2. The first time, macOS says it cannot check Sandi for malicious software. Close that message, then:
   - **macOS 14 or older**: in Applications, right-click Sandi, choose **Open**, then **Open** again.
   - **macOS 15 or newer**: go to **System Settings → Privacy & Security**, scroll down and click
     **Open Anyway**.

### Windows

Download the `.exe` and open it; there is no installer. If SmartScreen
stops it, click **More info → Run anyway**.

### Android

1. Download the `.apk` for your phone from the table above.
2. Open it, and allow your browser or file manager to install apps if Android asks.
3. If Play Protect says **App scan recommended**, choose **Scan app**. It asks because the file did
   not come from the Play Store and is new to it; the scan sends the app to Google, never your vault.

## Why Sandi

- **There is no server to breach.** Cloud password managers keep everyone's vaults in one
  place, which makes them a prize for attackers. Sandi has no server, no account and no company
  holding your data. Your vault exists only where you put it.
- **Bring your own sync.** Drop the vault file in any folder your cloud drive or Syncthing
  already syncs, and open it on your other devices. If two devices change it at the same time,
  Sandi notices and lets you choose; it never silently overwrites your work.
- **Safe even when the file leaks.** Everything inside is encrypted, including the names of
  your accounts. Without your master password, a stolen copy is just noise: every guess costs an
  attacker a full, deliberately slow key derivation.
- **Protected while it is open, too.** Passwords stay encrypted in memory until the moment you
  reveal or copy one. Copied passwords clear themselves from the clipboard, and the vault locks
  when you walk away, close the lid or lock the screen.
- **It does not lose your data.** Every save is atomic and keeps the previous version as a
  backup. A crash or power cut in the middle of a save leaves your vault intact.
- **Well-known cryptography, nothing home-made.** Argon2id and XChaCha20-Poly1305 from the Go
  project's own libraries, with settings you can check in the [file format](docs/vault-format.md).
- **Every security claim is tested.** Each protection on this page is backed by an automated
  test listed in the [threat model](docs/threat-model.md): leaked files, tampering, crashes,
  memory, clipboard, network.
- **Free and open source, for good.** GPL-3.0-or-later: anyone can read, build and audit the
  code, and any modified version that is shared must stay open too.

### Sandi compared

| | Sandi | Typical cloud password manager | Browser's built-in manager |
|---|---|---|---|
| Account needed | No | Yes | Usually, to sync |
| Where your vault lives | One file, where you put it | The provider's servers | The browser vendor's servers, when synced |
| Works with no internet | Always | Usually, from a local cache | Yes, on that device |
| A central server that can be breached | None | Yes | Yes, when synced |
| Sync between devices | Through any folder you already sync | Built in | Built in |
| Cost | Free | Usually a subscription | Free |
| Source code you can audit | All of it | Varies | Varies |
| Fills in passwords in the browser | No: copy and paste | Yes | Yes |
| Recover a forgotten master password | No, by design | Sometimes | Usually, through your account |

The last two rows are the price of having no server and no account. If you need autofill or
account recovery, Sandi is not the right tool yet.

### Features

- Create a vault file in any folder, locked with a master password. There is no recovery if you forget it.
- Open a vault from any folder, and unlock it.
- Keep everything of one app in one item: up to 20 credentials, each a login, a secret text (up to 64 KB) or a
  secret file (up to 256 KB). See the [item guide](docs/features/items.md).
- Sort items into [folders](docs/features/folders.md), move many at once, and merge items that belong together.
- Search as you type; copy a username or password, and the clipboard clears itself after 10–30 seconds.
- Generate strong random passwords.
- Lock with one button, and automatically when idle, asleep or when the screen locks.
- If the file changed on another device, choose: reload theirs, keep mine, or save mine as a copy.

**Platforms**: macOS, Windows and Android have [ready-made downloads](#install). On Linux,
[build it from source](#build-and-run).

## Vault backup

Open **Settings** to save a dated encrypted copy. Desktop can save to a local or
supported synced folder. Android offers **Share backup** and **Save to device**.
Use **Open vault** on a separate working copy to use an earlier version. See
[the backup guide](docs/features/backup.md).

## How it works

```mermaid
flowchart LR
    M["Master password<br/>(only in your head)"] --> K["Argon2id<br/>64 MiB, 3 passes"]
    S["Salt<br/>(in the file header)"] --> K
    K --> Key["256-bit key<br/>(never stored)"]
    Key --> D["XChaCha20-Poly1305<br/>decrypt and verify"]
    F["Vault file<br/>Passwords.sandi"] --> D
    D --> E["Your items<br/>(kept sealed in memory)"]
```

1. **Create.** You pick a folder and a master password. Sandi writes one file, by default
   `Passwords.sandi`. Nothing else is stored anywhere: not the password, not a hash of it, not a
   copy of the key.
2. **Unlock.** Sandi turns your master password into a key with **Argon2id**, a deliberately
   slow, memory-hungry function, and decrypts the file with it. A wrong password simply fails to
   decrypt; there is no stored password to compare against.
3. **While unlocked.** Your passwords and notes stay encrypted in memory too, under a random key
   that exists only for this session. Each one is opened only for the moment you reveal or copy
   it, then wiped.
4. **Save.** Every change is saved at once. The whole vault is encrypted again with a new random
   salt and nonce, written to a temporary file, and swapped in atomically. The previous version is
   kept next to it as `Passwords.sandi.bak`.
5. **Lock.** Pressing Lock, being idle, sleeping, or locking the screen destroys the session key,
   drops every item from memory, and clears the clipboard if it still holds what Sandi copied.
6. **Your other devices.** Sandi does not sync. Put the file in a folder that Google Drive,
   Dropbox, OneDrive or Syncthing already syncs, and open it on the other device. If both devices
   changed it, Sandi notices before saving and asks what to keep; it never overwrites silently.

## How it keeps your passwords safe

The design assumes **the vault file will leak**: a cloud account gets broken into, a laptop or
USB drive gets lost. Sandi is built so that the file alone is useless without your master
password.

| Layer | What Sandi does | Why it matters |
|---|---|---|
| Strong key | The key comes from your master password through Argon2id with 64 MiB of memory and 3 passes. Sandi refuses master passwords under 12 characters, common or leaked passwords, and ones made mostly of repeats or sequences | Every guess an attacker makes costs the same memory and time; graphics cards and custom chips gain little |
| Everything encrypted | The whole vault, including titles, websites, usernames, notes and timestamps, is encrypted with XChaCha20-Poly1305. Only an 80-byte header with the settings needed to decrypt is plain | A stolen file reveals nothing about which accounts you have |
| Tamper-evident | The header is bound to the encryption, so changing any byte of the file makes it refuse to open | Nobody can weaken the settings or slip changes into your vault |
| Fresh on every save | A new random salt and nonce on every save; the content is padded to whole kilobytes | Two saves never look alike, and the size barely hints at how many items you have |
| No network | The app never opens a network connection: no account, no server, no telemetry, no update check. A build check rejects any new network code, and the Android build declares no permissions at all | There is no server to breach and no way for the app to send your data anywhere |
| Secrets in memory | Passwords stay sealed in memory under a session key that is destroyed on lock. Other programs running as you are blocked from reading Sandi's memory (Linux and Android; on Windows, generic memory scrapers; on macOS, signed release builds), and crash dumps are turned off | Malware that scrapes memory, or a crash report, does not find your passwords |
| Clipboard and screen | A copied password is cleared from the clipboard after 10–30 s, on lock and on quit. Passwords are hidden until you reveal them. The window title shows only the vault's file name | Less chance of a password lingering where someone can see it |
| Safe saving | Atomic writes plus a `.bak`; a file changed on another device is detected before every save | A crash, power cut or sync conflict does not destroy your vault |

What this means for an attacker who has your file: they can only guess master passwords, one
Argon2id run per guess. Assuming a GPU farm trying **10,000 guesses a second** (an illustrative
figure):

| Your master password | Time to try every possibility |
|---|---|
| A common or leaked password | Seconds, which is why Sandi refuses them |
| 8 random lowercase letters | About 240 days, which is why Sandi asks for at least 12 characters |
| 12 random lowercase letters | About 300,000 years |
| 4 random common words | About 11,700 years; 5 or more words is better |

## What it covers, and what it does not

**Covered** (each has an automated test; see the [threat model](docs/threat-model.md)):

| Situation | What happens |
|---|---|
| Someone copies your vault file, or your cloud account leaks | They see a Sandi vault and its encryption settings, nothing else |
| Someone edits, cuts or corrupts the file | It refuses to open, with the same message as a wrong password |
| Someone lowers the encryption settings in the file | Refused before any key work |
| The vault file is replaced while it is open | The next save stops and asks you what to keep |
| The app crashes or the power fails in the middle of a save | You keep either the old vault or the new one, plus a `.bak` |
| Two devices edit the vault at the same time through cloud sync | Sandi detects it and lets you reload theirs, keep yours, or save yours as a copy |
| You walk away from an unlocked vault | It locks after the idle time (5 minutes by default), on sleep, and on screen lock |
| You copy a password and forget about it | The clipboard is cleared after 10–30 s |
| Another program running as you tries to read Sandi's memory | Blocked on Linux, Android and Windows; on macOS for signed release builds |
| A dependency tries to use the network | The build check fails, and network calls at run time fail |

**Not covered**:

- **A forgotten master password.** There is no recovery, reset or backdoor, by design. Losing it
  means losing the vault.
- **Malware with admin or root rights, a keylogger, or a rooted phone.** It can record the master
  password as you type it, or read memory. No password manager can defend against a compromised
  operating system.
- **Rollback.** Someone who can write to your vault's folder can put back an older genuine copy of
  the file. It opens normally, and changes made since then are gone. Protect your cloud account
  with a strong password and two-factor login.
- **Deleting the file.** If the vault and its `.bak` are deleted from the synced folder, they are
  gone on every device. Keep an extra copy somewhere else.
- **Reusing your master password.** If you use it on another site and that site leaks, your
  vault is only as safe as that site was.
- **Someone watching your screen,** or using your computer before it auto-locks.
- **Physical attacks on memory** (cold boot, DMA) and hibernation files.
- **Clipboard history tools** of the operating system, which may keep their own copy of what you
  copied.
- **Item titles, websites and usernames** may stay in freed memory after a lock until that memory
  is reused. Passwords and notes do not.
- **Changing the master password** is not available yet.

**What you should do**: choose a master password of 4 or more random words (or 12+ random
characters) that you use nowhere else; turn on two-factor login for the cloud account that syncs
your vault; keep one extra copy of the vault file somewhere safe; and lock your computer when you
leave it.

## Build and run

You need Go 1.27.5 and a C toolchain because Fyne uses CGO. On Linux, also install
`libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.

```sh
make build   # a desktop binary, ./sandi
make run     # build and run with a throwaway home folder
make test    # the tests, slow ones skipped
```

Every target and check: [docs/system/build.md](docs/system/build.md).

## Documentation

- [docs/](docs/README.md): how Sandi works, as it is built.
- [docs/threat-model.md](docs/threat-model.md): every threat, its test, and the limits.
- [specs/](specs/): the design and the reasons behind it.
- [CONTRIBUTING.md](CONTRIBUTING.md): how to contribute.
- [SECURITY.md](SECURITY.md): how to report a security problem privately.

## Disclaimer

- **No warranty.** Sandi is provided "as is", without warranty of any kind, to the extent
  permitted by law. The authors are not liable for any loss, including lost passwords, lost
  data or lost access to accounts. The full terms are in sections 15 and 16 of the
  [license](LICENSE).
- **Not audited.** Sandi has not had an independent security audit. The design, the threat model
  and every test are public so that anyone can review them; please report problems privately
  as [SECURITY.md](SECURITY.md) describes.
- **Pre-release.** Before version 1.0, features and screens may change. Vault files made by a
  released version will keep opening in later versions.
- **Your master password is yours alone.** Nobody, including the authors, can recover it or reset
  it. If you forget it, the vault cannot be opened.
- **You are responsible for backups.** Keep at least one copy of your vault file somewhere other
  than your synced folder, and check from time to time that it opens.
- **Cryptography.** Sandi contains encryption software. Some countries restrict its use, import
  or export; check the law where you live.
- **Trademarks.** Google Drive, Dropbox, OneDrive and other product names belong to their owners.
  Sandi is not affiliated with or endorsed by them.

## License

Copyright (C) 2026 The Sandi Authors.

Sandi is free software: you can redistribute it and/or modify it under the terms of the GNU
General Public License as published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version. It comes with no warranty. See
[LICENSE](LICENSE), and [NOTICE](NOTICE) for bundled fonts, the word list and other third-party
material.
