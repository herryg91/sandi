# Entries

**Spec**: [001](../../specs/001-vault-basics/spec.md) Stories 1 and 3, [003](../../specs/003-add-secret-types/spec.md) · **Screens**: Entry list, Entry details, Entry form

Every entry has a **title** and optional **notes**, and one of three types:

| Type | What it holds |
|---|---|
| **Login** | Website or application, username or ID, and a password |
| **Secret Text** | Text of any shape: recovery codes, a key, a letter. Every space, tab and line ending is kept |
| **Secret File** | A copy of one small file, with its name |

## Add

1. Choose **Add entry** and fill in **Title (required)**.
2. Choose the **Type**. Login is chosen at first. Changing the type later discards what was entered
   for the old one, after a question; the title and the notes stay.
3. Fill in the fields of that type:
   - **Login**: **Website / Application**, **Username / ID** and **Password**. **Show** in the field shows what you
     typed and **Generate** opens the [generator](generator.md) under it.
   - **Secret Text**: type or paste the text. Enter adds a line. The text shows as dots until
     **Show**; one of more than 2,048 bytes is covered instead, and can be changed only while shown.
   - **Secret File**: **Upload file** opens the file picker. The file's name and size appear once
     Sandi has read all of it. **Upload new file** replaces the choice; a file that is refused
     leaves the earlier choice as it was.
4. Choose **Save**, which waits until the title and the secret are there. The entry is saved to the
   file at once. **Cancel** drops it.

The first Secret Text or Secret File in a vault made by an older Sandi asks to
[upgrade the vault](../howitwork/save.md#upgrading-a-version-1-vault) first.

## View and reveal

Select an entry in the list; an icon shows its type.

- **Login**: an empty username or password reads "No username" or "No password", and its buttons are
  disabled. The password is shown as 12 dots, whatever its length. **Reveal** shows it in mono type,
  with digits and symbols in their own colours to tell `0` from `O` and `1` from `l`.
- **Secret Text**: **Reveal** shows the text in a box that scrolls.
- **Secret File**: only the name and the size are shown. There is no preview and no copy.

**Hide**, choosing another entry, leaving, or a lock hides the secret again.

## Download a file

**Download** takes a copy out of the vault. That copy is an ordinary, readable file:

1. The dialog **Download file?** warns that anyone with access to the copy can read it without the
   vault password. Enter the master password again.
2. Choose a folder.
3. Check the file name and choose **Download**. Nothing is written before this.

Sandi never replaces a file: if the name is taken, the download stops and the file that is there
stays as it was. One master password is good for one try. A lock stops the download and removes what
was written; if Sandi cannot make sure of that, it says "A file may remain. Check the destination
before trying again." How it works: [files in and out](../howitwork/file-transfer.md).

## Edit

Choose **Edit**. The type is fixed. The secret field starts empty and reads "Leave empty to keep the
current password" (or text): leave it empty to keep what is stored, or enter a new one. A file stays
until **Upload new file** replaces it. **Cancel** drops the edits.

## Delete

Choose **Delete**. The dialog asks "Delete “*title*”?" and warns that this cannot be undone.
**Delete entry** removes the entry from the vault and saves the file; **Cancel** keeps it.

## Limits

| Field | Most |
|---|---|
| Title | 200 characters (at least one, after trimming spaces) |
| Website / Application | 2,048 characters |
| Username / ID | 200 characters |
| Password | 1,024 bytes |
| Secret text | 64 KB (65,536 bytes) |
| Secret file | 256 KB (262,144 bytes), at least 1 byte |
| Notes | 10,000 bytes |
| Entries in a vault | 10,000 |
| The whole vault | 64 MiB |

- An edit with an empty secret field cannot remove a stored secret; it keeps it.
- **Show** in the form reveals only what is typed in the field, never the stored secret. A
  new form, a save, a cancel or a lock always hides it again.
- Uploading does not touch the original file. If it must not stay readable, delete it yourself.
- On Android, files come from internal storage or an SD card only. Shortcuts of the picker such as
  Recent and Downloads belong to other providers and are refused: open the same file through internal
  storage.
- The list shows the type's icon, never a site's icon: Sandi makes no network requests.
