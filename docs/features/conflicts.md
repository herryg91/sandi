# Changed on another device

**Spec**: Story 6 · How it works: [save](../howitwork/save.md#conflict-choices)

## What it does

When the vault file was changed elsewhere since you opened it (another computer through a synced
folder, for example), Sandi does not overwrite it. Your change waits, and the dialog **This vault
was changed on another device** names it, for example "Your change: added GitHub. Nothing has been
saved yet." A change of many items, such as
a move, a merge or a deleted folder, waits as one: "moved 12 items to Work". It offers three choices, each with a line under it:

| Choice | Line under it | Result |
|---|---|---|
| **Reload theirs** | Discard my change | Their version is loaded. Your change is discarded, and Sandi names it |
| **Keep mine** | Theirs becomes the backup | Your version is saved over theirs. Their file is kept as `<name>.sandi.bak` |
| **Save mine as a copy** | The original file is untouched | Your version is saved as `<name> (conflict YYYY-MM-DD HHMM).sandi` next to theirs (the copy keeps the vault's own extension, or none if it has none) and becomes the open vault |

If your open vault or their file is version 1 or 2, **Keep mine** asks **Upgrade this vault?**. It keeps a separate copy when their file is version 1 or 2. **Save mine as a copy** also asks if your open vault was older. **Cancel** returns to the three choices.
[How upgrades save](../howitwork/save.md#upgrading-an-older-vault)

If the change was a new or renamed folder and a form is open beside the list, the form stays open with what you typed, whatever
you choose. After **Reload theirs**, saving an edit replaces what the other device changed in the same fields.

If the file changes once more while you decide, Sandi asks again. If the folder cannot replace the
vault safely, it offers to save your version in another folder.

## Limits

- There is no automatic merge.
- Someone who can write to the folder can put back an older genuine copy of the vault; it opens
  without a warning (see [threat model](../threat-model.md#not-covered)).
