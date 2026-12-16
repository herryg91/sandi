package tests

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// The wheel scrolls the entry form even with the pointer over a field: Fyne gives the wheel to
// the deepest scrollable object, and every Fyne entry holds a scroll of its own.
func TestUI_WheelOverFieldScrollsPage(t *testing.T) {
	h := start(t)
	h.create()
	h.app.Win.Resize(fyne.NewSize(800, 420)) // short enough that the form must scroll
	h.tap("Add entry")
	title := h.entries()[1] // search, title
	d := fyne.CurrentApp().Driver()
	before := d.AbsolutePositionForObject(title)
	test.Scroll(h.app.Win.Canvas(), before.AddXY(20, 10), 0, -120)
	if after := d.AbsolutePositionForObject(title); after.Y >= before.Y {
		t.Errorf("the wheel over the title field did not scroll the form: y %v, then %v", before.Y, after.Y)
	}
}
