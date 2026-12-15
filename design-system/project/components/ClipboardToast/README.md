# ClipboardToast

The notice after a copy: a countdown ring and "Password copied. Clears in 30 s".

- **Consumer provides**: what was copied (Username or Password) and the seconds left (from settings, 10–30).
- The ring drains in `key` and turns `warn` for the last 5 seconds; at 0 the toast closes and the clipboard is cleared if it still holds the copy.
- One toast at a time: a new copy restarts it.
- Sits bottom centre, `radius-pill`, `shadow-pop`.
- Don't: show the copied value; let it be dismissed in a way that cancels the clearing.
- Fyne: custom overlay with a `canvas.Arc` for the ring.
