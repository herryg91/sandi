package tests

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"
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

// A finger that scrolls the page from a field must not open the keyboard: only a tap does, when it ends.
func TestKeyboard_OnlyATapOpensIt(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	c, e := h.app.Win.Canvas(), h.entries()
	c.Unfocus()
	e[2].TouchDown(&mobile.TouchEvent{})
	if c.Focused() != nil {
		t.Fatal("the field has the focus before the finger is lifted")
	}
	e[2].TouchCancel(&mobile.TouchEvent{}) // the finger scrolled away
	e[2].TouchUp(&mobile.TouchEvent{})
	if c.Focused() != nil {
		t.Fatal("scrolling gave the field the focus")
	}
	e[2].TouchDown(&mobile.TouchEvent{})
	e[2].TouchUp(&mobile.TouchEvent{})
	if c.Focused() != e[2] {
		t.Fatal("a tap did not give the field the focus")
	}
	e[1].TouchDown(&mobile.TouchEvent{}) // Back closed the keyboard, and the URL still has the focus
	e[1].TouchCancel(&mobile.TouchEvent{})
	if c.Focused() != e[2] {
		t.Error("scrolling moved the focus")
	}
}

// A finger that starts on a field scrolls the page, unless the field has more text to show that way.
func TestKeyboard_DragFromAFieldScrollsThePage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	base := test.NewTempApp(t)
	phone := &queuedTestApp{App: base, driver: &queuedTestDriver{Driver: base.Driver(), phone: true}}
	fyne.SetCurrentApp(phone)
	t.Cleanup(func() {
		phone.driver.drain()
		fyne.SetCurrentApp(base)
	})
	h := startIn(t, phone, home)
	h.app.Win.Resize(fyne.NewSize(360, 640))
	h.create()
	h.tap("Add item")
	where := fyne.CurrentApp().Driver().AbsolutePositionForObject
	e := h.entries()
	drag := func(from fyne.CanvasObject, dy float32) float32 {
		// As the driver does: the last thing under the finger that can be dragged gets the whole movement.
		var target fyne.Draggable
		at, before := where(from).AddXY(20, 10), where(e[0]).Y
		for _, o := range h.objects() {
			if d, ok := o.(fyne.Draggable); ok {
				p, s := where(o), o.Size()
				if at.X >= p.X && at.Y >= p.Y && at.X < p.X+s.Width && at.Y < p.Y+s.Height {
					target = d
				}
			}
		}
		target.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(1, dy)})
		target.DragEnd()
		return where(e[0]).Y - before
	}
	if by := drag(e[1], -60); by != -60 {
		t.Errorf("a drag from the URL moved the page by %v, want -60", by)
	}
	notes := e[len(e)-1]
	notes.SetText(strings.Repeat("line\n", 12))
	if by := drag(notes, -20); by != 0 {
		t.Errorf("notes with more text below moved the page by %v", by)
	}
	if by := drag(e[1], 60); by != 60 {
		t.Errorf("a drag back moved the page by %v, want 60", by)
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
