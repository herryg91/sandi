# Search and copy

**Spec**: [001](../../specs/001-vault-basics/spec.md) Story 1, [004](../../specs/004-folders-and-items/spec.md) Story 1 · **Screen**: Item list

## Search

Type part of a title, URL, username or credential name. With several words, each one must be found somewhere in the item, not
all in the same place. Case is ignored. Passwords, texts, notes, file names and default credential names, such as
"User password", are not searched.

- Items are sorted by title. An item is found once, however many of its credentials match.
- An item opens by itself if the search found one of its credentials. It closes when the search changes.
- In a [folder](folders.md), **2 more in All items** shows the matches outside it.

## Copy

- In the list, an item with one credential and each credential of an opened item have a **Copy** button.
- On a page you can also copy the username of a login.
- A credential without a password has no Copy. Neither has a file: [download](items.md#download-a-file) it.

A notice names what was copied and counts down until the clipboard is cleared, after 10 to 30 seconds
([settings](settings.md)). How it works: [clipboard](../howitwork/clipboard.md).

On Android a Secret Text can be copied if it is one line of at most 1,024 bytes, such as a PIN. Longer ones, such as
recovery codes, have no Copy, and their page says why. **Reveal** shows them.
