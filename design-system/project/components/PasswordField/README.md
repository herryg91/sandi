# PasswordField

A masked text field for a password the user types: the master password, or an entry's password.

- **Consumer provides**: label, value, on-change, an error message when invalid.
- Always masked while typing; Show is a text button that reveals until pressed again or the field loses focus.
- The field tells the keyboard not to learn or suggest (no autocorrect, no spellcheck, no personalised learning).
- Errors sit under the field in `danger`, one short sentence: "Passwords do not match".
- Don't: put the strength meter inside the field (StrengthMeter sits under it); prefill a master password.
- Fyne: `widget.NewPasswordEntry()`; on Android set the input type to visible-password-off and no suggestions.
