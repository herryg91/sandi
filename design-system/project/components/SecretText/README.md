# SecretText

How a saved password is shown: masked as 12 dots by default, revealed in mono with letters, digits and symbols in their own colours.

- **Consumer provides**: the secret (as bytes, released after display), revealed or not, Copy and Reveal handlers.
- Masked is always exactly 12 dots in `secret-mask`, whatever the real length.
- Revealed uses `secret`: letters `char-letter`, digits `char-digit`, symbols `char-symbol`, so `0`/`O` and `1`/`l` are told apart.
- Reveal lasts until Hide, another secret being shown, leaving the page, or the vault locking. Only one secret is readable at a time.
- Sits in a `sunken` well with Reveal and Copy as text buttons.
- Don't: reveal by hover; show the length; select-all on reveal; use the character colours anywhere else.
- Fyne: custom widget drawing one `canvas.Text` per character run in the mono font.
