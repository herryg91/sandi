package tests

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Title comes before Type, Login is the default, and only the fields of the type are on screen (spec 003 FR-001).
func TestEntryForm_TitleThenType(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add entry")
	d := fyne.CurrentApp().Driver()
	title, kind := d.AbsolutePositionForObject(h.entries()[1]), d.AbsolutePositionForObject(h.button("Login"))
	if title.Y >= kind.Y {
		t.Errorf("Title at %v is not above Type at %v", title.Y, kind.Y)
	}
	if !h.button("Login").Selected || h.button("Secret Text").Selected {
		t.Error("Login is not the default type")
	}
	if !h.shows("Website / Application") || !h.shows("Username / ID") || h.shows("Secret text") {
		t.Error("the login form does not show exactly its own fields")
	}
	if len(h.entries()) != 6 {
		t.Errorf("%d fields on screen, want search, title, website, username, password and notes", len(h.entries()))
	}
	h.tap("Secret Text")
	if h.shows("Website / Application") || len(h.buttons("Generate")) != 0 || !h.shows("Secret text") || !h.shows("Enter adds a line · 64 KB maximum") {
		t.Error("the secret text form does not show exactly its own fields")
	}
}

// Changing the type asks first when input would be lost; no keeps everything, yes keeps title and notes only.
func TestEntryForm_ChangeTypeAsks(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add entry")
	e := h.entries()
	e[1].SetText("Kept title")
	e[5].SetText("Kept notes")
	h.tap("Secret Text")
	if h.shows("Change the type?") {
		t.Fatal("asked although only the title and the notes were filled")
	}
	if e = h.entries(); e[1].Text != "Kept title" || e[3].Text != "Kept notes" {
		t.Fatal("the title or the notes were lost with the type")
	}
	h.tap("Login")
	e = h.entries()
	e[2].SetText("https://demo.invalid")
	e[4].SetText("fake-password-1")
	h.tap("Secret Text")
	h.waitShows("Change the type?")
	h.tap("Keep editing")
	if e = h.entries(); !h.button("Login").Selected || e[2].Text != "https://demo.invalid" || e[4].Text != "fake-password-1" {
		t.Error("Keep editing changed the draft")
	}
	password := e[4]
	h.tap("Secret Text")
	h.tap("Discard and change")
	if e = h.entries(); !h.button("Secret Text").Selected || e[1].Text != "Kept title" || e[2].Text != "" || e[3].Text != "Kept notes" || password.Text != "" {
		t.Error("the change did not keep exactly the title and the notes")
	}
	h.tap("Login")
	if e = h.entries(); e[2].Text != "" || e[4].Text != "" {
		t.Error("discarded input came back")
	}
}

// A saved entry cannot change its type, and Save waits for the text a secret text needs.
func TestEntryForm_FixedTypeAndRequiredText(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add entry")
	h.tap("Secret Text")
	e := h.entries()
	e[1].SetText("Recovery codes")
	if !h.button("Save").Disabled() {
		t.Error("a secret text without text can be saved")
	}
	test.Type(e[2], "DEMO-01")
	h.tap("Save")
	h.waitShows("Recovery codes")
	h.tap("Edit")
	if len(h.buttons("Login")) != 0 || !h.shows("Secret Text") {
		t.Error("Edit offers another type")
	}
	if e = h.entries(); e[2].Text != "" || h.button("Save").Disabled() {
		t.Error("Edit shows the stored text, or needs it again")
	}
}

// A lock while a save runs drops its late result and says that the change needs a look.
func TestEntryForm_LockDuringSave(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add entry")
	h.entries()[1].SetText("Half-saved")
	save := h.button("Save")
	test.Tap(save)
	test.Tap(save)
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Check your last change")
	h.tap("OK")
	if h.list().Length() > 1 {
		t.Error("two taps on Save added the entry twice")
	}
}
