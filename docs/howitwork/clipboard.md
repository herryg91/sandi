# Clipboard

**Package**: `internal/pkg/clipboard` · **Why**: [research R12](../../specs/001-vault-basics/research.md)

## Desktop (macOS, Windows, Linux)

1. **Copy** puts the value on the system clipboard and keeps its own copy as bytes. A new copy
   replaces the old one and restarts the timer.
2. The timer is the vault's clipboard setting: 10–30 seconds, 30 by default.
3. **When the timer ends**, OnePass reads the clipboard. It clears it only if it still holds the
   value OnePass put there (compared in constant time). If the user copied something else in the
   meantime, that is left alone.
4. **Lock and quit** clear it the same way, at once.

The toast says what was copied and counts down: "Password copied. Clears in 30 s".

## Limits

- Fyne's clipboard takes a string, which cannot be zeroed (S6 in
  [sealing](sealing.md#copies-outside-onepasss-control)).
- Clipboard history and sync tools of the system (for example Windows clipboard history) may
  keep their own copy. OnePass cannot reach those.
- Android is not built yet; its clipboard marks the clip as sensitive and is planned for Phase 10.
