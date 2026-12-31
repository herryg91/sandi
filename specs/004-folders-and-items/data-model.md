# Data model: folders, items and credentials

[Plan](plan.md) · [File format](contracts/vault-format.md) · [Operations](contracts/operations.md)

```text
Before (0.3.0)                    After
Vault                             Vault
├─ Settings                       ├─ Settings
└─ Entries  0–10,000              ├─ Folders  0–100      ID, name
   ID, kind, title, times         └─ Items    0–10,000   ID, title, URL, folder, notes, times
   notes                             └─ Credentials 1–20  ID, kind, name
   URL, username, password               username, password   Login
   text                                  text                 Secret Text
   file name, file                       file name, file      Secret File
```

## Entities

| Entity | Field | Rule |
| --- | --- | --- |
| Folder | ID | 16 random bytes, unique, not all zero |
| | Name | Trimmed, 1–50 characters. Unique without regard to case. `All items` and `No folder` are reserved. |
| Item | ID | 16 random bytes, unique among items |
| | Title | Trimmed, 1–200 characters. Duplicates allowed. |
| | URL | Empty, or as in [research R5](research.md#r5--cleaning-the-url-field) |
| | Folder | The ID of an existing folder, or zero for No folder |
| | Notes | UTF-8, 0–10,000 bytes, sealed |
| | Created, updated | UTC milliseconds, updated ≥ created. Any change to the item or its credentials sets updated. |
| | Credentials | 1–20, in the user's order |
| Credential | ID | 16 random bytes, unique among all credentials of the vault |
| | Kind | Login, Secret Text or Secret File. Never changes after it is saved. |
| | Name | Trimmed, 1–200 characters on screen. Empty in memory and in the file when it is the default of its kind ([R7](research.md#r7--default-names)). |
| | Username, password | Login only. 0–200 characters, and 0–1,024 bytes, sealed |
| | Text | Secret Text only. 1–65,536 bytes of UTF-8, sealed, stored exactly as entered |
| | File name, file | Secret File only. A name without a path, and 1–262,144 bytes, both sealed |
| | File size, Short | Worked out while reading or saving, never stored ([R9](research.md#r9--copying-a-short-secret-text-on-android)) |

A credential holds the fields of its own kind only. `SecretOwner` is an ID with a field name: the item's ID for `notes`,
the credential's ID for `password`, `text`, `filename` and `file`.

## What the screens get

| Value | Holds | Never holds |
| --- | --- | --- |
| `Listing` | Rows, folders with counts, count of All items and No folder, number of matches elsewhere | Notes, secrets, file names |
| `ItemSummary` | ID, title, URL, folder, credential summaries, whether search opens the row | The same |
| `CredentialSummary` | ID, kind, shown name, has a secret, short | The secret, the username |
| `ItemView` | The summary and the opened notes, which the caller zeroes | Secrets |
| `CredentialView` | `ItemView`, one credential's summary, its username, its allowed actions, file name and size | Any other credential |
| `MergePlan` | The resulting title, URL, folder, credential names and kinds, the texts that go from a URL field to the notes, and whether notes are joined | Notes, secrets |

Search and sorting run in the domain, so the list and the item page never receive a username.

## What the forms send

| Value | Holds | Rule |
| --- | --- | --- |
| `FolderChoice` | An existing folder ID, or the name of a new folder, or neither | A new folder is created in the same save. |
| `ItemInput` | Title, URL, `FolderChoice`, notes, 1–20 `CredentialInput` | Add item |
| `ItemEdit` | Title, URL and whether it was changed, `FolderChoice`, notes, and either one `CredentialInput` or an order | A URL that was not changed stays as it is stored. The credential only if the item has exactly one. The order must hold every credential ID of the item once. |
| `CredentialInput` | Kind, name, and the fields of the kind. A secret is **kept** or **replaced**. | On an edit an empty secret field keeps the stored one. |

The caller zeroes every byte slice after the call, also after an error.

## Changes to the vault

Every operation builds a complete new `Vault` and gives it to the one `save` step. The old one stays in use until the write succeeds. A changed
item gets its own copy of the credential list, because slices are shared between the two.

| Operation | Effect | Refused when |
| --- | --- | --- |
| Add item | New item at the end, IDs from the repository | 10,000 items, or no or more than 20 credentials |
| Edit item | Its own fields, and the order or the only credential | The order does not match |
| Delete item | The item with its credentials | |
| Add credential | Last of the item | 20 credentials |
| Edit credential | That credential, others untouched | Another kind |
| Delete credential | That credential | It is the only one |
| Create, rename folder | The folder only | Name rule, 100 folders |
| Delete folder | Its items go to No folder, or are deleted | |
| Move items | The folder of each item | An unknown item |
| Merge items | See below | Fewer than 2 items, or a limit |

### Merge

1. The kept item keeps its ID, title, folder, creation time and its credentials with their names.
2. The others follow in list order (title without regard to case, then stored order).
   Their credentials move with their IDs and sealed values. A single unnamed credential takes its item's title as its name.
3. Each URL is first cleaned as in [research R5](research.md#r5--cleaning-the-url-field), but nothing is removed. The URL is the kept item's, or else the first one found.
   Every other different URL, and every text that is not a web address, becomes a line in the notes. So the plan stays the same when the save also upgrades the vault.
4. The notes are opened one by one, joined in the same order with an empty line between, and sealed for the kept item.
5. More than 20 credentials, or notes over 10,000 bytes, refuse the merge and name the limit.

## States

The session states do not change: `NoVault → Locked → Unlocked`, with `Saving` and `Conflict`.

| Event | Result |
| --- | --- |
| First save of an older vault | Held in `UpgradeRequest` with the list of URLs to remove. Decline writes nothing and keeps the form. |
| Write fails | As today: the change stays in memory until the lock. In an older vault the next save asks again. |
| Conflict | As today. The pending change is named, for example `Moved 12 items to Work`. |
| Lock | Drops drafts, slots, requests, selection, open rows and the open folder. Nothing of them is stored. |

| On screen only | Lifetime |
| --- | --- |
| Open folder, open items, search text | Until the lock. A new search closes what it opened. |
| Selection | Until it is used or cancelled. Items that leave the list leave the selection. |
| The one readable secret | Until another one, Hide, leaving the page or the lock |
