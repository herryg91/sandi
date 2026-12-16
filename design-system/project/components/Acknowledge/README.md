# Acknowledge

A boxed checkbox the user must tick before an irreversible step: creating a vault without recovery.

- **Consumer provides**: the sentence (first person, plain: "I understand that…") and the checked state.
- The primary action stays disabled until it is ticked.
- The whole box is the target, not just the square.
- Don't: pre-tick it; use it for ordinary settings; use more than one per screen.
- Fyne: `widget.Check` inside a bordered container (`line-strong`, `radius-md`, `sunken`).
