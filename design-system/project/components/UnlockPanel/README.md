# UnlockPanel

The locked state: which vault, the master password, Unlock; on `vault`, the deepest ground.

- **Consumer provides**: vault file name and path, the password value, an error state, Unlock and Open-another handlers.
- The failure notice is one sentence for every failure: "Wrong master password or damaged vault file."
- No strength meter, no Show button, no hint, no recovery link. Help text, if any, says "There is no recovery."
- Desktop: centred card `pane-w` wide. Phone: full width with `space-6` gutters.
- Don't: show any entry data, count or preview behind it; autofill the password.
- Fyne: a `container.NewCenter` with a card container; background `vault`.
