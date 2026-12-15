# Button

A button with a verb-first label; `key` fill for the one action a screen exists for, quiet for everything else.

- **Variants**: `key` (at most one per screen: Unlock, Create vault, Save, Use password), quiet (default, `raised` with `line-strong` edge), text (`key-text`, for Reveal, Copy, Generate inside a field), `danger` (only for the confirm step of a destructive action).
- **Consumer provides**: the label (sentence case, verb first), the handler, disabled state.
- Height is always `control-h` (44px), on desktop too.
- Do: "Delete entry" on the confirm step only; the first Delete is a quiet button.
- Don't: icon-only buttons without an accessible name; white text on `key` (use `on-key`); two key buttons side by side.
- Fyne: `widget.Button` with `Importance: HighImportance` for key, `DangerImportance` for danger, `LowImportance` for text.
