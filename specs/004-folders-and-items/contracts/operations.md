# Operations

[Data model](../data-model.md) · [UI](ui.md) · [Format](vault-format.md)

These are contracts inside the app. One user action calls one usecase method. A method that saves returns a `SaveOutcome`: saved, or
nothing written and a question for the user.

## Usecases

| Usecase | Method | Result and rule |
| --- | --- | --- |
| `safekeeping` | `ListItems(query, folder)` | `Listing` ([R12](../research.md#r12--listing-folders-and-search-in-one-call)) |
| | `Item(id)` | `ItemView`, no secret |
| | `Credential(id)` | `CredentialView`. Also the page of an item with one credential. |
| | `RevealPassword(credential)`, `RevealText(credential)` | One secret. Refused for another kind and for a file. |
| | `CanCopy(credential summary)` | False without a secret, for a file, and for a secret text that is not `Short` where the clipboard is not guarded |
| | `Copy(credential, field)` | Username, password or text. The notice names the credential if the item has several. Same rule as `CanCopy`. |
| | `AddItem(input)`, `UpdateItem(item, edit)`, `DeleteItem(item)` | One save for the whole form |
| | `AddCredential(item, input)`, `UpdateCredential(credential, input)`, `DeleteCredential(credential)` | One save. Nothing outside the credential changes but the item's updated time. |
| | `DecideUpgrade`, `SaveAsCopy`, `ResolveConflict`, `GeneratePassword`, `CopyGenerated`, `PendingChange` | As today. `DecideUpgrade` also stores the new location when the approved save made a copy ([R4](../research.md#r4--when-to-ask-for-the-upgrade)). |
| `tidy` (new) | `AddFolder(name)`, `RenameFolder(folder, name)` | One save |
| | `DeleteFolder(folder, withItems)` | One save for the folder and its items |
| | `MoveItems(items, folder choice)` | One save, which can also create the folder |
| | `PlanMerge(keep, items)` | `MergePlan`. Writes nothing. |
| | `MergeItems(keep, items)` | One save. Works the plan out again from the vault, never from what the screen sent. |
| `transfer` | `BeginUpload(editor, slot, saved credential)` | Editor 0 starts a form and slot 0 a new file credential in it ([R8](../research.md#r8--several-files-in-one-form)) |
| | `CloseSlot(editor, slot)` | Drops one file: Remove, or another type |
| | `FinishUpload`, `CloseEditor`, `Cancel` | As today |
| | `BeginDownload(credential, master)`, `FinishDownload` | As today, for one credential. An approval covers that file only. |
| `access`, `setting`, `backup` | | Unchanged. A settings save of an older vault asks for the upgrade through the same `SaveOutcome`. |

`IVault` gets the same operations without the clipboard and the preference. `IRepositoryVault` changes in three places: `SaveCheck`
gains the session's format, `NewEntryID` becomes `NewID`, and `StageFile` seals for a credential ID.

## Save

One private step in the domain serves every operation, as today. New parts are marked.

1. Build the new vault. Check limits and references. Nothing has changed yet.
2. **Clean the URLs in a copy** and collect the removed texts.
3. The repository checks the formats, the size **in version 3** and whether the folder allows a safe save.
4. **If the open vault or the file on disk is older than version 3**, hold the request and return the question with the removed texts.
5. After approval, or if there was nothing to ask, check that the file on disk is the one that was checked. If not, enter Conflict.
6. For an older file, write and verify the separate copy.
7. Replace the file atomically. Then, and only then, the new vault is the open one.

| Outcome | File | In memory |
| --- | --- | --- |
| Saved | New | New, with cleaned URLs |
| Declined | Unchanged | Unchanged, the form is still filled in |
| Refused by a limit or rule | Unchanged | Unchanged, the form is still filled in |
| Unsafe storage or no copy possible | Unchanged | Unchanged. Offers Save as a copy, with the same list of removed texts. |
| Write failed | Old or new, never a mix | The change stays until the lock, URLs as they were |
| Changed on disk | Unchanged | Conflict holds the whole change, URLs as they were |
| Locked meanwhile | Old or new | Nothing. The user is told after unlock. |

## Names of a pending change

`Added Demo bank`, `Added PIN to Demo bank`, `Edited …`, `Deleted …`, `Moved 12 items to Work`, `Merged 2 items into Online shop`,
`Created folder Work`, `Renamed folder Work`, `Deleted folder Work and 12 items`. They are shown in the conflict dialog of an unlocked vault only.

## Errors

New codes, with static English messages that name no title, folder or path.

| Code | Message says |
| --- | --- |
| `ITEM_URL_INVALID` | Start with http:// or https://, or leave it empty |
| `ITEM_CREDENTIALS_FULL` | An item can hold at most 20 credentials |
| `ITEM_ORDER_INVALID` | The order must include each credential once |
| `ITEM_CREDENTIAL_REQUIRED` | An item needs at least one credential |
| `CREDENTIAL_NAME_REQUIRED` | Give the credential a name |
| `CREDENTIAL_NOT_FOUND` | This credential no longer exists |
| `FOLDER_NAME_INVALID` | Enter a name of 1 to 50 characters |
| `FOLDER_NAME_RESERVED` | The name is reserved |
| `FOLDER_EXISTS` | A folder already uses that name |
| `FOLDER_NOT_FOUND` | This folder no longer exists |
| `FOLDER_LIMIT` | The vault can hold at most 100 folders |
| `MERGE_SELECTION_INVALID` | Select at least two items and choose which one to keep |
| `MERGE_NOTES_TOO_LONG` | The joined notes would be too long. Shorten them first. |

The strings of existing codes stay, their messages say item instead of entry ([R14](../research.md#r14--names-in-code-and-error-codes)).
