# SearchField

The filter at the top of the item list; matches title, URL, username and credential names as the user types, never passwords or notes.

- **Consumer provides**: the query value and an on-change handler; the count of matching items for the caption.
- Filters on every keystroke; no search button, no submit.
- Clear appears only when the field has text.
- Placeholder in `ink-faint` says what it searches: "Search title, URL or username".
- Don't: highlight matched text inside a password; search notes (a secret could be matched on screen).
- Fyne: `widget.Entry` with `OnChanged`, placed in the list pane's top bar.
