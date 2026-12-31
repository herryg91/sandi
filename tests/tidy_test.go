package tests

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func TestTidy_MergePreviewAndSelection(t *testing.T) {
	h := start(t)
	path := h.create()
	h.add("First", "example-user", "example-password")
	h.draftText("Codes", "1234")
	h.tap("Select")
	h.waitShows("No item selected.")
	h.tap("Select all")
	h.tap("Merge")
	h.waitShows("Merge 2 items")
	// The first title is kept at first; another choice changes what the merged item will hold.
	if !h.button("Codes").Selected || !h.shows("First") {
		t.Fatal("the preview does not start with the first item")
	}
	h.tap("First")
	if !h.button("First").Selected || h.button("Codes").Selected || !h.shows("User password") || !h.shows("Codes") {
		t.Fatal("the preview does not follow the choice")
	}
	h.tap("Merge items")
	h.waitShows("First")
	rows := listed(t, path).Rows
	if len(rows) != 1 || rows[0].Title != "First" || len(rows[0].Credentials) != 2 ||
		rows[0].Credentials[1].Name != "Codes" || rows[0].Credentials[1].Kind != vault.KindText {
		t.Fatalf("merge: %+v", rows)
	}
	if h.list().Length() != 3 {
		t.Fatal("merged item was not expanded")
	}
}

func TestTidy_MergeNamesWhatGoesToTheNotes(t *testing.T) {
	a, b := login("Alpha", ""), login("Beta", "")
	a.URL, b.URL, b.Notes = "https://a.example", "https://b.example", []byte("Kept note")
	h, path := startWith(t, a, b)
	h.tap("Select")
	h.tap("Select all")
	h.tap("Merge")
	for _, text := range []string{"URL: https://a.example", "Added to the notes: https://b.example"} {
		if !h.shows(text) {
			t.Errorf("the preview misses %q", text)
		}
	}
	h.tap("Cancel")
	if len(listed(t, path).Rows) != 2 {
		t.Error("Cancel merged the items")
	}
}

func TestTidy_MoveToNewFolderAndPruneSelection(t *testing.T) {
	h, path := startWith(t, login("Alpha", ""), login("Beta", ""))
	h.tap("Select")
	if !h.button("Move to folder").Disabled() || !h.button("Merge").Disabled() {
		t.Error("nothing is selected, and Move or Merge works")
	}
	h.tap("Select all")
	h.entries()[0].SetText("Alpha")
	h.waitShows("1 selected")
	h.tap("Move to folder")
	h.waitShows("Move 1 item")
	h.tap("New folder")
	h.entries()[0].SetText("Work")
	h.tap("Create folder")
	h.button("Work")
	list := listed(t, path)
	if len(list.Folders) != 1 || list.Folders[0].Name != "Work" || list.Folders[0].Count != 1 ||
		list.Rows[0].Folder == (vault.ID{}) || list.Rows[1].Folder != (vault.ID{}) {
		t.Fatalf("move: %+v", list)
	}
	h.tap("Select")
	h.tap("Select all")
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Beta")
	if h.shows("1 selected") {
		t.Fatal("selection survived lock")
	}
}

// Choosing a folder saves at once.
func TestTidy_MoveToSavedFolder(t *testing.T) {
	h, path := startWith(t, login("Alpha", "Work"), login("Beta", ""), login("Gamma", ""))
	h.tap("Select")
	h.tap("Select all")
	h.tap("Move to folder")
	h.tap("Work")
	h.button("Work")
	h.button("Select")
	if list := listed(t, path); list.UnfiledCount != 0 || list.Folders[0].Count != 3 {
		t.Errorf("move: %+v", list)
	}
}

// A lock closes the merge and nothing is merged later; a save that fails keeps the selection and the file.
func TestTidy_LockAndFailedSave(t *testing.T) {
	h, path := startWith(t, login("Alpha", "Work"), login("Beta", ""))
	before := readFile(t, path)
	h.tap("Select")
	h.tap("Select all")
	h.tap("Merge")
	h.app.LockNow()
	if h.shows("Merge 2 items") {
		t.Fatal("the merge is still open after the lock")
	}
	h.unlock(master)
	h.waitShows("Beta")
	if err := os.WriteFile(path, append(bytes.Clone(before), 0), 0o600); err != nil {
		t.Fatal(err)
	}
	changed := readFile(t, path)
	h.tap("Select")
	h.tap("Select all")
	h.tap("Move to folder")
	h.tap("Work")
	h.waitShows("This vault was changed on another device")
	if !h.shows("moved 2 items to Work") && !h.shows("Moved 2 items to Work") {
		t.Error("the waiting change is not named")
	}
	if !bytes.Equal(readFile(t, path), changed) {
		t.Error("the file was written")
	}
}

// The part of a dialog that scrolls is read out like the rest of it.
func TestTidy_DialogsAreSpoken(t *testing.T) {
	h, _ := startWith(t, login("Alpha", "Work"), login("Beta", ""))
	h.tap("All items")
	for _, want := range []string{"All items", "Work", "No folder"} {
		if !slices.ContainsFunc(h.spoken(), func(s string) bool { return strings.HasPrefix(s, want) }) {
			t.Errorf("the folder menu does not say %q: %v", want, h.spoken())
		}
	}
	h.tap("Cancel")
	h.tap("Select")
	h.tap("Select all")
	h.tap("Merge")
	for _, want := range []string{"Alpha", "Beta", "User password"} {
		if !slices.ContainsFunc(h.spoken(), func(s string) bool { return strings.HasPrefix(s, want) }) {
			t.Errorf("the merge does not say %q: %v", want, h.spoken())
		}
	}
}
