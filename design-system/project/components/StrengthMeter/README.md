# StrengthMeter

Four segments and a word under a new master password: Weak, Fair, Good, Strong.

- **Consumer provides**: the level (1–4) and one short reason or tip.
- Colour follows the level: 1 `danger`, 2 `warn`, 3–4 `key`. The word always appears too, so colour is never the only signal.
- Weak blocks Create vault; the reason says why.
- Don't: show it on the unlock screen (it would hint at the real password); animate it.
- Fyne: custom widget, four `canvas.Rectangle` segments with `radius-xs` corners plus a caption label.
