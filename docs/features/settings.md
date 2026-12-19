# Settings

**Spec**: Story 7 · **Screen**: Settings

Use the Backup section to save or share an encrypted copy. See [Back up a vault](backup.md).

## What it does

Sets how the vault behaves. Settings are saved **inside the vault file**, so they apply on every
device that opens it.

| Setting | Range | Default |
|---|---|---|
| Auto-lock after | 1–60 minutes | 5 minutes |
| Clear clipboard after | 10–30 seconds | 30 seconds |
| Generator default length | 8–128 | 20 |
| Generator default characters | A–Z, a–z, 0–9, !@# (symbols); at least one | all on |

## How to use it

Choose **Settings** in the top bar. The page first shows **Vault file**: where the open vault is,
as a whole path (on Android as a file manager shows it). Type the minutes and seconds into their fields, set the
generator's length and switch its character types on or off, then choose **Save**. A new value
applies at once. A value out of range is refused with its range, and nothing is saved.
**Cancel** goes back to the entry list.
