# UI contract

[Mockups](../mockups/requirements.html) · [Screen flow](../diagrams/screen-flow.html) · [Operations](operations.md)

The mockups are the reference for texts, order and layout. This page holds what they cannot show.

## Screens and parts

| Screen | Made of | Buttons at the bottom |
| --- | --- | --- |
| Item page, several credentials | Item information, names of the credentials, Add credential | Edit item, Delete item |
| Item page, one credential | Item information, the credential, Add credential | Edit, Delete |
| Credential page | Item information, that credential | Edit credential, Delete credential |
| Add item | Item fields, 1–20 credential blocks, Add credential | Save, Cancel |
| Edit | Item fields, one credential block | Save, Cancel |
| Edit item | Item fields, order of the credentials | Save, Cancel |
| Add credential, Edit credential | One credential block under the item's title | Save, Cancel |

Four parts in the UI kit serve all of them: item information, item fields, credential block and bottom bar. A screen puts parts together and
makes its one usecase call. No screen has its own version of a part. The bottom bar stays in place while the page scrolls.

## List

- One list with three kinds of rows: an item with one credential, an item with several, and a credential.
- Reused rows get their icon, name, spoken name, Copy and target together, so an action never belongs to the row's previous item.
- The arrow has its own target of at least 44 units and its own spoken name, `Show the credentials of Demo bank`.
- The folder choice is always above the list. In its menu every folder has Rename and Delete at the end of its row. Rename, and Cancel in New folder, Rename and Delete, go back to the dialog before.
  A folder that is open stays open while another one is changed. With a search in one folder, `3 more in All items` shows them all.
- The field in use stays in view above a phone's keyboard, on pages and in dialogs. Only a tap opens the keyboard: a finger that moves scrolls the page. Save with a refused URL leads to that field.
- After a save the item is visible. If it is in another folder than the open one, the list changes to that folder.
- Selecting shows only items. A change of search or folder removes from the selection what is no longer shown.

## One readable secret

The app holds one reference to what is readable ([R10](../research.md#r10--one-readable-secret)). These replace it: Reveal, Show in any credential block, and Generate.
Hide, leaving, Save and the lock clear it. Copy and Download never set it. A revealed secret is not kept when its page is opened again.

## Leaving a form

| Way out | Asks if something would be lost |
| --- | --- |
| Cancel, ‹ Items, another item or credential, Add item, Select, Settings | `Discard changes?` with Discard and Keep editing |
| Closing the window on desktop | The same |
| Back on Android, also while a text field has the focus | The same. From a form it leads where ‹ Items leads. On the list the system handles it, as today. |
| Remove on a credential block | `Remove credential 2?`, only if something was entered in it |
| Another type in a credential block | `Change the type?`, as today |
| Lock, the system ending the app | Never waits. The existing notice appears after unlock if something was lost. |

What counts is the difference from how the form started ([R11](../research.md#r11--leaving-a-form)). The starting type, name and folder and an empty extra block do not
count. A file that was chosen counts, also while it is still being read. Search, opening rows and choosing a folder in the list do not leave the form.

## Upgrade dialog

It lists each text that will be removed with the title of its item, in a part that scrolls if the list is long. With nothing to remove, the list is absent.
`Unable to upgrade this vault` shows the same list before Save as a copy. Cancel returns to the form or the page.

## Keyboard and screen readers

- Tab follows the visual order. A new credential block gets the focus on its type. On Android only text fields take the focus, because Fyne opens the keyboard for anything that has it. After Remove the focus goes to the next block, or the one before.
- Order: Move up and Move down buttons with the credential's name. The focus stays on the moved credential and the new position is announced.
- Actions name their credential: `Reveal PIN`, `Copy PIN`, `Remove credential 2, PIN`. An item with one credential says `Reveal password`, as today.
- Credentials with the same name are told apart by position: `Password, 2 of 3`.
- Test the real trees with VoiceOver, Narrator, Orca and TalkBack.

## Strings that hold vault content

Unchanged register: [sealing](../../../docs/howitwork/sealing.md#copies-outside-sandis-control). Titles, URLs, folder and credential names are strings, as titles
are today. They are wiped with the screen's data on lock and never reach the window title, a log, an error or the preferences. Secrets and notes
cross into strings only where they already do (S1–S7). Each credential block in Add item adds one more such field at a time when the user has just typed it.
