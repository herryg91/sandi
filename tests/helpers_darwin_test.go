//go:build !ios

package tests

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// waitButton waits for a button that a slow step, such as reading a folder, brings on screen.
func (h *harness) waitButton(text string) {
	h.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for len(h.buttons(text)) == 0 {
		if time.Now().After(deadline) {
			h.t.Fatalf("button %q never appeared", text)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// fillMaster types the master password twice and ticks the box on the Create screen.
func (h *harness) fillMaster() {
	h.t.Helper()
	e := h.entries()
	e[0].SetText(master)
	e[1].SetText(master)
	h.check("I understand").SetChecked(true)
}

// pickerButton presses a button of Fyne's own picker, which is on top.
func (h *harness) pickerButton(label string) {
	h.t.Helper()
	for _, o := range h.objects() {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			test.Tap(b)
			return
		}
	}
	h.t.Fatalf("no picker button %q", label)
}

// pickerItem opens a folder or selects a file in Fyne's own picker; name has no extension there.
func (h *harness) pickerItem(name string) {
	h.t.Helper()
	for _, o := range h.objects() {
		item, ok := o.(fyne.Tappable)
		w, isWidget := o.(fyne.Widget)
		if !ok || !isWidget {
			continue
		}
		for _, part := range test.WidgetRenderer(w).Objects() {
			if l, ok := part.(*widget.Label); ok && l.Text == name {
				item.Tapped(&fyne.PointEvent{})
				return
			}
		}
	}
	h.t.Fatalf("no %q in the picker", name)
}

// pickFolder answers Choose folder with the folder name in the one the picker opens in, or with that one.
func (h *harness) pickFolder(name string) {
	h.t.Helper()
	h.tap("Choose folder")
	if name != "" {
		h.pickerItem(name)
	}
	h.pickerButton("Open")
}
