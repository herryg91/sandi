package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// linesHeight is how tall a revealed text gets before it scrolls.
const linesHeight = 200

// maskedMax is the longest text, in bytes, that a field of many lines shows as dots. Fyne draws as many
// dots on every line as the whole text has characters, so 64 KB would take a gigabyte and a second per key.
const maskedMax = 2048

// NewSecretEditor is a masked field of many lines. Enter adds a line, long lines wrap on screen
// only, and cut and copy stay off, shown or not. A long text is covered instead of dotted.
func NewSecretEditor(placeholder string) *Entry {
	e := NewPasswordEntry(placeholder)
	e.MultiLine = true
	e.Wrapping = fyne.TextWrapBreak
	e.TextStyle = faceMono
	e.SetMinRowsVisible(5)
	e.cover = NewText(TextMuted, "").Wrap()
	e.cover.Hide()
	return e
}

// remask shows, dots or covers the field for a text of size bytes.
func (e *Entry) remask(size int) {
	covered := e.masked && e.cover != nil && size > maskedMax
	dots := e.masked && !covered
	if covered == !e.Visible() && dots == e.Password {
		return
	}
	e.Password = dots
	if e.cover == nil {
		e.Refresh()
		return
	}
	if !covered {
		e.cover.Hide()
		e.Show()
		e.Refresh()
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil && c.Focused() == e {
		c.Unfocus()
	}
	e.Hide()
	e.cover.SetText("A long text is hidden here. Show it to change it.")
	e.cover.Show()
}

// SecretLines shows a revealed text exactly as stored, in a box of its own that scrolls. It cannot be
// selected, so nothing leaves it but through Copy.
type SecretLines struct {
	widget.BaseWidget
	label  *widget.Label
	scroll *container.Scroll
}

// NewSecretLines makes a string of text for the label (S4); the caller zeroes text.
func NewSecretLines(text []byte) *SecretLines {
	l := &SecretLines{label: widget.NewLabelWithStyle(string(text), fyne.TextAlignLeading, faceMono)}
	l.label.Wrapping = fyne.TextWrapBreak
	l.scroll = container.NewVScroll(l.label)
	l.ExtendBaseWidget(l)
	return l
}

// String is the text on screen, as a test reads it.
func (l *SecretLines) String() string { return l.label.Text }

// Wipe drops the text and the lines drawn from it.
func (l *SecretLines) Wipe() { l.label.SetText("") }

func (l *SecretLines) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.New(sized{height: linesHeight}, l.scroll))
}
