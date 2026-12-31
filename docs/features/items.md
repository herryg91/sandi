# Items

**Spec**: [004](../../specs/004-folders-and-items/spec.md) Stories 1, 2 and 5 · **Screens**: Item list, Item page, Item form

An item is one app, site or thing. It has a **title**, an optional **URL**, [folder](folders.md) and **notes**, and
1 to 20 **credentials** in the order you choose. Each credential has a name and one of three types:

| Type | What it holds |
| --- | --- |
| **Login** | A username or ID, and a password |
| **Secret Text** | Text of any shape, such as a PIN or recovery codes. Every space, tab and line ending is kept |
| **Secret File** | A copy of one small file, with its name |

Everything in a vault opens with the same master password. Recovery codes that sit beside their password are found
together with it. Keep them in another vault if they must not be.

## Add

1. Choose **Add item** and enter a title. A URL starts with `http://` or `https://`, or stays empty.
2. Choose the **Type** of the credential. Its name follows the type, "User password" for a login, until you change it.
   Another type later discards what was entered for the old one, after a question.
3. Fill in the fields. **Show** shows what you typed. **Generate** opens the [generator](generator.md). For a file,
   **Upload file** opens the file picker, and the name and size appear once Sandi has read all of it.
4. **Add credential** adds another one to the same form, and **Remove** takes it out again.
5. **Save** waits until the title and every credential are complete, then saves all of them at once. If the URL cannot be
   saved, the form goes to that field and says why.

Later, **Add credential** on the item's page adds one more.

Leaving a form that you changed asks **Discard changes?**. A form without changes closes at once. A lock never waits:
what was not saved is gone, and Sandi says so after the unlock.

## View

The list shows an item with several credentials closed, with their number. Its arrow opens and closes it.

- **An item with one credential** opens as one page: title and folder, URL, notes, then the credential.
- **An item with several** shows its credentials by name. Choose one to open it. The title at the top leads back.
- Notes of more than three lines are cut. **Show all** shows the rest.

**Reveal** shows a password or a text. Only one secret is readable at a time: revealing another one, **Show** or
**Generate** in a form, hides the one before. **Hide**, leaving, **Save** and a lock hide it too. A password is shown as 12 dots,
whatever its length. A file shows its name and size only.

## Edit and delete

| Page | Buttons | What they change |
| --- | --- | --- |
| Item with one credential | **Edit**, **Delete** | The item and its credential together |
| Item with several credentials | **Edit item**, **Delete item** | Title, URL, folder, notes and the order; or the item with all its credentials |
| One of several credentials | **Edit credential**, **Delete credential** | Only that credential |

The type of a saved credential is fixed. Its secret field starts empty: leave it empty to keep what is stored.
Deleting asks first and cannot be undone. The last credential goes only with its item.

## Merge

1. Choose **Select**, tick two or more items, then **Merge**.
2. Choose whose title, URL and folder to keep. The dialog shows the credentials of the merged item in their order.
3. **Merge items** saves it as one item, and the others are gone.

Notes are joined. A URL that is not kept is added to the notes. A credential that still has the default name of its type gets
the title of the item it came from. A merge that would have more than 20 credentials or too long notes is refused, and
nothing changes.

## Download a file

**Download** takes a copy out of the vault. That copy is an ordinary, readable file:

1. The dialog **Download file?** warns that anyone with access to the copy can read it without the
   vault password. Enter the master password again.
2. Choose a folder.
3. Check the file name and choose **Download**. Nothing is written before this.

Sandi never replaces a file: if the name is taken, the download stops. One master password is good for one file. A lock
stops the download and removes what was written; if Sandi cannot make sure of that, it says "A file may remain. Check
the destination before trying again." How it works: [files in and out](../howitwork/file-transfer.md).

## Limits

| Field | Most |
| --- | --- |
| Title, credential name, username | 200 characters each. Title and credential name need at least one |
| URL | 2,048 characters |
| Password | 1,024 bytes |
| Secret Text | 64 KB (65,536 bytes) |
| Secret File | 256 KB (262,144 bytes), at least 1 byte |
| Notes | 10,000 bytes |
| Credentials in an item | 20 |
| Items in a vault | 10,000 |
| The whole vault | 64 MiB |

- An empty secret field in **Edit** cannot remove a stored secret.
- A credential cannot move to another item, except by a merge. A merge cannot be undone.
- Uploading does not touch the original file. If it must not stay readable, delete it yourself.
- On Android, files come from internal storage or an SD card only. Shortcuts of the picker such as Recent and
  Downloads are refused: open the same file through internal storage.
- The list shows the type's icon, never a site's icon: Sandi makes no network requests.
- The first save in a vault made by an older Sandi asks to [upgrade it](../howitwork/save.md#upgrading-an-older-vault).
