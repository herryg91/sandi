# Clipboard

**Package**: `internal/pkg/clipboard` · **Why**: [research R12](../../specs/001-vault-basics/research.md)

## Desktop (macOS, Windows, Linux)

1. **Copy** puts the value on the system clipboard and keeps its own copy as bytes. A new copy
   replaces the old one and restarts the timer.
2. The timer is the vault's clipboard setting: 10–30 seconds, 30 by default.
3. **When the timer ends**, Sandi reads the clipboard. It clears it only if it still holds the
   value Sandi put there (compared in constant time). If the user copied something else in the
   meantime, that is left alone.
4. **Lock and quit** clear it the same way, at once.

The toast says what was copied and counts down: "Password copied. Clears in 30 s".

## Android

1. **Copy** puts the value on the clipboard marked sensitive, so the system's clipboard preview
   shows dots. It sets a timer and an exact alarm for the same moment.
2. **When the timer ends**, Sandi clears the clipboard without looking at it: since Android 10 an
   app in the background cannot read the clipboard. It clears only if a value Sandi copied may
   still be there, so a lock with nothing copied leaves the clipboard alone.
3. **The alarm** matters when Android has frozen Sandi in the background, which it does about
   10 seconds after Sandi leaves the screen: a frozen app's timer does not run. The alarm wakes
   Sandi at the deadline, and the overdue timer clears at once. Exact alarms need no permission
   while the app targets Android SDK below 31; the fyne tool builds for SDK 29.
4. **Lock** clears it at once and cancels the alarm.

## Limits

- Fyne's clipboard takes a string, which cannot be zeroed (S6 in
  [sealing](sealing.md#copies-outside-sandis-control)).
- Clipboard history and sync tools of the system (for example Windows clipboard history) may
  keep their own copy. Sandi cannot reach those.
- On Android the value passes through a Java `String`, which cannot be zeroed either.
- On Android 10–12, Fyne's alarm receiver may post an empty notification when the alarm fires;
  Sandi cancels its notifications when it clears. Not tested: the emulator here runs Android 15.
- If Android kills Sandi rather than freezing it, nothing runs until Sandi is opened again; the
  system's own clipboard clean-up then applies.
