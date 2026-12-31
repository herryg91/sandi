package tests

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// Story 3: edit then cancel changes nothing; an edit with an empty password keeps the old one;
// delete asks first, and cancel keeps the entry.
func TestStory3_EditAndDelete(t *testing.T) {
	h := start(t)
	h.create()
	h.add("GitHub", "sam@example.com", "fake-password-1")
	h.list().Select(0)
	h.button("Reveal")

	h.tap("Edit")
	e := h.entries()
	// search, title, URL, username, password, notes
	e[1].SetText("Changed")
	h.tap("Cancel")
	h.tap("Discard")
	if h.shows("Changed") || !h.shows("GitHub") {
		t.Fatal("Cancel kept the edit")
	}

	h.tap("Edit")
	e = h.entries()
	e[1].SetText("GitHub work")
	test.Type(e[5], "fake recovery note")
	h.tap("Save")
	h.waitShows("GitHub work")
	if !h.shows("fake recovery note") {
		t.Error("the saved note is not shown")
	}
	h.tap("Reveal")
	if !h.shows("fake-password-1") {
		t.Error("an edit with an empty password field lost the stored password")
	}

	h.tap("Delete")
	h.tap("Cancel")
	if !h.shows("GitHub work") {
		t.Fatal("cancelling the delete removed the entry")
	}
	h.tap("Delete")
	h.tap("Delete")
	if h.list().Length() != 0 {
		t.Error("the entry was not deleted")
	}
}
