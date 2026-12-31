# Validate folders and items

[Requirements](spec.md) · [UI](contracts/ui.md) · [Operations](contracts/operations.md) · [Format](contracts/vault-format.md)

Run from the repository root. Use sample data and copies only, never a real vault.

## 1. Prepare

```sh
go version          # 1.27.5
go mod verify
shasum -a 256 testdata/vault-v1.sandi testdata/vault-v2.sandi
```

The two sums start with `74d58e8b` and `ff429f7f`. They must be the same at the end.

Keep a build of Sandi 0.3.0. With it, make `old.sandi` with these items and a test-only master password.

| Title | Type | URL | Expected after the upgrade |
| --- | --- | --- | --- |
| Demo bank | Login | `https://bank.example.com` | Unchanged |
| Demo shop | Login | `shop.example.com` | `https://shop.example.com` |
| Demo music | Login | `Music app` | Removed, and listed before |
| Demo codes | Secret Text, 3 lines, with notes | | Unchanged |
| Demo key | Secret File, 2 KB | | Same bytes |

## 2. Automatic checks

```sh
make test
make test-crypto
make test-threats
make test-crash
go test -race ./...
make lint nonet logscan licenses-check notices-check
make bench
```

| Area | Must be covered | For |
| --- | --- | --- |
| Codec | Round trips of 1, 2 and 3 (old writers in test files only). Every limit, one below and one above. Unknown folder, two equal IDs, count 0 and 21. Fuzzing of all three readers | FR-001, FR-023 |
| Upgrade | Each row of the [R4 table](research.md#r4--when-to-ask-for-the-upgrade). Decline, approve, no room for the copy, changed between question and answer. The kept copy has the old file's exact bytes | FR-023, SC-003 |
| URL | Each row of the [R5 table](research.md#r5--cleaning-the-url-field), in the form and in the upgrade, a scheme in upper case, and the list again after a conflict | FR-012, FR-024 |
| Secrets | Merge and reorder call Reveal for notes only. A secret sealed for one credential does not open for another | FR-015 |
| All or nothing | Every operation of the data model with a failing write, a conflict, a lock and a decline: the vault before and after is equal | FR-010, SC-005 |
| Readable | Every pair of kinds, in both directions, on pages and in Add item, and the generator | FR-014, SC-002 |
| Leaving | Every way out with no change, a change, and a change that was undone | FR-010 |
| Memory and side leaks | Existing scans with folder names, credential names and several secrets in one item | FR-016 |
| Search | 1,000 items with 3,000 credentials under 100 ms, one row per item, and words found in different places | FR-020, SC-006 |

## 3. Walk through

Do this on macOS, Windows, Linux and an Android phone, with networking off.

| # | Do | Expect |
| --- | --- | --- |
| 1 | Open `old.sandi`. Search, reveal, copy, download. | No question. The file's checksum does not change. |
| 2 | Edit the title of Demo music and Save. Cancel, then Save again and accept. | The question lists `Music app`. Cancel keeps the form. After accepting, the values are as in the table. |
| 3 | Open the kept `.pre-v3-` copy in Sandi 0.3.0, and the upgraded vault too. | The copy opens with every value, also `Music app`. The upgraded vault is refused and unchanged. |
| 4 | Add Demo app with a login, a PIN and a file in one form. | One save. One open row with 3 credentials. Three pages. |
| 5 | Show the password in the form, then the PIN. Repeat on the pages with Reveal. | Only the last one is readable. |
| 6 | Add recovery codes to it later. Reorder, rename, delete one. | The others do not change. |
| 7 | On Android copy the PIN, then try the recovery codes. | The PIN is copied and cleared in time. The codes have no Copy and the page says why. |
| 8 | Leave an untouched form, a changed form, and a form with the change undone. Then lock during a changed form. | Only the changed form asks. The lock does not wait. The notice appears after unlock. |
| 9 | Create Work while moving 50 items to it. | One save, under a minute. |
| 10 | Search inside Work for something outside it. | The number of matches elsewhere, and one action to show them. |
| 11 | Merge Demo codes into Demo shop. | The preview matches the result, also when this is the first save of an older vault. Secrets and notes are the same. |
| 12 | Delete a folder once with keeping and once with deleting its items. | The first moves the items to No folder. The second names their number. |
| 13 | Change the vault on two devices, one still on version 2. Try all three conflict choices. | Keep mine and Save mine as a copy ask first. After the copy, the next start opens the copy. |
| 14 | Do 2 and 4 to 13 with the keyboard only, and with the platform's screen reader. | Every action can be reached and names its credential. |

## 4. Record

- **SC-001** One first-time user per platform does step 4 with a login and a PIN, and finds the PIN later, without help.
- **SC-004** The time of step 9. **SC-006** The longest and the 95th percentile of 100 searches on a laptop and a mid-range phone.
- **SC-007** Count the actions to copy a password from the list, in 0.3.0 and now.
- Unlock time and peak memory with a vault near 64 MiB, compared with 0.3.0.
- Device, system and app version for each. No vault content.
