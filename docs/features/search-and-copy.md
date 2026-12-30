# Search and copy

**Spec**: [001](../../specs/001-vault-basics/spec.md) Story 2, [003](../../specs/003-add-secret-types/spec.md) · **Screens**: Entry list, Entry details

## Search

Type in the search field above the list ("Search title, website, username"). The list filters as
you type:

- each word you type must appear in the title, the website or the username;
- case does not matter;
- passwords, secret texts, notes, and the names and contents of files are never searched;
- results are sorted by title, then by username.

## Copy

- **Copy** on a row of the list copies that entry's password or secret text without opening it.
- In an entry's details, **Copy** next to the username, the password or the text copies it.
- A file cannot be copied; it is [downloaded](entries.md#download-a-file).

A toast at the bottom says what was copied and counts down, with a ring that empties: "Password
copied. Clears in 30 s". When the time is up, the clipboard is cleared if it still holds that
value. Locking or quitting clears it at once. How it works:
[clipboard](../howitwork/clipboard.md).

## With a screen reader

Each row is read as its title and type, for example "Mail, Login", and its copy button as "Copy password
of Mail". See [Screen readers](../howitwork/screen-readers.md).

## Limits

- **On Android a secret text cannot be copied**, and its details say so. Android does not let an app
  in the background check what is on the clipboard, so Sandi could not clear the text on time without
  the risk of wiping something the user copied meanwhile. Reveal still shows it.
- The clear time is 10–30 seconds, set in [settings](settings.md).
- System clipboard history tools may keep their own copy.
