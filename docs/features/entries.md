# Entries

**Spec**: Stories 1 and 3 · **Screens**: Entry list, Entry details, Entry form

An entry is one login: **title** (required), **URL**, **username**, **password** and **notes**.

## Add

1. Choose **Add entry**.
2. Fill in **Title (required)**, **URL**, **Username**, **Password** and **Notes**, in that
   order. The password shows as dots; **Show** in the field shows what you typed and **Hide**
   puts the dots back. **Generate** opens the [generator](generator.md) under the field.
3. Choose **Save**. The entry is saved to the file at once. **Cancel** drops it.

## View and reveal

Select an entry in the list. The details show the title and URL, then **Username**,
**Password**, and **URL** and **Notes** when they are set. An empty username or password reads
"No username" or "No password", and its buttons are disabled.

The password is shown as 12 dots, whatever its length. **Reveal** shows it in mono type, with
digits and symbols in their own colours to tell `0` from `O` and `1` from `l`. **Hide**, choosing
another entry, leaving, or a lock puts the dots back.

## Edit

Choose **Edit**. The password field starts empty and reads "Leave empty to keep the current
password": leave it empty to keep the stored password, or type a new one. **Cancel** drops the
edits.

## Delete

Choose **Delete**. The dialog asks "Delete “*title*”?" and warns that this cannot be undone.
**Delete entry** removes the entry from the vault and saves the file; **Cancel** keeps it.

## Limits

| Field | Most |
|---|---|
| Title | 200 characters (at least one, after trimming spaces) |
| URL | 2,048 characters |
| Username | 200 characters |
| Password | 1,024 bytes |
| Notes | 10,000 bytes |
| Entries in a vault | 10,000 |

- An edit with an empty password field cannot remove a stored password; it keeps it.
- **Show** in the form reveals only what is typed in the field, never the stored password. A
  new form, a save, a cancel or a lock always brings the dots back.
- The list shows a monogram, never a site's icon: OnePass makes no network requests.
