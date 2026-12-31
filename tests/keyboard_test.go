package tests

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/ui"
)

// between fails unless o is on screen from the height top down to bottom.
func between(t *testing.T, what string, o fyne.CanvasObject, top, bottom float32) {
	t.Helper()
	y := fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Y
	if y < top || y+o.Size().Height > bottom {
		t.Errorf("%s is at %v to %v, want it from %v to %v", what, y, y+o.Size().Height, top, bottom)
	}
}

// The on-screen keyboard of a phone takes the lower part of the window: the field in use moves above it.
func TestKeyboard_FieldStaysInView(t *testing.T) {
	h := start(t)
	win := h.app.Win
	win.Resize(fyne.NewSize(800, 1000))
	h.tap("Create new vault")
	confirm := h.entries()[1]
	win.Canvas().Focus(confirm)
	win.Resize(fyne.NewSize(800, 340))
	between(t, "Confirm master password", confirm, 0, 340)

	h = start(t)
	win = h.app.Win
	h.create()
	h.tap("Add item")
	for i, name := range []string{"title", "URL", "username", "password", "notes"} {
		field := h.entries()[i+1] // after the search
		win.Resize(fyne.NewSize(800, 1200))
		win.Canvas().Focus(field)
		win.Resize(fyne.NewSize(800, 380))
		save := fyne.CurrentApp().Driver().AbsolutePositionForObject(h.button("Save")).Y
		between(t, name, field, 0, save)
	}
}

func TestKeyboard_DialogStaysInView(t *testing.T) {
	h := start(t)
	win := h.app.Win
	win.Resize(fyne.NewSize(800, 1000))
	h.tap("Create new vault")
	h.tap("Change")
	var name *ui.Entry
	for _, e := range h.rawEntries() {
		if e.PlaceHolder == "Passwords.sandi" {
			name = e
		}
	}
	win.Canvas().Focus(name)
	win.Resize(fyne.NewSize(800, 240)) // shorter than the dialog
	between(t, "File name", name, 0, 240)
}

// With the keyboard already open, the next field moves above it too.
func TestKeyboard_NextFieldComesIntoView(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	win := h.app.Win
	win.Resize(fyne.NewSize(800, 380))
	e := h.entries()
	for _, field := range []*ui.Entry{e[4], e[1], e[5]} { // password, title, notes
		win.Canvas().Focus(field)
		between(t, field.PlaceHolder, field, 0, fyne.CurrentApp().Driver().AbsolutePositionForObject(h.button("Save")).Y)
	}
}

// Save with a URL that cannot be saved leads to the field and its reason, wherever the form was.
func TestItemForm_RefusedURLIsShown(t *testing.T) {
	h := start(t)
	h.create()
	win := h.app.Win
	win.Resize(fyne.NewSize(800, 420))
	h.tap("Add item")
	e := h.entries()
	test.Type(e[1], "Online shop")
	test.Type(e[2], "shop.example.com")
	win.Canvas().Focus(e[4])
	test.Scroll(win.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(e[1]).AddXY(20, 10), 0, -2000)
	h.tap("Save")
	if win.Canvas().Focused() != e[2] {
		t.Error("the URL does not have the focus")
	}
	save := fyne.CurrentApp().Driver().AbsolutePositionForObject(h.button("Save")).Y
	between(t, "URL", e[2], 0, save)
	if !h.speaks("Start with http:// or https://, or leave it empty") {
		t.Error("the reason is not read out")
	}
	for _, o := range h.objects() {
		if text, ok := o.(*ui.Text); ok && text.String() == "Start with http:// or https://, or leave it empty" {
			between(t, "the reason", text, 0, save)
			return
		}
	}
	t.Error("no reason on screen")
}
