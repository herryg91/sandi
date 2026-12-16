# EntryRow

One entry in the list: monogram tile, title, username, and a quick Copy password.

- **Consumer provides**: title, username (and URL when titles repeat), selected state, select and copy handlers.
- The monogram is the title's first letter in the mono font on a `hover` tile; selected rows go `key-soft` with a `key` tile.
- Row height `row-h`; text truncates with an ellipsis, never wraps.
- Duplicate titles show the URL after the username so they can be told apart.
- Don't: show favicons or any remote image (the app is offline); show the password, even masked.
- Fyne: `widget.List` item template with a tile, two labels and a low-importance button.
