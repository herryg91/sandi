package tests

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// Title comes before Type, Login is the default, and only the fields of the type are on screen (spec 003 FR-001).
func TestItemForm_TitleThenType(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	d := fyne.CurrentApp().Driver()
	title, kind := d.AbsolutePositionForObject(h.entries()[1]), d.AbsolutePositionForObject(h.button("Login"))
	if title.Y >= kind.Y {
		t.Errorf("Title at %v is not above Type at %v", title.Y, kind.Y)
	}
	if !h.button("Login").Selected || h.button("Secret Text").Selected {
		t.Error("Login is not the default type")
	}
	if !h.shows("URL") || !h.shows("Username / ID") || h.shows("Secret text") {
		t.Error("the login form does not show exactly its own fields")
	}
	if len(h.entries()) != 6 {
		t.Errorf("%d fields on screen, want search, title, website, username, password and notes", len(h.entries()))
	}
	h.tap("Secret Text")
	if !h.shows("URL") || len(h.buttons("Generate")) != 0 || !h.shows("Secret text") || !h.shows("Enter adds a line · 64 KB maximum") {
		t.Error("the secret text form does not show exactly its own fields")
	}
}

// Changing the type asks first when input would be lost; no keeps everything, yes keeps title and notes only.
func TestItemForm_ChangeTypeAsks(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	e := h.entries()
	e[1].SetText("Kept title")
	e[5].SetText("Kept notes")
	h.tap("Secret Text")
	if h.shows("Change the type?") {
		t.Fatal("asked although only the title and the notes were filled")
	}
	if e = h.entries(); e[1].Text != "Kept title" || e[4].Text != "Kept notes" {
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
	if e = h.entries(); !h.button("Secret Text").Selected || e[1].Text != "Kept title" || e[2].Text != "https://demo.invalid" || e[3].Text != "" || e[4].Text != "Kept notes" || password.Text != "" {
		t.Error("the change did not keep exactly the title and the notes")
	}
	h.tap("Login")
	if e = h.entries(); e[2].Text != "https://demo.invalid" || e[4].Text != "" {
		t.Error("discarded input came back")
	}
}

// A saved entry cannot change its type, and Save waits for the text a secret text needs.
func TestItemForm_FixedTypeAndRequiredText(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret Text")
	e := h.entries()
	e[1].SetText("Recovery codes")
	if !h.button("Save").Disabled() {
		t.Error("a secret text without text can be saved")
	}
	test.Type(e[3], "DEMO-01")
	h.tap("Save")
	h.waitShows("Recovery codes")
	h.tap("Edit")
	if len(h.buttons("Login")) != 0 || !h.shows("Secret Text") {
		t.Error("Edit offers another type")
	}
	if e = h.entries(); e[3].Text != "" || h.button("Save").Disabled() {
		t.Error("Edit shows the stored text, or needs it again")
	}
}

// While a save runs the form takes no edit and no second tap, so the entry is saved once and as shown.
func TestItemForm_ClosedDuringSave(t *testing.T) {
	h := start(t)
	path := h.create()
	h.tap("Add item")
	title := h.entries()[1]
	title.SetText("Once")
	save := h.button("Save")
	h.fa.Clipboard().SetContent("pasted")
	test.Tap(save)
	title.TypedShortcut(&fyne.ShortcutPaste{Clipboard: h.fa.Clipboard()})
	title.Edit(1, []byte("x"))
	// A change that gets through all the same must not bring Save back.
	title.OnChanged(title.Text)
	if !title.Disabled() || !save.Disabled() || title.Text != "Once" {
		t.Errorf("during the save: field closed %v, Save closed %v, title %q", title.Disabled(), save.Disabled(), title.Text)
	}
	test.Tap(save)
	h.waitShows("No username")
	if list, err := rowsOf(openCopy(t, path).ListItems("", nil)); err != nil || len(list) != 1 {
		t.Errorf("%d entries saved, %v", len(list), err)
	}
}

// The generator makes and sets no password while a save runs, which would not be the one that is saved.
func TestItemForm_GeneratorClosedDuringSave(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.entries()[1].SetText("Once")
	h.tap("Generate")
	h.tap("Use password")
	password, save, again, use := h.entries()[4], h.button("Save"), h.button("New"), h.button("Use password")
	saved := password.Text
	test.Tap(save)
	test.Tap(again)
	test.Tap(use)
	if password.Text != saved {
		t.Error("the form shows another password than the one it saves")
	}
	h.waitShows("No username")
}

// A save that did not happen gives the form back.
func TestItemForm_OpenAfterDeclinedSave(t *testing.T) {
	h, _ := startV1(t, filestore.Desktop{})
	h.draftText("Codes", "DEMO-01")
	h.tap("Cancel")
	for _, e := range h.entries() {
		if e.Disabled() {
			t.Fatal("a field stayed closed")
		}
	}
}

// A save that ends after another form was opened does not count that form's draft as saved.
func TestItemForm_LateSaveKeepsNextDraft(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.entries()[1].SetText("First")
	add := h.button("Add item")
	test.Tap(h.button("Save"))
	test.Tap(add)
	h.tap("Discard")
	h.entries()[1].SetText("Second")
	h.waitShows("First")
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Unsaved changes discarded")
}

// A lock while a save runs drops its late result and says that the change needs a look.
func TestItemForm_LockDuringSave(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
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
