# Auto-lock

**Packages**: `internal/usecase/access`, `internal/pkg/syslock`, `internal/ui` · **Why**: [research R11](../../specs/001-vault-basics/research.md)

## What locks the vault

Every second the UI calls `CheckIdle` with the latest signal from `syslock`. The vault locks when:

| Signal | How it is detected |
|---|---|
| Idle for the auto-lock time (1–60 minutes, 5 by default) | the time since the last activity: any usecase call, or typing in a form |
| The computer slept | macOS and Linux: the wall clock jumped more than 5 s ahead of the monotonic clock, which stops during sleep. Linux also listens for logind's `PrepareForSleep` |
| The screen locked | macOS: `CGSSessionScreenIsLocked`, read every 2 s. Windows: the input desktop cannot be opened. Linux: logind's `Lock` signal and the session's `LockedHint` |
| The phone app was in the background more than 30 s | the app's lifecycle events (phone only) |
| The user pressed Lock, or quit | directly |

On Windows the monotonic clock keeps running during sleep, so a sleep is caught by the locked
screen on wake, or as idle time.

On the same tick the UI asks `LockIn` for the time left before the idle lock and writes it on the
Lock button, rounded up to the second: "Lock · 4:59". It is the auto-lock time minus the time
since the last activity, and 0 when the vault is locked. Only idle time is counted down: a sleep,
a screen lock or a long background still locks at once.

## What a lock does

1. Clears the clipboard if it still holds what Sandi copied.
2. Destroys the session key, drops every entry and the sealed master password.
3. Clears every secret field on screen and closes any dialog, then shows the unlock screen.
4. If a form had unsaved edits, or a save had failed, the user is told after the next unlock:
   "The vault locked before your last change was saved, so that change was discarded."

On the phone, coming back after more than 30 s in the background locks before anything is drawn.

If Android has already locked the vault when Sandi returns to the foreground,
Sandi switches any open Settings or entry view to Unlock. An Android share that
already launched can continue to serve the independent encrypted copy.
