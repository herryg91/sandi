# Research: folders and items with several credentials

**Phase 0** · 2026-12-30 · Baseline `20771c0` · [Requirements](spec.md)

Decisions come from the code as it is and from the approved [mockups](mockups/requirements.html).

## R1 · One domain

**Decision** Folder, Item and Credential all live in the `vault` domain. `Entry` splits into `Item` and `Credential`.

**Rationale** They are in one encrypted file, under one key, and change in one save. A merge or a folder
deletion touches items and folders together and must land whole or not at all. Two domains may not import
each other (Principle VIII), so a `folder` domain would spread that rule over a usecase and two saves.

**Rejected** A `folder` or `credential` domain, for the reason above. A `Credential` list beside the old `Entry`
fields: two shapes for one thing, and every rule written twice. An item with one credential is just an item
whose list has length one.

## R2 · One new usecase, `tidy`

**Decision** Folders, moving many items and merging go in a new usecase `tidy`. Add, edit, delete, reveal and copy
stay in `safekeeping`.

**Rationale** Tidying is its own business case with its own screens (folder menu, selection, merge). `safekeeping`
has 15 methods already. The name is not a domain name, which `cases_test.go` checks.

## R3 · Older formats are read, never written

**Decision** Every save writes version 3. The readers of versions 1 and 2 return the new model directly. Their
writers leave the application and stay only as test helpers.

**Rationale** The owner's choice (spec, Clarifications). `CheckSave` no longer works out the lowest format that fits, so
the rest of the code sees one model and one format to write. The round-trip tests that Principle VII asks for need
the old writers, but the app does not.

**Rejected** Writing versions 1 and 2 as long as the content fits: three writers, and a choice on every save.

## R4 · When to ask for the upgrade

**Decision** Ask when the open vault **or** the file about to be replaced is older than version 3. `SaveCheck` gets
the format of the session next to the format of the file on disk.

| Open vault | File on disk | Action | Ask | Separate copy of the old file |
| --- | --- | --- | --- | --- |
| 1 or 2 | same file | any save | yes | yes |
| 1 or 2 | changed, 1 or 2 | Keep mine | yes | yes, of the file on disk |
| 1 or 2 | changed, already 3 | Keep mine | yes, URLs may be removed | no, the usual `.bak` holds it |
| 1 or 2 | changed | Save mine as a copy | yes | no, nothing is replaced |
| 3 | changed, 1 or 2 | Keep mine | yes | yes, of the file on disk |
| 3 | 3 | any save | no | no |

**Rationale** Today `Save mine as a copy` never asks, and the check looks only at the file on disk. Both would skip
the list of removed URLs that FR-024 requires.

**Found on the way** `DecideUpgrade` does not store the new location as the last vault, because until now no upgrade could
move the vault. After an approved `Save mine as a copy` it must, as `SaveAsCopy` does.

## R5 · Cleaning the URL field

**Decision** `save` hands the repository a cleaned copy of the vault. The change itself stays as the user made it until the
write succeeds. One exported rule, `NormalizeURL`, serves the form and the upgrade.

| Text | Form | Upgrade |
| --- | --- | --- |
| Empty | accept | keep |
| `http://` or `https://` in upper or lower case, a host, no spaces or control characters, at most 2,048 characters | accept | keep |
| An address without a scheme: `shop.example.com/login`, `192.0.2.1:8080`, `localhost:3000` | refuse | put `https://` in front |
| Anything else: `Online shop app`, `ftp://…`, `me@example.com`, or too long with the scheme | refuse | list and remove |

Surrounding spaces are trimmed first. An address has a dot, is `localhost`, or is an IP address, and has no `@`
before the path. In a vault that is not upgraded, a form accepts the old text **if it was not touched**: the user can
fix a title without first cleaning the URL, and the upgrade question then lists the text.

**Rationale** Keeping the uncleaned change means that after a conflict or a failed write the next question lists the
same texts again. An app ID such as `com.example.app` looks like an address and gets `https://`. Nothing is lost, so that is
accepted. The **reader** of version 3 checks length and UTF-8 only, never this rule: a later change of the rule must not
make a vault unreadable.

## R6 · IDs and sealed secrets

**Decision** Every item and every credential has its own 16-byte ID. A credential's secrets are sealed for its own ID and
the notes for the item's ID. Reading version 1 or 2 gives the single credential the same 16 bytes as its item.

