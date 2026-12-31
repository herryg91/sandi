# Folders

**Spec**: [004](../../specs/004-folders-and-items/spec.md) Stories 4 and 5 · **Screens**: Item list, Item form

Folders separate items inside one vault, such as Work and Personal. They have one level, and an item is in one folder
or in none. Without any folder the list looks as if they did not exist.

> Folders are no security boundary. One master password opens all of them. Use a second vault for what must stay apart.

## Make the first folder

In **Add item** or **Edit**, choose **No folder**, then **New folder**. The folder is saved together with the item.
Or tick items with **Select** and choose **Move to folder**, then **New folder**.

## See one folder

Once there is a folder, a button above the list names what is shown: **All items**, **No folder** or a folder, each with its
number of items. Every unlock starts with **All items**.

- **Add item** starts in the open folder. After a save into another folder, the list changes to that one.
- A search looks in the open folder. **2 more in All items** shows the matches that are elsewhere.

## Change folders

- **New folder** in the list's folder menu makes an empty one.
- Open a folder, then its menu, for **Rename** and **Delete**.
- **Delete** asks what happens to the items: **Keep the items**, chosen at first, moves them to No folder.
  **Delete the items too** deletes them for good, and the button names their number.

## Move many items

Choose **Select**, tick items or use **Select all**, then **Move to folder**. Choosing the folder saves at once, all items or
none. Changing the search or the folder removes from the selection what is no longer shown.

## Limits

- 100 folders in a vault, with names of 1 to 50 characters. Two names that differ only in case are the same name.
- "All items" and "No folder" cannot be used as names.
