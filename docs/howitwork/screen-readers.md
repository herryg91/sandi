# Screen readers

**Packages**: `internal/ui` (`accessibility*.go`), `internal/pkg/a11y`, `internal/pkg/androidx` ·
**Why**: [research R6](../../specs/003-add-secret-types/research.md), spec 003 FR-008

## In plain words

Sandi's window is one drawing, so a screen reader finds nothing in it by itself. Sandi therefore keeps
a list of what is on screen and hands it to the system: each text, field and button with its name, its
state and its place. The list says that a password is there, never what it is.

## The list

`App.describe` walks the screen, or only the dialog on top of it, and makes one `Spoken` per thing:

| On screen | What is said |
|---|---|
| An item in the list | its title and type, "Mail, Login", or "Demo bank, 2 credentials" |
| The arrow of an item | "Show the credentials of Demo bank", or "Hide …" |
| A credential in the list | its name, type and item: "PIN, Secret Text, Demo bank" |
| Two credentials with the same name | their place too: "PIN, 1 of 2" |
| Copy in the list | what it copies: "Copy password of Mail", "Copy PIN of Demo bank" |
| Reveal and Copy on a page | the credential, "Reveal PIN", or "Reveal password" if the item has only one |
| A button, a chip, the "I understand" box | its name, then "selected", "on", "checked" or "unavailable" when it applies |
| A field | its label, then "empty" or what it holds: "Username / ID, edit field, sam" |
| A field with a secret | "Password, edit field, filled, hidden", never the text or its length |
| Notes in the form | "filled", never the text |
| A secret in the details | "Hidden", or "Shown on screen" after Reveal |
| Notes in the details | "Shown on screen", never the text |

- Only what is in view is listed: rows that are scrolled away, and the screen behind a dialog, are not.
- The focus follows the work in a form: a new credential gets it on its type, **Remove** gives it to the next one, and
  **Move up** and **Move down** keep it on the moved credential and say its new place.
- The Lock button is "Lock". Its countdown is left out, or it would be read every second.
- The list is made again when the screen changes and at least once a second. A lock replaces it with the
  unlock screen's list.

## How each system gets it

| System | Way | What it can do |
|---|---|---|
| macOS (VoiceOver) | `a11y_darwin.m`: `NSAccessibilityElement` children of the window's view | read, press, follow the focus |
| Linux (Orca) | `a11y_linux.go`: AT-SPI objects on the local accessibility bus. Sandi joins the bus only while a screen reader is on | read, press, follow the focus |
| Android (TalkBack) | `ScreenReader.java`: one empty view over each thing | explore, swipe, double-tap |
| Windows (Narrator) | `accessibility_windows.go`: invisible named objects that Fyne's own bridge reads, with the build tag `accessibility` | read |

Fyne has a bridge for macOS and Android too, but Sandi does not use it. On macOS it never lets go of old
elements, so titles would stay readable after a lock, and its buttons cannot be pressed on either system.

A thing keeps its number for as long as it says the same, so the reader keeps its place. A press does
what a click does, if the thing is still on screen.

On Linux and macOS, fields with a secret are marked as password fields, so Orca does not say the
characters while they are typed. On Android the hidden field that the keyboard types into is left out of
what accessibility services get.

## Limits

- Secrets and notes are not read out, even when they are shown. A password or a secret text can be copied;
  for notes there is no other way yet.
- To reach what is further down a long form, move with Tab, scroll, or on the phone drag with two fingers.
- The system's own file and folder dialogs are read by the system on Android. The folder and file dialogs
  on desktop are Fyne's and are **not** readable by a screen reader.
- Windows: Narrator can read but not press. Use Tab and Space. Whether it says typed characters in a
  password field was not tested.
- What was tested, and what was not, is in
  [compatibility.md](../../specs/003-add-secret-types/validation/compatibility.md).
