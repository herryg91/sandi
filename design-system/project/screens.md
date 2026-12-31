# Screens

The screens (specs 001, 003 and 004) and what each is built from. Desktop shows the item list and the detail pane side by side (list `pane-w` wide); the phone shows one at a time.

| Screen | Ground | Built from | The one key action |
|---|---|---|---|
| Welcome | `vault` | `display` name, two buttons | Create new vault |
| Create vault | `vault` | PasswordField ×2, StrengthMeter, Acknowledge | Create vault (disabled until acknowledged) |
| Unlock | `vault` | UnlockPanel | Unlock |
| Item list | `ground` | SearchField, FolderChoice, ItemRow list, ClipboardToast | Add item |
| Item list, selecting | `ground` | SearchField, the number selected, ItemRow list with tick boxes | Move to folder (Merge is quiet) |
| Item page | `raised` pane | title and folder, URL, notes (three lines), then its only credential or the names of all, BottomBar | none |
| Credential page | `raised` pane | the same head, SecretText or file, text buttons Reveal / Copy / Download, BottomBar | none |
| Item form | `raised` pane | Title, URL, FolderChoice, Notes, then 1–20 credentials (type, name, fields), Generator, BottomBar | Save |
| Folder and merge dialogs | `scrim` over the list | FolderChoice rows; two or more choices with a preview | Create folder, Merge items |
| Settings | `ground` | fields, chips | Save |
| Changed on another device | `scrim` over the list | ConflictDialog | none: three equal choices |

## Rules across screens

- Welcome and Unlock end with the app's version in `caption`, `ink-muted`, centred; on Unlock it sits under the card.
- The order is the same everywhere: title, folder, URL, notes, then credentials.
- A form that would lose something asks "Discard changes?" on every way out. A lock never asks.
- The lock action is always visible on unlocked screens, top right on desktop, in the top bar on the phone.
- On lock, `scrim` covers the app and the content is removed; the unlock screen comes back on `vault`.
- On Android the app sets the secure window flag: no screenshots, blank recent-apps preview.
- The phone keeps every control at `control-h` or taller; the desktop may not go smaller either.
