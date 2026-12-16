# ConflictDialog

Asks what to do when the vault file changed on disk since it was opened: three equal choices, no default.

- **Consumer provides**: which change is unsaved, and the three handlers.
- Three choices, each a full-width button with a one-line consequence. None is `key`: the user must read.
- Over `scrim`; Escape and the window close do not pick a choice, the change stays unsaved and the dialog returns on the next save.
- Don't: auto-choose after a timeout; word it as an error ("Conflict!").
- Fyne: `dialog.NewCustomWithoutButtons` holding three buttons.
