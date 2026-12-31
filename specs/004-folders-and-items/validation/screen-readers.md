# Keyboard and screen readers

2026-12-31 · T085

T085 stays open: VoiceOver, Narrator, Orca and TalkBack were not run, and nobody did the steps with the keyboard only.

What was checked is the list that Sandi hands to a screen reader. Tests check that actions name their credential and that places are
announced. On the Android emulator the same list was read from the system and used to press the buttons, for the steps in [acceptance](acceptance.md).
Two problems were found that way: a part of a dialog that scrolls was left out, and the first tap in some dialogs was lost. Both are fixed.
