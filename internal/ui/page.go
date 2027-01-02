package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// labelRoom is the height of the label over a field.
const labelRoom = 28

// Page is the vertical scroll of a screen, a dialog or the pane. Fyne gives a wheel event to the deepest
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

// Resize also moves the field in use back into view when the page gets shorter, as when a phone's keyboard opens.
func (p *Page) Resize(size fyne.Size) {
	shorter := size.Height < p.Size().Height
	p.BaseWidget.Resize(size)
	if !shorter {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		if e, ok := c.Focused().(*Entry); ok && pageOf(p, nil, e.frame) == p {
			p.reveal(e)
		}
	}
}

// Follow keeps the line with the cursor of e, a field of many lines, in view while it is typed in.
func (p *Page) Follow(e *Entry) {
	e.OnCursorChanged = func() {
		if e.inner != nil && e.frame != nil && e.frame.focused {
			p.reveal(e)
		}
	}
}

// reveal scrolls just far enough to show e with its label, or the line with the cursor if e is taller than the page.
func (p *Page) reveal(e *Entry) {
	d := fyne.CurrentApp().Driver()
	content := d.AbsolutePositionForObject(p.scroll.Content).Y
	top := d.AbsolutePositionForObject(e.frame).Y - content - labelRoom
	bottom := top + labelRoom + e.frame.Size().Height + ringRoom
	if e.MultiLine && e.inner != nil && bottom-top > p.scroll.Size().Height {
		line := fyne.MeasureText("M", theme.TextSize(), e.TextStyle).Height
		top = d.AbsolutePositionForObject(e).Y - content + float32(e.CursorRow)*line - e.inner.Offset.Y
		bottom = top + 3*line
	}
	at := p.scroll.Offset
	at.Y = min(max(at.Y, bottom-p.scroll.Size().Height), top)
	if at != p.scroll.Offset {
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
		if scrollable(s, ev.Scrolled.DY) {
			s.Scrolled(ev)
			return
		}
	}
	w.page.scroll.Scrolled(ev)
}

// scrollable reports whether s has more to show in the direction of dy: above if it is positive, else below.
func scrollable(s *container.Scroll, dy float32) bool {
	return dy > 0 && s.Offset.Y > 0 || dy < 0 && s.Offset.Y < s.Content.Size().Height-s.Size().Height
}

// pageOf finds the innermost page around in, among o and what it contains; page is the one around o.
func pageOf(o fyne.CanvasObject, page *Page, in *Input) *Page {
	switch v := o.(type) {
	case *Input:
		if v == in {
			return page
		}
	case *Modal:
		return pageOf(v.body, page, in)
	case *Page:
		return pageOf(v.scroll.Content, v, in)
	case *fyne.Container:
		for _, c := range v.Objects {
			if p := pageOf(c, page, in); p != nil {
				return p
			}
		}
	}
	return nil
}

// scrollAt finds the scroll of the multi-line Input, SecretLines, RowList or long part of a dialog at pos, an absolute position, among o and what it contains.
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
	case *RowList:
		inner = v.scroll
	case *container.Scroll:
		inner = v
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
