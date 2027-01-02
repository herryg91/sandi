# Keyboard and screen readers

2026-12-31 · T085

The owner skipped the keyboard walkthrough. VoiceOver, Narrator, Orca and TalkBack were not run.
As of 2027-01-01 the screen reader checks are outside the scope of T085.

What was checked is the list that Sandi hands to a screen reader. Tests check that actions name their credential and that places are
announced. On the Android emulator the same list was read from the system and used to press the buttons, for the steps in [acceptance](acceptance.md).
Two problems were found that way: a part of a dialog that scrolls was left out, and the first tap in some dialogs was lost. Both are fixed.