**Rationale** The owner of a sealed secret is ID plus field name. Notes use a field name no credential uses, so equal IDs do not
collide. A merge moves credentials with their sealed values untouched: **no password, text or file is opened**, only
notes, which have to be joined. Reusing the ID makes reading repeatable and needs no random numbers.

**Rejected** Sealing for the item's ID plus a position: every reorder and merge would open and seal secrets again.

## R7 · Default names

**Decision** The file stores an **empty name** when the user did not choose one. The app shows User password, Secret or
File from the type. Typing exactly that text counts as not choosing.

**Rationale** Search and merge must know whether a name was chosen (FR-020, FR-022). An empty name says so without an extra flag, and
older vaults need no invented data. In a form an empty name is refused, as FR-003 requires.

**Merge** As in the approved mockup, the credentials of the kept item keep their names. A single, unnamed credential of
another item takes that item's title. FR-022 now says so.

## R8 · Several files in one form

**Decision** A form still has one editor, now with a **slot** per file credential. Each slot has its own reserved credential
ID, its open selection and its last accepted file. Remove and a type change close one slot, leaving the form closes all.

**Rationale** Today the editor holds one file, so a second upload would replace the first. Twenty files of 256 KB
are 5 MB, sealed in memory, which is acceptable.

## R9 · Copying a short secret text on Android

**Decision** `Credential.Short` is true for a text without a line feed or carriage return and of at most 1,024 bytes. It
is worked out when the text is read from the file or entered, and is not stored. `safekeeping` decides from it and
`Clipboard.Guarded()`.

**Rationale** The list must know which rows have Copy without opening every secret. On Android the clip is
cleared at the deadline without checking what it holds, as for passwords since [plan 001](../001-vault-basics/plan.md#complexity-tracking). The
owner accepts that for a PIN. The [plan](plan.md#complexity-tracking) records it.

## R10 · One readable secret

**Decision** The app keeps one reference to whatever is readable now: a revealed secret, a field with Show on, or the generator's
output. Making another one readable first hides that one. The Add form has one generator, which moves to the credential that asked for it.

**Rationale** One place enforces FR-014 on every screen. A rule per screen would be forgotten on the next one.

## R11 · Leaving a form

**Decision** A form compares what it holds with how it started when the user leaves, instead of setting a flag on the first key press.
Every way out asks through the same step: Cancel, ‹ Items, Android's Back, another item, Add item, Select, Settings and closing the window. A lock
and the system ending the app never wait.

**Rationale** A flag cannot tell that a change was undone. In the list, Keep editing must also put the highlight back on the
item being edited, because Fyne moves it before the app is asked.

## R12 · Listing, folders and search in one call

**Decision** `ListItems(query, folder)` returns the rows, the folders with their counts and the number of matches outside the open folder
in one answer. A row says whether it must be open because its title and URL do not hold every word.

**Rationale** One user action is one usecase call, and counts and rows can never disagree. A linear search stays: 1,000 items with 3,000
credentials are about 200 KB of text. The benchmark proves the 100 ms of SC-006.

**List widget** Fyne 2.8.4 can set a height per row (`SetItemHeight`), so items and credentials are rows of one list.

## R13 · Capacity

A version 3 item with one credential takes 35 bytes more than in version 2: 16 for the folder, 1 for the count, 16 for the
credential's ID and 2 for its name. That is at most 350 KB for 10,000 items. A vault within that distance of the
64 MiB limit cannot be upgraded until something is deleted. Sandi says so with the existing message and changes
nothing, and the previous version can still open and shorten it. No practical vault is near this. A shorter folder reference would
save 14 of the 35 bytes, but could then point at the wrong folder after an error.

## R14 · Names in code and error codes

**Decision** Rename `Entry` to `Item` first, in one commit without any change of behaviour. Go constants of errors follow. The code
**strings** such as `ENTRY_NOT_FOUND` stay, because the constitution calls them stable. New errors use `ITEM_`, `CREDENTIAL_` and
`FOLDER_`. The text field widget `ui.Entry` keeps its name: it is Fyne's word for an input.

**Rationale** Several hundred places use the name. Mixed with new behaviour, the rename would hide the changes that need review.

## R15 · Dependencies

None added. `net/url` and `net/netip` parse text and open no connection. `net/url` is already in use.
