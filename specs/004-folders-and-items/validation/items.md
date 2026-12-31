# Items with several credentials

2026-12-31 · macOS 14.7.2, Apple M3 Pro · Android 15 emulator · uncommitted work on `e31a186` · T049

T049 stays open: no person walked through the desktop app and no physical phone was available.
Desktop means the real screens in Fyne's test window. The emulator was driven through the labels that TalkBack reads.

| Step | Desktop | Emulator |
| --- | --- | --- |
| 4 · Several credentials in one form | Pass: one save, one open row, a page for each | Not tried. A PIN was added to a saved item instead |
| 6 · Add later, order, rename, delete | Pass: the others do not change | Adding passed. The rest was not tried |
| 7 · Copy a PIN, then recovery codes | Copy works for both, as planned | The PIN has Copy and the notice appears. Text of several lines has no Copy, and the page says why. The time of the clearing was not checked again |
| 8 · Leave a form | Pass for every way out, with no change, a change and a change undone, and for a lock | Back closes the keyboard, then asks. Discard returns to the page |

## Found and fixed here

| Problem | Fix |
| --- | --- |
| On Android the first tap in a dialog was lost when a button had the focus. Fyne opens the keyboard for it, and the tap only closed that | Only text fields take the focus on Android |
| On Android 15 the keyboard covered the field that was typed in, in forms and dialogs. Found by the owner on a phone | The page gets shorter by the height of the keyboard and scrolls the field into view. Seen on the emulator. `TestKeyboard_*` |
| On Android a finger that started on a field opened the keyboard and did not scroll the page. Found by the owner on a phone | Only a finished tap opens it, and the movement scrolls the page. Seen on the emulator. `TestKeyboard_OnlyATapOpensIt`, `TestKeyboard_DragFromAFieldScrollsThePage` |
| Save with a refused URL seemed to do nothing when the field was out of view. Found by the owner on a phone | Save leads to the field and its reason. `TestItemForm_RefusedURLIsShown` |
| A conflict over a new folder closed the open form and lost its draft | The form stays open. `TestConflict_OverAFolderKeepsTheOpenForm` |
| An upgrade beside an open form made it refuse a URL that was not touched | An edit says whether the URL was changed. `TestUpgrade_BesideAnOpenForm` |
| The generator could set another password while the form was saved | It waits for the save. `TestItemForm_GeneratorClosedDuringSave` |
| Opening an item in the list scrolled back to the item on the page | The list stays where it is. `TestItemList_ArrowKeepsTheScrollPosition` |
| The notice after a copy covered Save, Cancel, Edit and Delete for up to 30 seconds | It sits above them. `TestCopy_NoticeLeavesTheButtonsFree` |
