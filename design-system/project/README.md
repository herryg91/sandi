Sandi is an offline password manager: the user remembers one master password and keeps every other password in one encrypted file. The design is a vault at night: dark, quiet, precise, with one mint "key" colour for the action that matters and secrets always set in mono.

## Principles

- **Calm, not alarming.** Security is shown with plain words and steady colour, never with red banners or exclamation marks. Red appears only when something is destroyed or has failed.
- **Secrets look like secrets.** Every password, generated or saved, is set in `secret` or `secret-mask` (IBM Plex Mono). Nothing else in the UI uses mono except `meta-mono` for file paths and countdown digits.
- **Masked by default.** A password is shown as `secret-mask`: always exactly 12 dots, so the screen never reveals its length. It becomes `secret` only after the user presses Reveal.
- **One key per screen.** The `key` fill marks the single action a screen exists for (Unlock, Create vault, Save, Use password). Everything else is a quiet button.
- **Offline shows.** There are no favicons, avatars or remote images: a row gets the icon of its type. Never design anything that would need the network.

## Content

- English only, sentence case, verb first on buttons: "Create vault", "Copy password", "Reload theirs".
- Talk to the user as "you"; the app never says "I". No exclamation marks, no emoji.
- State security facts plainly and once: "There is no recovery if you forget your master password." Never soften it, never repeat it as a warning on every screen.
- A failed unlock is always the same sentence: "Wrong master password or damaged vault file." Never say which.
- Durations are short and exact: "Clears in 30 s", "Locks in 5 min".
- Sample data uses `example.com` addresses and obviously fake passwords. Never a real-looking account.

## Colour

One dark theme, `Vault (dark)`. Every text token below holds 4.5:1 on the grounds its note names; borders and the focus ring hold 3:1.

- Grounds from deepest to highest: `vault` (unlock screen) → `ground` (unlocked app) → `raised` (cards, dialogs, detail pane) → `hover` (hover and pressed). Inputs and the secret well are `sunken`, carved into whatever they sit on.
- Text: `ink` for primary text, `ink-muted` for usernames, labels and masked dots, `ink-faint` only for placeholders and disabled text (never on `hover`).
- Borders: `line` for decorative hairlines (row dividers, card edges); `line-strong` for every control edge (inputs, quiet buttons, chips).
- `key` is the only brand hue. Text on it is `on-key`, never white. Key-coloured text (Reveal, Copy, links) is `key-text`. A selected row or chip sits on `key-soft`.
- Character classes inside a revealed secret: letters `char-letter`, digits `char-digit`, symbols `char-symbol`. These colours appear nowhere else. They help tell `0`/`O` and `1`/`l` apart; the characters themselves carry the meaning, so hue alone is fine here.
- `danger` only for Delete, a failed unlock and a weak master password, always with a word. `key` and `danger` are 1.7:1 apart in lightness: never let colour alone tell a safe action from a destructive one; destructive actions also confirm.
- `warn` for attention without harm: fair strength, "changed on another device", the clipboard's last 5 seconds.
- Focus: `focus-ring` on every focusable control: a 2px `ground` gap, then a solid 2px `focus` ring.

## Type

- UI text in IBM Plex Sans (`--font-sans`): `display` for the vault name on the unlock screen, `title` for screens and dialogs, `heading` for the item title, `body` and `body-strong` for content, `label` for field labels and text buttons, `caption` for helper text.
- Secrets in IBM Plex Mono (`--font-mono`): `secret`, `secret-mask`, `secret-large` (generator output), `meta-mono` (paths, countdowns).
- Both families are SIL Open Font License. The app bundles their TTF files; previews load them from Google Fonts.

## Space, shape, depth

- 4px base: `space-1` … `space-12`. Rows are `row-h` (56px), every control is `control-h` (44px), which is also the minimum touch target on Android.
- Corners: `radius-md` for buttons, inputs and rows; `radius-lg` for cards and dialogs; `radius-pill` for chips and the clipboard toast; `radius-xs` for meter segments.
- Depth comes from the ground steps, not shadows. Only dialogs and the toast cast `shadow-pop`. Behind a dialog, and over the app when it locks, lay `scrim`.

## Motion

- Only two things move: the clipboard countdown ring (1 s steps) and the lock transition (the scrim fades in over 150 ms, then content is gone). No decorative motion. With reduced motion, the scrim appears at once.

## Iconography

- No icon set is chosen yet. In the app use Fyne's built-in Material icons at 20px in `ink-muted` (`key-text` when they are the action). No emoji, no brand logos of sites.
- The logo is a shield crossed by an S-shaped band, with a padlock and keyhole at its centre, in mint and dark green on a transparent ground. Its mint matches the `key` family; the shades are baked into the image. Both sources are in `assets/`: `logo-sandi-light.webp` is for dark grounds, so the app uses it; `logo-sandi-dark.webp` is for light grounds, because its padlock and inner lines fade on `ground` and `vault`. The app icon, `Icon.png`, is the light version on a dark rounded square, `ground` to `vault`; the 40px lockmark on the Welcome and Unlock screens is the light version with no tile. There is no wordmark: the name is set in `display`. The cover's mask-dot field is a pattern, not a mark.

## Building it in Fyne

The app is Go + Fyne (desktop and Android). Implement one `fyne.Theme` from these tokens; the previews here are the visual reference, `components/bundle.css` the measured spec.

| Fyne theme name | Token |
|---|---|
| `ColorNameBackground` | `ground` (unlock screen: `vault`) |
| `ColorNameForeground` | `ink` |
| `ColorNamePrimary` | `key` (text on it: `on-key`) |
| `ColorNameButton` | `raised` |
| `ColorNameHover` · `ColorNamePressed` | `hover` |
| `ColorNameInputBackground` | `sunken` |
| `ColorNameInputBorder` | `line-strong` |
| `ColorNameFocus` | `focus` |
| `ColorNameSelection` | `key-soft` |
| `ColorNameSeparator` | `line` |
| `ColorNamePlaceHolder` · `ColorNameDisabled` | `ink-faint` |
| `ColorNameError` | `danger` |
| `ColorNameWarning` | `warn` |
| `ColorNameSuccess` | `key` |
| `ColorNameOverlayBackground` · `ColorNameMenuBackground` | `raised` |
| `ColorNameShadow` | `scrim` |
| `SizeNameText` | 15 (`body`) |
| `SizeNameInputRadius` | 10 (`radius-md`) |
| `SizeNameSelectionRadius` | 10 (`radius-md`) |
| `Font(TextStyle{Monospace: true})` | IBM Plex Mono |
| `Font(TextStyle{})` · `{Bold: true}` | IBM Plex Sans 400 · 600 |

Components that Fyne lacks (revealed secret with character-class colours, strength meter, clipboard countdown) are custom widgets drawn from the same tokens.

## Where things are

- Screens and how they use these components: the Screens section.
- The product specs these screens come from: `specs/001-vault-basics/`, `specs/003-add-secret-types/` and `specs/004-folders-and-items/` in the Sandi repository.
