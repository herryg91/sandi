# Screens

The eight screens of the first release (spec 001, vault basics) and what each is built from. Desktop shows the entry list and the detail pane side by side (list `pane-w` wide); the phone shows one at a time.

| Screen | Ground | Built from | The one key action |
|---|---|---|---|
| Welcome | `vault` | `display` name, two buttons | Create new vault |
| Create vault | `vault` | PasswordField ×2, StrengthMeter, Acknowledge | Create vault (disabled until acknowledged) |
| Unlock | `vault` | UnlockPanel | Unlock |
| Entry list | `ground` | SearchField, EntryRow list, ClipboardToast | Add entry |
| Entry details | `raised` pane | SecretText, text buttons Reveal / Copy | none (Copy is a text button) |
| Entry form | `raised` pane | fields, PasswordField, Generator | Save |
| Settings | `ground` | fields, chips | Save |
| Changed on another device | `scrim` over the list | ConflictDialog | none: three equal choices |

## Rules across screens

- Welcome and Unlock end with the app's version in `caption`, `ink-muted`, centred; on Unlock it sits under the card.
- The lock action is always visible on unlocked screens, top right on desktop, in the top bar on the phone.
- On lock, `scrim` covers the app and the content is removed; the unlock screen comes back on `vault`.
- On Android the app sets the secure window flag: no screenshots, blank recent-apps preview.
- The phone keeps every control at `control-h` or taller; the desktop may not go smaller either.
