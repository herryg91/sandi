# Search and copy

**Spec**: Story 2 · **Screens**: Entry list, Entry details

## Search

Type in the search field above the list ("Search title, URL, username"). The list filters as
you type:

- each word you type must appear in the title, the URL or the username;
- case does not matter;
- passwords and notes are never searched;
- results are sorted by title, then by username.

## Copy

- **Copy** on a row of the list copies that entry's password without opening it.
- In an entry's details, **Copy** next to the username or the password copies it.

A toast at the bottom says what was copied and counts down, with a ring that empties: "Password
copied. Clears in 30 s". When the time is up, the clipboard is cleared if it still holds that
value. Locking or quitting clears it at once. How it works:
[clipboard](../howitwork/clipboard.md).

## Limits

- The clear time is 10–30 seconds, set in [settings](settings.md).
- System clipboard history tools may keep their own copy.
