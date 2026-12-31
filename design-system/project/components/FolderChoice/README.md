# FolderChoice

A control-high row that names the open folder, and the menu it opens.

- **Consumer provides**: the folders with their number of items, the open one, and handlers for choosing, New folder, Rename and Delete.
- Order of the menu: All items, the folders by name, No folder, then New folder. Every folder has Rename and Delete, two icon buttons at the end of its row.
- Above the list it is always there; without a folder the menu has only All items and New folder. In a form it is always there and starts at "No folder".
- The open folder is `key-soft` with `key-text`. The number is `ink-muted`, at the end of the row. A long name truncates.
- Deleting a folder asks what happens to its items. Keeping them is chosen at first; the `danger` button names how many go.
- Don't: show it as a lock or a second vault. A folder is no security boundary.
- Fyne: `NewButton(name, ButtonRow, …)`; the menu is a `NewModal` with the same rows.
