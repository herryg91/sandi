package tests

import (
	"context"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// login is a new item with one login, for a vault made without the screens.
func login(title, folder string) vault.ItemInput {
	return vault.ItemInput{Title: title, Folder: vault.FolderChoice{Name: folder}, Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}
}

// startWith opens a new vault that already holds items.
func startWith(t *testing.T, items ...vault.ItemInput) (*harness, string) {
	t.Helper()
	h := start(t)
	path := h.create()
	h.app.LockNow()
	v := openCopy(t, path)
	folders := map[string]vault.ID{}
	for _, in := range items {
		name := in.Folder.Name
		if id, ok := folders[name]; ok {
			in.Folder = vault.FolderChoice{ID: id}
		}
		out, err := v.AddItem(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if name != "" {
			folders[name] = out.Item.Folder
		}
	}
	v.Lock()
	h.unlock(master)
	h.waitShows(items[0].Title)
	return h, path
}

// listed is what the saved file holds.
func listed(t *testing.T, path string) vault.Listing {
	t.Helper()
	list, err := openCopy(t, path).ListItems("", nil)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// The first folder can be made from the list, before there is any item.
func TestFolders_FirstFolderFromTheList(t *testing.T) {
	h := start(t)
	path := h.create()
	h.tap("All items")
	if len(h.buttons(vault.NoFolder)) != 0 {
		t.Error("No folder is a choice while there is no folder")
	}
	h.tap("New folder")
	h.entries()[0].SetText("Work")
	h.tap("Create folder")
	h.button("Work") // the list shows the new folder
	if list := listed(t, path); len(list.Folders) != 1 || list.Folders[0].Name != "Work" {
		t.Fatalf("after New folder: %+v", list.Folders)
	}
}

// Every folder has its own Rename and Delete in the menu, and the folder that is open stays open.
func TestFolders_ChangeOneThatIsNotOpen(t *testing.T) {
	h, path := startWith(t, login("First", "Work"), login("Second", "Personal"), login("Third", "Old"))
	h.tap("All items")
	h.tap("Work")
	h.tap("Work")
	h.tap("Rename Personal")
	h.entries()[0].SetText("Home")
	h.tap("Rename")
	h.button("Rename Home") // back in the menu, which shows the new name
	h.tap("Delete Old")
	h.waitShows("Delete folder “Old”?")
	h.tap("Delete folder")
	h.waitShows("First")
	h.button("Work")
	if h.shows("Second") || h.shows("Third") {
		t.Error("the list no longer shows the folder Work")
	}
	if list := listed(t, path); len(list.Folders) != 2 || list.Folders[0].Name != "Home" || list.UnfiledCount != 1 {
		t.Errorf("after the changes: %+v", list)
	}
}

// Cancel goes back to the dialog that was left, not to the list.
func TestFolders_CancelGoesBackToTheMenu(t *testing.T) {
	h, _ := startWith(t, login("First", "Work"))
	h.tap("All items")
	for _, open := range []string{"Rename Work", "New folder", "Delete Work"} {
		h.tap(open)
		if len(h.buttons("Close")) != 0 {
			t.Fatalf("%s did not leave the menu", open)
		}
		h.tap("Cancel")
		if len(h.buttons("Close")) != 1 || len(h.buttons("Rename Work")) != 1 {
			t.Errorf("Cancel in %s does not go back to the menu", open)
		}
	}
	h.tap("Close")
	h.tap("Add item")
	h.tap("No folder")
	h.tap("New folder")
	h.tap("Cancel")
	h.tap("Work")
	if !h.speaks("Folder, Work") {
		t.Errorf("the form does not have the folder chosen after Cancel: %v", h.spoken())
	}
}

// The first folder can be made in the form too.
func TestFolders_CreateInsideFormAndFindElsewhere(t *testing.T) {
	h := start(t)
	path := h.create()
	h.add("Personal login", "", "")
	h.tap("Add item")
	h.entries()[1].SetText("Work login")
	h.tap("No folder")
	h.tap("New folder")
	h.entries()[0].SetText("Work")
	h.tap("Create folder")
	h.tap("Save")
	h.waitShows("Work login")
	if list := listed(t, path); len(list.Folders) != 1 || list.Folders[0].Name != "Work" || list.Folders[0].Count != 1 {
		t.Fatalf("folder save: %+v", list)
	}
	h.tap("All items")
	h.tap("Work")
	if len(h.buttons("1 more in All items")) != 0 {
		t.Error("items outside the folder are counted without a search")
	}
	h.entries()[0].SetText("Personal")
	h.waitShows("No matching items here")
	h.tap("1 more in All items")
	h.waitShows("Personal login")
}

func TestFolders_AddItemStartsInTheOpenFolder(t *testing.T) {
	h, path := startWith(t, login("First", "Projects"), login("Loose", ""))
	h.tap("All items")
	h.tap("Projects")
	h.add("Sample", "", "")
	h.app.LockNow()
	for _, row := range listed(t, path).Rows {
		if (row.Folder == vault.ID{}) != (row.Title == "Loose") {
			t.Errorf("%q is in the wrong folder", row.Title)
		}
	}
	h.unlock(master)
	h.waitShows("Loose")
	h.button("All items")
}

func TestFolders_RenameAndNameErrors(t *testing.T) {
	h, path := startWith(t, login("First", "Work"), login("Second", "Personal"))
	h.tap("All items")
	h.tap("Rename Work")
	for name, want := range map[string]string{
		"": "Enter a name of 1 to 50 characters", "personal": "A folder already uses that name", "no folder": "The name is reserved",
	} {
		h.entries()[0].SetText(name)
		h.tap("Rename")
		if !h.shows(want) {
			t.Errorf("%q: no %q", name, want)
		}
	}
	h.entries()[0].SetText("work")
	h.tap("Rename")
	h.button("work")
	if list := listed(t, path); list.Folders[1].Name != "work" || list.Folders[1].Count != 1 {
		t.Errorf("after the rename: %+v", list.Folders)
	}
}

func TestFolders_DeleteKeepsItemsUnlessChosen(t *testing.T) {
	for _, with := range []bool{false, true} {
		h, path := startWith(t, login("First", "Work"), login("Second", "Work"), login("Third", ""))
		h.tap("All items")
		h.tap("Work")
		h.tap("Work")
		h.tap("Delete Work") // the folder that is open
		if !h.button("Keep the items").Selected || h.button("Delete the items too").Selected {
			t.Fatal("keeping the items is not chosen at first")
		}
		want := 3
		if with {
			h.tap("Delete the items too")
			h.tap("Delete folder and 2 items")
			want = 1
		} else {
			h.tap("Delete folder")
		}
		h.waitShows("Third")
		if list := listed(t, path); len(list.Folders) != 0 || list.UnfiledCount != want {
			t.Errorf("with items %v: %+v", with, list)
		}
	}
}

// Making or renaming a folder beside an open form does not touch what the form holds; deleting one leaves the form.
func TestFolders_KeepTheOpenForm(t *testing.T) {
	h, _ := startWith(t, login("First", "Work"), login("Second", ""))
	h.tap("Add item")
	h.entries()[1].SetText("Draft")
	h.tap("All items")
	h.tap("New folder")
	h.entries()[0].SetText("Personal")
	h.tap("Create folder")
	h.button("Personal")
	if h.entries()[1].Text != "Draft" {
		t.Fatal("the new folder closed the form")
	}
	h.tap("Cancel")
	h.waitShows("Discard changes?")
	h.tap("Keep editing")
	h.tap("Personal")
	h.tap("Delete Personal")
	h.waitShows("Discard changes?")
	h.tap("Discard")
	h.waitShows("It is empty.")
	if len(h.entries()) != 1 {
		t.Error("the form is still open after Discard")
	}
	h.tap("Cancel")
	h.tap("Close")
	h.tap("Add item")
	h.entries()[1].SetText("Draft")
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Unsaved changes discarded")
}

// A long name is cut and does not make the list or a dialog wider.
func TestFolders_LongNameKeepsTheWidth(t *testing.T) {
	long := "A folder with a name of exactly fifty letters, 50."
	h, _ := startWith(t, login("First", long))
	h.tap("All items")
	for _, name := range []string{vault.AllItems, long} {
		h.tap(name)
		if w := h.list().Size().Width; w > 330 {
			t.Fatalf("the list is %v wide", w)
		}
		if name == vault.AllItems {
			h.tap(name)
		}
	}
	h.button(long)
}
