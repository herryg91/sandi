package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// The layouts below place objects by the spacing tokens, as the mock-ups' CSS grid and flex rules
// do. Fyne's own containers put theme padding between everything, which is what made the first
// screens look loose. Hidden objects, and objects with no size such as an empty message, take no space.

// column stacks objects top to bottom, gap apart, each as wide as the column. grow, if set,
// takes the spare height.
type column struct {
	gap  float32
	grow fyne.CanvasObject
}

func (l column) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	n := 0
	for _, o := range objs {
		m := o.MinSize()
		if !o.Visible() || m.IsZero() {
			continue
		}
		w = max(w, m.Width)
		h += m.Height
		n++
	}
	if n > 1 {
		h += l.gap * float32(n-1)
	}
	return fyne.NewSize(w, h)
}

func (l column) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	spare := size.Height - l.MinSize(objs).Height
	y := float32(0)
	for _, o := range objs {
		if !o.Visible() || o.MinSize().IsZero() {
			continue
		}
		h := o.MinSize().Height
		if o == l.grow && spare > 0 {
			h += spare
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h + l.gap
	}
}

// row lays objects left to right, gap apart, each at its minimum width and centred vertically.
// grow, if set, takes the spare width; stretch makes every object as tall as the row.
type row struct {
	gap     float32
	grow    fyne.CanvasObject
	stretch bool
}

func (l row) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	n := 0
	for _, o := range objs {
		m := o.MinSize()
		if !o.Visible() || m.IsZero() {
			continue
		}
		w += m.Width
		h = max(h, m.Height)
		n++
	}
	if n > 1 {
		w += l.gap * float32(n-1)
	}
	return fyne.NewSize(w, h)
}

func (l row) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	spare := size.Width - l.MinSize(objs).Width
	x := float32(0)
	for _, o := range objs {
		m := o.MinSize()
		if !o.Visible() || m.IsZero() {
			continue
		}
		w := m.Width
		if o == l.grow && spare > 0 {
			w += spare
		}
		h, y := m.Height, (size.Height-m.Height)/2
		if l.stretch {
			h, y = size.Height, 0
		}
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(w, h))
		x += w + l.gap
	}
}

// inset pads its objects: each fills the box less the insets.
type inset struct{ top, right, bottom, left float32 }

func (l inset) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objs {
		if o.Visible() {
			m := o.MinSize()
			w, h = max(w, m.Width), max(h, m.Height)
		}
	}
	return fyne.NewSize(w+l.left+l.right, h+l.top+l.bottom)
}

func (l inset) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(l.left, l.top))
		o.Resize(fyne.NewSize(size.Width-l.left-l.right, size.Height-l.top-l.bottom))
	}
}

// capped centres its objects at most width wide, like a max-width panel. middle centres them
// vertically at their minimum height; otherwise they fill the height.
type capped struct {
	width  float32
	middle bool
}

func (l capped) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objs {
		if o.Visible() {
			m := o.MinSize()
			w, h = max(w, m.Width), max(h, m.Height)
		}
	}
	return fyne.NewSize(w, h)
}

func (l capped) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	w := min(l.width, size.Width)
	for _, o := range objs {
		h, y := size.Height, float32(0)
		if l.middle {
			// A wrapped text is only as tall as its width allows: size it, then measure.
			o.Resize(fyne.NewSize(w, o.MinSize().Height))
			h = o.MinSize().Height
			y = max(0, (size.Height-h)/2)
		}
		o.Move(fyne.NewPos((size.Width-w)/2, y))
		o.Resize(fyne.NewSize(w, h))
	}
}

// sized gives its objects a minimum size, such as the 56 px of a list row; they fill the box.
type sized struct{ width, height float32 }

func (l sized) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := l.width, l.height
	for _, o := range objs {
		if o.Visible() {
			m := o.MinSize()
			w, h = max(w, m.Width), max(h, m.Height)
		}
	}
	return fyne.NewSize(w, h)
}

func (l sized) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
}

// upTo gives a vertical scroll the height of its content, up to height.
type upTo struct{ height float32 }

func (l upTo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objs {
		m := o.MinSize()
		if s, ok := o.(*container.Scroll); ok {
			m = s.Content.MinSize()
		}
		w, h = max(w, m.Width), max(h, min(l.height, m.Height))
	}
	return fyne.NewSize(w, h)
}

func (l upTo) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
}
