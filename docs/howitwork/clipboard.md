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

The toast says what was copied and counts down: "Password copied. Clears in 30 s". In an item with
several credentials it names the credential: "PIN copied". Because the
clipboard is compared before it is cleared, a secret text can be copied here too
(`Clipboard.Guarded()` is true).

A secret text field never lets the system copy or cut from it, also while it is shown; only Sandi's
own **Copy** does, so nothing lands on the clipboard without a timer.

## Android

A password, a username and a **short secret text** (one line, at most 1,024 bytes, such as a PIN) can be copied. A longer
text is refused by the usecase, because `Clipboard.Guarded()` is false, and the screens do not offer it. Since Android 10
an app that is not in front can read neither the clipboard nor its description, so it cannot tell its own text from
something copied later. It could clear on time or spare the user's own copy, but not both
([measurements](../../specs/003-add-secret-types/validation/platforms.md)). For a short code clearing on time is worth more
([why](../../specs/004-folders-and-items/research.md)).

1. **Copy** puts the value on the clipboard marked sensitive, so the system's clipboard preview
   shows dots. It sets a timer and an alarm for the same moment.
2. **When the timer ends**, Sandi clears the clipboard without looking at it: since Android 10 an
   app in the background cannot read the clipboard. It clears only if a value Sandi copied may
   still be there, so a lock with nothing copied leaves the clipboard alone.
3. **The alarm** matters when Android has frozen Sandi in the background, which it does about
   10 seconds after Sandi leaves the screen: a frozen app's timer does not run. The alarm wakes
   Sandi, and the overdue timer clears at once. Below Android 12 the alarm is exact: it fires at
   the deadline. Sandi targets SDK 35 and declares no permission, and from Android 12 on an exact
   alarm then needs one (`SCHEDULE_EXACT_ALARM`), so there the alarm is inexact: Android may
   deliver it later, by up to about three quarters of the clear delay (a 30-second clear: between
   30 and about 52 seconds), and later still when the phone is idle (Doze). If the user has allowed
   exact alarms for Sandi, it is exact again.
4. **Lock** clears it at once and cancels the alarm.

## Limits

- Fyne's clipboard takes a string, which cannot be zeroed (S6 in
  [sealing](sealing.md#copies-outside-sandis-control)).
- Clipboard history and sync tools of the system (for example Windows clipboard history) may
  keep their own copy. Sandi cannot reach those.
- On Android the value passes through a Java `String`, which cannot be zeroed either.
- On Android 10–12, Fyne's alarm receiver may post an empty notification when the alarm fires;
  Sandi cancels its notifications when it clears. Not tested: the emulator here runs Android 15.
- From Android 12 on, when Android has frozen Sandi in the background, the clipboard may be
  cleared later than the countdown showed (the inexact alarm, step 3). The spike in research R12
  measured 52.6 s for a 30 s clear with an inexact alarm, so SC-007 does not hold there. R12 chose
  the exact alarm at target SDK 29; at target SDK 35 an exact alarm needs `SCHEDULE_EXACT_ALARM`
  or `USE_EXACT_ALARM`, and R15 allows no permission. Decided (R12, 2026-12-16): no permission, an
  inexact alarm, and SC-007 holds on Android only while Sandi is not frozen or below Android 12.
- If Android kills Sandi rather than freezing it, nothing runs until Sandi is opened again; the
  system's own clipboard clean-up then applies.
