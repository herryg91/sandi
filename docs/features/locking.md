# Locking

**Spec**: Story 5 · How it works: [auto-lock](../howitwork/auto-lock.md)

## What it does

Locking closes the vault in memory: every entry and key is dropped, the clipboard is cleared,
and the unlock screen comes back. The file on disk is not touched.

## When it happens

- **Lock** in the top bar, on every unlocked screen. The button counts down to the auto-lock,
  for example "Lock · 4:59" (only "4:59" beside the lock icon on the phone). Any activity starts
  the count again.
- After the auto-lock time with no activity: 5 minutes by default, 1–60 in [settings](settings.md).
- When the computer sleeps or its screen locks.
- On the phone, after more than 30 seconds in the background.
- When you quit.

## Unsaved changes

A form you were filling in when the vault locked is discarded. After the next unlock, Sandi
says so: "The vault locked before your last change was saved, so that change was discarded."

If a change was being written at that moment, nobody can say whether it arrived, and Sandi says "Check
your last change" instead.

## Files on their way

- A lock closes the file or folder picker's question: an answer that comes later is dropped.
- A download stops at a lock. Nothing is made if it had not started, and a copy that is not complete is
  removed. If Sandi cannot remove it, it asks you to check the folder.
- An uploaded file that was not saved with its entry is gone, and the original on disk is untouched.

## Limits

- Activity means using Sandi: choosing, searching, copying, typing in a form. Moving the mouse
  alone does not keep the vault open.
- On the phone, choosing a file or a folder counts as time in the background. After 30 seconds in the
  picker the vault locks.
