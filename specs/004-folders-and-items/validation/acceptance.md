# Acceptance

2026-12-31 · T084 and T086

The owner skipped the remaining device and user checks on 2026-12-31, here and in the other records of this folder. What was not run is still listed as missing. Networking was not switched off for any run below.

| Platform | What was run | Missing |
| --- | --- | --- |
| macOS | All steps in Fyne's test window, [upgrade](upgrade.md), [items](items.md), [readable](readable.md), [folders](folders.md), [tidy](tidy.md) | A person at the real window |
| Linux | The short test suite in a container | The walkthrough |
| Android 15 emulator | Parts of steps 1, 2, 5 to 9, 11 and 12 | Steps 3, 4, 10 and 13, and a physical phone |
| Windows | Nothing | Verification deferred as of 2027-01-01 |

| Criterion | State |
| --- | --- |
| SC-001 First-time users | **Not tested** |
| SC-002 One readable secret | Pass on the desktop |
| SC-003 Older vaults | Pass on the desktop, with 0.3.0 opening the kept copy |
| SC-004 50 items in under a minute | One save. **The time was not measured** |
| SC-005 Nothing lost | Pass: 12 operations, each with a failed write, a conflict, a lock and a declined upgrade |
| SC-006 Search | Pass on a laptop. **Phone not tested** |
| SC-007 Copy from the list | One credential: one tap, as in 0.3.0. Several: two, open the item and copy |
