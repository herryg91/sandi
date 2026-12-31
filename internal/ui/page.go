package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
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

// Follow keeps the line with the cursor of e, a field of many lines, in view while it is typed in.
func (p *Page) Follow(e *Entry) {
	e.OnCursorChanged = func() {
		if e.inner == nil || e.frame == nil || !e.frame.focused {
			return
		}
		line := fyne.MeasureText("M", theme.TextSize(), e.TextStyle).Height
		d := fyne.CurrentApp().Driver()
		y := d.AbsolutePositionForObject(e).Y - d.AbsolutePositionForObject(p.scroll.Content).Y + float32(e.CursorRow)*line - e.inner.Offset.Y
		view := p.scroll.Size().Height
		at := p.scroll.Offset
		switch {
		case y < at.Y:
			at.Y = y
		case y+3*line > at.Y+view:
			at.Y = y + 3*line - view
		default:
			return
		}
		p.scroll.ScrollToOffset(at)
	}
}

// ScrollTo puts o at the top; what was just added to the page gets its place first.
func (p *Page) ScrollTo(o fyne.CanvasObject) {
	p.scroll.Refresh()
	d := fyne.CurrentApp().Driver()
	offset := d.AbsolutePositionForObject(o).Y - d.AbsolutePositionForObject(p.scroll.Content).Y
	p.scroll.ScrollToOffset(fyne.NewPos(0, max(0, offset)))
}

// pageWheel is the layer that takes the wheel for its Page.
type pageWheel struct {
	widget.BaseWidget
	page *Page
}

func (w *pageWheel) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}

// Scrolled sends the wheel to a multi-line field or a revealed text under the pointer while it can
// still scroll that way, as a browser does with a text area, and to the page otherwise.
func (w *pageWheel) Scrolled(ev *fyne.ScrollEvent) {
	if s := scrollAt(w.page.scroll.Content, ev.AbsolutePosition); s != nil {
		up := ev.Scrolled.DY > 0 && s.Offset.Y > 0
		down := ev.Scrolled.DY < 0 && s.Offset.Y < s.Content.Size().Height-s.Size().Height
		if up || down {
			s.Scrolled(ev)
			return
		}
	}
	w.page.scroll.Scrolled(ev)
}

// scrollAt finds the scroll of the multi-line Input or SecretLines at pos, an absolute position, among o and what it contains.
func scrollAt(o fyne.CanvasObject, pos fyne.Position) *container.Scroll {
	if !o.Visible() {
		return nil
	}
	var inner *container.Scroll
	switch v := o.(type) {
	case *Input:
		if v.entry.MultiLine {
			inner = v.entry.inner
		}
	case *SecretLines:
		inner = v.scroll
	case *fyne.Container:
		for _, c := range v.Objects {
			if s := scrollAt(c, pos); s != nil {
				return s
			}
		}
	}
	if inner == nil {
		return nil
	}
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
	size := o.Size()
	if pos.X < at.X || pos.Y < at.Y || pos.X >= at.X+size.Width || pos.Y >= at.Y+size.Height {
		return nil
	}
	return inner
}
