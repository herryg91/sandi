package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Page is the vertical scroll of a screen or of the pane. Fyne gives a wheel event to the deepest
// scrollable object under the pointer, and every Fyne entry holds a scroll of its own, so over a
// field the page would not move. A wheel layer lies over the scroll and takes the wheel instead;
// it is not tappable, hoverable or draggable, so the fields under it still get every other event.
type Page struct {
	widget.BaseWidget
	scroll *container.Scroll
	wheel  *pageWheel
}

func NewPage(content fyne.CanvasObject) *Page {
	p := &Page{scroll: container.NewVScroll(content)}
	p.wheel = &pageWheel{page: p}
	p.wheel.ExtendBaseWidget(p.wheel)
	p.ExtendBaseWidget(p)
	return p
}

func (p *Page) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(p.scroll, p.wheel))
}

// pageWheel is the layer that takes the wheel for its Page.
type pageWheel struct {
	widget.BaseWidget
	page *Page
}

func (w *pageWheel) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}

// Scrolled sends the wheel to a multi-line field under the pointer while it can still scroll that
// way, as a browser does with a text area, and to the page otherwise.
func (w *pageWheel) Scrolled(ev *fyne.ScrollEvent) {
	if in := fieldAt(w.page.scroll.Content, ev.AbsolutePosition); in != nil && in.entry.inner != nil {
		s := in.entry.inner
		up := ev.Scrolled.DY > 0 && s.Offset.Y > 0
		down := ev.Scrolled.DY < 0 && s.Offset.Y < s.Content.Size().Height-s.Size().Height
		if up || down {
			s.Scrolled(ev)
			return
		}
	}
	w.page.scroll.Scrolled(ev)
}

// fieldAt finds the multi-line Input at pos, an absolute position, among o and what it contains.
func fieldAt(o fyne.CanvasObject, pos fyne.Position) *Input {
	switch v := o.(type) {
	case *Input:
		if !v.entry.MultiLine || !v.Visible() {
			return nil
		}
		at := fyne.CurrentApp().Driver().AbsolutePositionForObject(v)
		size := v.Size()
		if pos.X >= at.X && pos.Y >= at.Y && pos.X < at.X+size.Width && pos.Y < at.Y+size.Height {
			return v
		}
	case *fyne.Container:
		if !v.Visible() {
			return nil
		}
		for _, c := range v.Objects {
			if in := fieldAt(c, pos); in != nil {
				return in
			}
		}
	}
	return nil
}
