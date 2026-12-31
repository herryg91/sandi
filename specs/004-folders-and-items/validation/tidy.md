# Move and merge

2026-12-31 · T077

T077 stays open for the phone and for the time of step 9 (SC-004), which needs a person.

| Step | Desktop, Fyne's test window | Android 15 emulator |
| --- | --- | --- |
| 9 · Move into a new folder | Pass, 50 items in one save | Pass with 3 items, in one save |
| 11 · Merge | Pass: the result equals the preview, also as the first save of an older vault | Pass twice, after the fix of the [lost tap](items.md#found-and-fixed-here) |

The parts of a dialog that scroll were missing from the screen reader's list. Now they are read: `TestTidy_DialogsAreSpoken`.
