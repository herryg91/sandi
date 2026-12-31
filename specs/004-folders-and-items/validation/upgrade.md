# Version 3 upgrade validation

2026-12-31 · macOS 14.7.2, Apple M3 Pro · Go 1.27.5

`make test-crypto test-threats test-crash test lint nonet logscan` passed. Both released fixtures still match the [baseline checksums](baseline.md).

## Desktop harness

The existing Fyne test harness ran the walkthrough against copies of the sample created by Sandi 0.3.0. The 0.3.0 tag also wrote the rival file and checked it could open the kept copy and refuse the upgraded vault. The harness used isolated preferences and temporary files.

| Walkthrough | Result |
| --- | --- |
| 1 | Search, reveal, copy and download worked. The opened version 2 file stayed byte-for-byte identical. |
| 2 | The dialog listed the free-text URL. Cancel preserved the draft and file. Approval kept the explicit HTTPS address, added HTTPS to the bare address and removed the free-text value. |
| 3 | The exact kept file opened in 0.3.0 with the original URL. Version 0.3.0 refused the upgraded file and preserved its bytes. |
| 13 | Reload took the other device's version without writing. Keep mine asked and kept an exact copy of the rival. Save mine as a copy asked, preserved the rival, and selected the copy at the next launch. |

The native desktop walkthrough is pending. The Computer Use host reported that permission was missing when the isolated build was opened.

## Android 15 emulator

A vault made by 0.3.0 opened, and viewing it left its checksum as it was. The first save asked, and the list had the free-text URL with its title.
Cancel kept the form. Approval saved the vault and kept the old file as `.pre-v3-…bak`. That copy was not opened in 0.3.0 there.

The screen reader's list left out the removed texts, because they are in a part that scrolls. This is fixed.

## Constitution review

| Principle | Finding |
| --- | --- |
| III · Untrusted storage | Both released fixtures are still readable. Legacy free-text URLs are listed inside the unlocked upgrade dialogs. Version 3 retains the existing authenticated envelope. |
| V · Durability | Approval is tied to the checked file. A save that replaces version 1 or 2 keeps a verified exact copy first. Conflict copies leave the other file intact. Repository tests cover the session and disk version combinations, lack of a kept copy, a changed source, capacity and interruptions around publication. |
| VII · Tests | Domain tests exercise approval, decline, stale requests, failed writes and conflicts. Usecase tests check last-vault persistence and settings. The Fyne harness tests URL validation, the upgrade dialogs, cancellation and the conflict choices. |
