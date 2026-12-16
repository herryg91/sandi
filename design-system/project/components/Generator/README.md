# Generator

A panel under the password field that makes a random password: output, length, character types, Use.

- **Consumer provides**: length (8–128, default from settings), enabled types, Use / New / Copy handlers.
- Output is always revealed here, in `secret-large` with character colours: the user is choosing it.
- Character types are chips; turning all off shows "Choose at least one character type" and disables Use.
- Use fills the entry's password field, which goes back to masked.
- Don't: generate on every slider pixel without debounce; put more than one key button in the panel.
- Fyne: `widget.Slider` + toggle buttons + the SecretText widget at the large size.
