# ItemRow

One row of the item list: an item, or one credential of an opened item.

- **Consumer provides**: title, type icon, selected state, open state, number of credentials, select, open and copy handlers.
- Three kinds: an item with one credential (type tile, Copy); an item with several (stack tile, their number, an arrow); a
  credential (indented, plain icon, Copy). A file, and a credential with no secret, has no Copy.
- Items with several credentials start closed. The arrow has its own `control-h` target and opens the item without selecting it.
- Row height `row-h` for all three; text truncates with an ellipsis, never wraps. A selected row is `key-soft` with a `key` tile.
- While selecting, only items show, each with a tick box in front and no Copy.
- Don't: show favicons or any remote image (the app is offline); show a password, even masked.
- Fyne: one `widget.List` template whose update sets icon, name, spoken name, Copy and target together.
