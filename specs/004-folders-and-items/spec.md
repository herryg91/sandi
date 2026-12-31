# Feature Specification: Folders and items with several credentials

**Feature Branch** `feat/folders-and-items` · **Created** 2026-12-30 · **Status** Built for 0.4.0, not released. [Open checks](validation/acceptance.md)

**Input** Too many credentials in one flat list. Keep work and personal ones apart, and keep
everything that belongs to one app together: a bank app has a login and a PIN, a code
hosting account has a login and recovery codes.

[Desktop and Android mockups](mockups/requirements.html) ([online](https://claude.ai/artifact/VVNXLyECJkCYFxn7pcDw5C)) · [User flows](diagrams/user-flows.html) · [Screen flow](diagrams/screen-flow.html)

## Clarifications

### Session 2026-12-31

After the owner tried the app on a phone:

- Q: Is the folder choice above the list hidden while the vault has no folder? → A: No, it is always there, so that the first folder can be made from the list.
- Q: Where are Rename and Delete of a folder? → A: On its row in the folder menu, for every folder, whichever is open.
- Q: What does Save do when the URL is refused? → A: It leads to the URL field, with the reason under it.

### Session 2026-12-30

- Q: May a PIN or another one-line secret text be copied to the clipboard on Android, like a password? → A: Yes, for one line of at most 1,024 bytes, under the rules of a password. Longer text and text with several lines can only be revealed.
- Q: Should Sandi ask before it drops what was entered in a form, when the user cancels or opens another item? → A: Yes, when an edit form has a change, or when at least one thing is filled in on an Add form. An untouched form closes at once.
- Q: Which folder does the list show after the vault was locked and unlocked again? → A: Always All items.
- Q: When does a vault from an earlier version get the new format? → A: At the first change the user saves, whatever it is. Older formats are read, never written.

## User Scenarios & Testing

An **item** is one app, site or device. It holds one or more **credentials**, such as a password, a PIN or
recovery codes, each with its own type and name. A **folder** is an optional group of items.

| Belongs to the item | Belongs to a credential |
| --- | --- |
| Title, optional URL, optional folder, optional notes | Type, credential name, and the fields of the type |

| Credential type (as today) | What it holds | How the user retrieves it |
| --- | --- | --- |
| Login (default) | Username or ID, and password | Reveal or copy |
| Secret Text | Any text, from a PIN to a page of recovery codes | Reveal or copy |
| Secret File | One small file | Download, with the master password |

The two levels have the same four actions, and each action touches its own level only:

| | Item | Credential |
| --- | --- | --- |
| Add | Title, URL, folder, notes and one or more credentials | In the Add item form, or later from the item's page |
| View | What belongs to the item, and the names of its credentials | The item's title, URL and notes, and that credential only |
| Edit | Title, URL, folder, notes, order of the credentials | Its name and its content |
| Delete | The item with all its credentials | That credential only |

An item with one credential needs no second level: it is one row and one page, as today. Its buttons are **Edit** and **Delete**, because
there is only one thing to act on. The longer names appear with the second credential.

```text
1 Add item                      2 Saved                     3 Page of PIN
Title            Demo bank      Demo bank                   Demo bank >
URL              https://...    URL     https://...         URL     https://...
Folder           No folder
Notes                           Credentials                 PIN
--- Credential 1 --- [Remove]   User password    Login  >   Secret  ....  Reveal Copy
Type             Login          PIN        Secret Text  >
Credential name  User password  + Add credential            [Edit credential] [Delete credential]
Username         sam
Password         ......         [Edit item] [Delete item]
--- Credential 2 --- [Remove]
Type             Secret Text    List
Credential name  PIN            v Demo bank       2
Secret           ......             User password    Copy
+ Add credential                    PIN              Copy
[Save] [Cancel]
```

### User Story 1 - Keep every credential of one app in one item (Priority: P1)

I want my bank app's password and PIN under one title, and to copy either of them from the list.

**Why this priority** Today a PIN or a set of recovery codes has to go in the notes or in a
separate item. There is no good place for it.

**Independent Test** Add an item with a login, then add a PIN to it. Add recovery codes to an existing login.
Copy each credential from the list, then lock, unlock and compare every value, name and position with the input.

**Acceptance Scenarios**

Add

1. **Given** Add item, **when** the form opens, **then** it shows Title, optional URL, Folder and optional Notes, and below them
   one credential with Type, Credential name and the fields of that type.
2. **Given** that form, **when** I choose **Add credential**, **then** another credential appears below with its own type, name and fields.
   I can remove any of them while more than one is left. One Save stores the item with all of them, in that order.
3. **Given** I save, **when** the item has several credentials, **then** its page shows their names and the list shows a row for each. **When**
   it has one, its page shows that credential.
4. **Given** the page of a saved item, **when** I choose **Add credential**, **then** a form for one new credential opens under the item's title. The stored
   secrets are not in it. After Save the credential is the last one of the item, and its page opens.

View and copy

5. **Given** the list, **when** I look at an item with several credentials, **then** it is one closed row with its title and the
   number of credentials, without Copy. The arrow on the row opens and closes it.
6. **Given** an open item, **when** I look at its credential rows, **then** each has the icon of its type, its name and Copy. Copy on
   PIN copies the PIN, reveals nothing, and the confirmation names PIN.
7. **Given** those rows, **when** I choose PIN, **then** I see the item's title, URL and notes, and below them the PIN only. The
   other credentials are not there, not even masked.
8. **Given** the page of a credential, **when** I choose the item's title there, or its title in the list, **then** I see the item's page: URL,
   folder, notes and the names of the credentials. It shows no usernames and no secrets.

Edit and delete

9. **Given** the page of one credential among several, **when** I choose **Edit credential**, **then** the form holds that credential only.
   Saving changes nothing in the others.
10. **Given** the page of an item with several credentials, **when** I choose **Edit item**, **then** I can change its title, URL, folder,
   notes and the order of its credentials. The form shows no usernames and no secret fields.
11. **Given** the page of one credential among several, **when** I choose **Delete credential** and confirm, **then** that credential is gone and the rest of the item
    is as it was. If one credential is left, the item is one row and one page again.
12. **Given** an item with one credential, **when** I choose **Edit**, **then** one form holds the item's fields and the credential, as today.
13. **Given** text such as “Online shop app” in the URL field, **when** I choose Save, **then** Sandi says that a URL starts with
    http:// or https://, saves nothing and keeps the form. An empty URL is fine.
14. **Given** an Add form with at least one thing filled in, or an Edit form with a change, **when** I leave it without Save, **then** Sandi asks
    whether to discard the changes. **Keep editing** brings back everything I entered.

---

### User Story 2 - Reveal one secret at a time (Priority: P1)

I want to look at my PIN without showing the password next to it.

**Why this priority** Keeping several secrets in one item must not make any of them easier to leak.

**Independent Test** In an item with one credential of each type, reveal each secret in turn. After every
step, check that only that secret can be read on screen.

**Acceptance Scenarios**

1. **Given** an item with several credentials, **when** I open one of them, **then** its secret is masked and no other
   credential is on screen. There is no action that reveals several credentials.
2. **Given** a revealed password, **when** I choose the PIN of the same item, **then** the password is gone from the screen and
   the PIN is masked until I reveal it.
3. **Given** any masked credential, **when** I choose Copy on it, **then** only that value is
   copied and nothing is revealed. The clipboard clears as it does today.
4. **Given** a revealed credential, **when** I choose Hide, open another item, leave or the vault
   locks, **then** it is masked or gone.
5. **Given** several Secret File credentials, **when** I download one, **then** I confirm the master
   password for that file. The approval does not cover the other files.
6. **Given** the Add item form with several credentials, **when** I choose Show on one field, **then** every other secret field is masked. Any
   other form holds the secret of one credential at most.

---

### User Story 3 - Keep my existing vault (Priority: P1)

I want the new version to open what I have, with nothing to type again.

**Why this priority** The vault can be the user's only copy of a credential.

**Independent Test** Open a vault from each released format, view and copy from it, then
save a small edit. Compare every value, and open the kept copy in the previous version.

**Acceptance Scenarios**

1. **Given** a vault from an earlier version, **when** I unlock it, **then** every item is there
   as an item with one credential and no folder. Opening alone leaves the file unchanged.
2. **Given** that vault, **when** I view, search, reveal, copy or download, **then** I am not asked anything.
3. **Given** that vault, **when** I first save a change, whatever it is, **then** Sandi asks **Upgrade this vault?** and explains
   that older versions cannot open it. Cancel saves nothing and keeps my draft. The next change I save asks again.
4. **Given** I accept, **when** the upgrade ends, **then** the change is saved, an encrypted copy
   of the old vault is kept, and the previous version can open that copy.
5. **Given** a vault with text in the URL field that is not a web address, **when** Sandi asks to upgrade, **then** the question lists
   each text with the title of its item and says that it will be removed. The kept copy still has it.
6. **Given** an upgraded vault, **when** I use any feature of this release, **then** I am not asked
   to upgrade again.

---

### User Story 4 - Separate work from personal (Priority: P2)

I want to see only my work credentials, or only my personal ones.

**Why this priority** Folders make a long list usable, but search already finds a single item.

**Independent Test** Create Work and Personal, put items in both and leave one outside. Check the
list, the counts and search for each choice, then delete one folder each way.

**Acceptance Scenarios**

1. **Given** a vault without folders, **when** I open the folder choice above the list, **then** it offers **All items** and
   **New folder**. I can also create the first folder from the item form or while moving items.
2. **Given** folders exist, **when** I open the folder choice, **then** I see **All items**, each
   folder in alphabetical order and **No folder**, each with its number of items.
3. **Given** Work is open, **when** I choose Add item, **then** the form starts with Work as the
   folder. From All items or No folder it starts with No folder. I can change it before saving.
4. **Given** Work is open, **when** I search, **then** I see matches in Work and, if there are
   any, how many more are in the rest of the vault, with one action to show them all.
5. **Given** a folder with 12 items, **when** I choose to delete it, **then** I choose between
   **Keep the items**, chosen at first, which moves them to No folder, and **Delete the items too**. The
   button for the second names the number of items.
6. **Given** an empty folder, **when** I delete it, **then** I confirm once, with no choice to make.

---

### User Story 5 - Tidy up what I already have (Priority: P2)

I want to sort a long list in a few steps, without opening items one by one.

**Why this priority** Folders and items help only once the existing items are in them.

**Independent Test** Move 50 items to a folder in one go. Merge a login with a separate item that
holds its recovery codes, and compare both secrets with the originals.

**Acceptance Scenarios**

1. **Given** the list, **when** I choose **Select**, tick several items and choose **Move to
   folder**, **then** all of them move in one save. I can create the folder on the way.
2. **Given** a login and a separate item with its recovery codes, **when** I select both and choose
   **Merge**, **then** I pick whose title, URL and folder to keep and see the resulting credentials, and what goes from a URL field to the notes, before I confirm.
3. **Given** I confirm the merge, **when** it is saved, **then** one item holds every credential unchanged,
   the notes of all of them, and the other items are gone.
4. **Given** a merge that would pass a limit, **when** I try it, **then** Sandi names the limit
   and changes nothing.
5. **Given** a move or a merge that cannot be saved, **when** it fails, **then** no part of it is in
   the file, and I am told so.

### Edge Cases

| Situation | Expected result |
| --- | --- |
| Items are open in the list and the vault locks | All items are closed after unlock. What was open is not stored. Changing the search also closes what it no longer needs open. |
| Delete a credential | Ask first, naming the credential and the item. An item with one credential offers only Delete, for the whole item, so no item is ever empty. |
| An item has 20 credentials | Add credential is off and says why. |
| An item goes from two credentials to one | It becomes one row and one page again. The name of the credential that is left is kept and shown in its Edit form. |
| A credential is a file or a login without a password | Its row has no Copy, as today. |
| Two credentials have the same name | Allowed. The position tells them apart, also for a screen reader. |
| A folder name is empty, already used or reserved | Refuse it and say why. Case and surrounding spaces do not make a name different. **All items** and **No folder** are reserved. |
| A Secret Text has several lines or more than 1,024 bytes, on Android | Reveal works, Copy is off and its page says why, as today. |
| A form is left with Cancel, Back, another item or any other screen, and something would be lost | Ask **Discard changes?** with **Discard** and **Keep editing**. Keep editing returns to the form as it was. |
| A form is left and nothing was entered, or every change was undone | Close it without a question. The type, name and folder that a form starts with do not count, and neither does an empty credential. |
| **Remove** is chosen on a credential of the Add item form | Ask first if something was entered for it. An empty one goes at once. |
| A selection is active and the search or folder changes | Keep only the items still shown selected, so nothing out of sight is moved or merged. |
| The item being saved belongs to a different folder than the open one | Save it, then show it in its own folder. |
| The open folder is deleted | Show All items. |
| The vault locks during a form, selection, merge or dialog | Never wait for an answer: discard it, clear the screen and show the existing discarded-change notice after unlock when a change was lost. |
| The file changed on another device | Use the existing [conflict choices](../../docs/features/conflicts.md). The pending change is named, for example “moved 12 items to Work”. |
| A URL from an earlier version has no http:// or https://, such as shop.example.com | The upgrade puts https:// in front of it. It is not removed. |
| An item of a vault that is not upgraded has text in the URL field that is not a web address | Show it as it is until the upgrade removes it. |
| The upgrade is declined | The vault stays usable for viewing, searching, copying and downloading, and its file is unchanged. No change can be saved until the upgrade is accepted. |
| A vault from an earlier version was also changed on another device | **Keep mine** and **Save mine as a copy** both ask to upgrade first, because both write the new format. |
| The vault would pass its size limit | Use the existing message and keep the last saved vault. |

## Requirements

### Functional Requirements

**Items and credentials**

- **FR-001** An item MUST have a title, an optional URL, optional notes, at most one folder and 1–20 credentials in an
  order the user sets. A credential MUST have a name and exactly one of the three types in the table.
- **FR-002** The Add item form MUST show Title, URL, Folder and Notes, then one credential, then **Add credential**. Each credential MUST show its
  type, then its name, then its fields, and starts as Login. **Add credential** MUST add one below the others and bring it into view. The user MUST be able to
  remove any of them while more than one is left.
- **FR-003** A credential name MUST have 1–200 characters. It starts as User password, Secret or File, after the
  type, and follows the type until the user changes it. Spaces around a name do not count.
- **FR-004** **Add credential** MUST also be on the page of every saved item. There it MUST open a form with one new credential, add it at the end of the item,
  and then show it.
- **FR-005** The list MUST show an item with several credentials as one closed row with its title and number of credentials, and no Copy. The user
  MUST be able to open and close it, and an open item MUST show one row per credential: type icon, name and Copy. An item MUST be open
  after it or one of its credentials is saved, after a merge, and when its title is chosen in the list.
- **FR-006** An item with several credentials MUST have a page for the item and a page for each credential. The item's page shows its title, URL, folder, notes and credential names, and
  no usernames or secrets. A credential's page shows the item's title, folder, URL and notes, and that credential only. Each page MUST lead to the other, on desktop and Android.
- **FR-007** **Edit item**, on the item's page, MUST change the title, URL, folder, notes and order of the credentials, and MUST NOT show usernames
  or secrets. **Edit credential**, on a credential's page, MUST change the name and content of that credential only. While an item has several credentials, every Edit
  and Delete MUST name the level it acts on. They MUST sit side by side at the bottom of the page, where a form has Save and Cancel.
- **FR-008** The user MUST be able to delete one credential of an item with several, or the whole item. Both MUST ask first and name what is deleted.
- **FR-009** An item with one credential MUST stay a single row with Copy, one page with **Edit** and **Delete**, and one form for everything. It MUST take no more steps to view, reveal, copy or edit than in the previous release.
- **FR-010** Each Save MUST store its whole form or nothing, and MUST leave everything outside that form as it was. A saved credential keeps
  its type, and its secret stays unless the user enters a new one. Leaving a form without Save MUST ask first when something
  the user entered or changed would be lost, and only then. A lock MUST NOT wait for that answer.
- **FR-011** Credentials MUST follow the [current limits and rules](../../docs/features/items.md) of their type, with one change:
  on Android, a Secret Text of one line and at most 1,024 bytes, such as a PIN, MUST be copied under the rules of a password.
- **FR-012** The URL MUST belong to the item, whatever the types of its credentials. It is optional, starts with http:// or https://,
  in upper or lower case, followed by a host, has no spaces and has at most 2,048 characters. Save MUST refuse any other text, lead to the field and say why.
- **FR-013** Every page MUST start with the item's title, folder, URL and notes, in the same place and order, whatever the number
  of credentials. A form MUST show the fields of the item first, in the order of FR-002, and then the credential. Notes of more than three lines MUST be cut to three on a page, with **Show all**.

**Secrets**

- **FR-014** At most one secret MUST be readable at a time. A page or form MUST NOT hold the secrets of two credentials, except the Add item form,
  which holds only what the user has just entered. Sandi MUST NOT offer to
  reveal or copy several credentials at once.
- **FR-015** Revealing, copying or downloading one credential MUST NOT make another credential's secret readable,
  neither on screen nor in memory. Each secret stays protected on its own, bound to its credential, until it is asked for.
- **FR-016** Credential names, folder names and titles are not masked. They are vault content all the same: they
  MUST be encrypted in the file and MUST NOT appear in logs, errors, window titles or device preferences.

**Folders**

- **FR-017** The user MUST be able to create, rename and delete folders. There is one level and at most
  100 folders. A name has 1–50 characters and is unique. An empty folder is kept.
- **FR-018** The list MUST always have a folder choice. It offers All items, every folder and No folder, with counts, and New folder.
  Every folder has its own Rename and Delete there. While no folder exists, No folder is left out. All items is shown after every unlock.
- **FR-019** Deleting a folder that holds items MUST ask whether to keep them or delete them too, with
  keeping chosen at first. Deleting them MUST name their number and say that it cannot be undone.

**Finding and tidying**

- **FR-020** Search MUST match titles, credential names the user has chosen, usernames and URLs, and MUST show a matching
  item once. Every word of the search MUST be found in the item, but the words may be in different places, so `demo pin` finds the PIN of Demo bank. An item
  with several credentials whose title and URL do not hold every word MUST be open, so the match is visible. Secrets, notes, file names, file contents and unchanged credential names such as User password
  MUST never match. Search MUST stay within the open folder and tell the user about matches outside it.
- **FR-021** The user MUST be able to select several items, or all that are shown, and move them to a
  folder or to No folder in one save.
- **FR-022** The user MUST be able to merge two or more items. The user picks the item whose title, URL and
  folder stay. Its credentials come first, then those of the others in list order. The credentials of the kept item keep their names. The credential of another
  item with one credential takes that item's title as its name, unless the user had named it. Notes are joined in the same order. The URL of the kept item stays, or the first
  one found if it has none; any different URL is added to the notes. In a vault that is not upgraded, text that is not a web address
  never becomes the URL and is added to the notes too, so nothing is lost. The title, URL, folder, credentials, every text that goes from a URL field to the notes, and whether notes are joined
  MUST be shown before the user confirms.

**Vault and platforms**

- **FR-023** Vaults of every released format MUST open, and opening MUST NOT change the file. Sandi MUST write the format of this release only. The first
  saved change to an older vault, including a change of its settings, MUST ask for an upgrade first and MUST keep a separate encrypted copy of the old file whenever that save replaces it, as
  [today's upgrade](../../docs/howitwork/save.md#upgrading-an-older-vault) does. Accepting once is enough for that vault. New vaults need no upgrade.
- **FR-024** The upgrade MUST keep a valid URL as it is, put https:// in front of an address that lacks it, and remove any other text from the
  URL field. The upgrade question MUST list every text it will remove. Nothing else in the vault may change.
- **FR-025** Every function MUST work offline on desktop and Android, with a keyboard and with a screen
  reader. Reordering MUST NOT depend on dragging. A screen reader MUST announce the credential's name with its actions,
  for example “Reveal PIN”.
- **FR-026** Every screen, message and page of the user documentation MUST say item where the previous release says entry, for
  example **Add item**, so that one thing has one name.

### Key Entities

| Entity | Meaning |
| --- | --- |
| Folder | A named group of items, one level deep. Deleting it does not have to delete its items. |
| Item | One app, site or device: a title, an optional URL, optional notes, an optional folder and an ordered list of credentials. |
| Credential | One login, secret text or secret file of an item: a name, a type and the content of that type. |

## Success Criteria

### Measurable Outcomes

- **SC-001** In a walkthrough on desktop and Android, a first-time user saves a login and a PIN in one
  item, and later finds the PIN, without help.
- **SC-002** For every pair of credential types and in both directions, revealing or showing one leaves no
  readable character of the other on screen.
- **SC-003** Sample vaults of every released format open with every field and setting equal to the original. After an upgrade the only differences are those of FR-024. In every upgrade
  test the previous version opens the kept copy.
- **SC-004** A user moves 50 items to a new folder in under one minute with a single save.
- **SC-005** Across all tests in which a move, merge, credential edit or folder deletion is cancelled, fails or is
  interrupted, no secret is lost and no partial change is in the file.
- **SC-006** Search in a vault of 1,000 items with 3,000 credentials shows its results in under 100 ms on a
  typical laptop and a mid-range Android phone.
- **SC-007** Copying from the list takes the same number of actions as in the previous release for an item with one credential, and one more for an item with several.

## Assumptions

- An item has one URL. Two accounts on different addresses of one service can be two items, or keep the second address in the notes.
- Tags are a likely next step. Like the title, URL and folder they would belong to the item, not to a credential.
- Folders sort the list. They are not a security boundary: one master password opens all of them. Someone who
  must keep work and personal secrets truly apart uses two vaults, which works today.
- An item is in one folder at most. Tags, nested folders, folder colours and automatic sorting are outside this release.
- Splitting a credential out of an item, moving one credential between items, changing the type of a saved credential, deleting several
  selected items and time-based codes are outside this release.
- Recovery codes kept beside the password they back up are convenient, but whoever opens the vault has both.
  The documentation says so. The app does not warn on every save.
- The open folder is not remembered after a lock, not even while the app keeps running. The owner prefers one fixed start, and a
  folder name is vault content that may not be stored outside the vault.
- The limits of 20 credentials per item and 100 folders keep screens usable. The limits of 10,000 items and
  64 MiB per vault stay.
