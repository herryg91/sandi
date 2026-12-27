package ui

import (
	"image/color"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/strength"
)

// Entry is a text field. It goes on screen inside an Input, which draws the op-input frame.
type Entry struct {
	widget.Entry
	frame *Input
	inner *container.Scroll // Fyne's scroll inside the entry, which a Page hands the wheel to
}

func NewEntry(placeholder string) *Entry {
	e := &Entry{}
	e.PlaceHolder = placeholder
	e.ExtendBaseWidget(e)
	return e
}

// NewPasswordEntry is an Entry that shows dots. It has no reveal button, as in the mock-ups:
// Reveal is on the details screen. An empty action item stops Fyne adding its own.
func NewPasswordEntry(placeholder string) *Entry {
	e := &Entry{}
	e.PlaceHolder = placeholder
	e.Password = true
	e.ActionItem = canvas.NewRectangle(color.Transparent)
	e.ExtendBaseWidget(e)
	return e
}

// CreateRenderer is Fyne's entry with its box and border hidden: the Input around it draws the
// op-input frame. A theme override could blank them too, but Fyne keys its font cache by override
// scope, so every overridden entry would parse the fonts again. It also keeps the entry's own
// scroll, for a Page.
func (e *Entry) CreateRenderer() fyne.WidgetRenderer {
	r := e.Entry.CreateRenderer()
	for _, o := range r.Objects() {
		switch v := o.(type) {
		case *canvas.Rectangle:
			if o != e.ActionItem {
				v.Hide()
			}
		case *container.Scroll:
			e.inner = v
		}
	}
	return r
}

func (e *Entry) FocusGained() {
	e.Entry.FocusGained()
	if e.frame != nil {
		e.frame.focused = true
		e.frame.Refresh()
	}
}

func (e *Entry) FocusLost() {
	e.Entry.FocusLost()
	if e.frame != nil {
		e.frame.focused = false
		e.frame.Refresh()
	}
}

// Input is the op-input frame around an Entry: sunken, line-strong border, key border and the
// focus ring while typing. lead (an icon) and trail (a unit or a text button) sit inside it.
type Input struct {
	widget.BaseWidget
	entry       *Entry
	lead, trail fyne.CanvasObject
	focused     bool
}

func NewInput(e *Entry, lead, trail fyne.CanvasObject) *Input {
	in := &Input{entry: e, lead: lead, trail: trail}
	e.frame = in
	in.ExtendBaseWidget(in)
	return in
}

// Tapped on the frame, outside the text, puts the cursor in the field.
func (in *Input) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(in); c != nil {
		c.Focus(in.entry)
	}
}

func (in *Input) Cursor() desktop.Cursor { return desktop.TextCursor }

func (in *Input) CreateRenderer() fyne.WidgetRenderer {
	r := &inputRenderer{
		in:    in,
		frame: canvas.NewRectangle(tok.sunken),
		ring:  canvas.NewRectangle(color.Transparent),
		field: in.entry,
	}
	r.frame.StrokeWidth, r.frame.CornerRadius = 1, radiusMD
	r.ring.StrokeWidth, r.ring.StrokeColor, r.ring.CornerRadius = 2, tok.focus, radiusMD+4
	r.Refresh()
	return r
}

type inputRenderer struct {
	in          *Input
	frame, ring *canvas.Rectangle
	field       *Entry
}

func (r *inputRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.ring, r.frame, r.field}
	if r.in.lead != nil {
		objs = append(objs, r.in.lead)
	}
	if r.in.trail != nil {
		objs = append(objs, r.in.trail)
	}
	return objs
}

func (r *inputRenderer) Destroy() {}

func (r *inputRenderer) MinSize() fyne.Size {
	m := r.field.MinSize()
	w, h := m.Width, max(controlH, m.Height)
	if r.in.lead != nil {
		w += space3 + r.in.lead.MinSize().Width
	}
	if r.in.trail != nil {
		t := r.in.trail.MinSize()
		w += t.Width + space2
		h = max(h, t.Height)
	}
	return fyne.NewSize(w, h)
}

func (r *inputRenderer) Layout(size fyne.Size) {
	r.frame.Resize(size)
	r.ring.Move(fyne.NewPos(-4, -4))
	r.ring.Resize(size.AddWidthHeight(8, 8))
	x, right := float32(0), size.Width
	if l := r.in.lead; l != nil {
		m := l.MinSize()
		l.Move(fyne.NewPos(space3, (size.Height-m.Height)/2))
		l.Resize(m)
		x = space3 + m.Width
	}
	if t := r.in.trail; t != nil {
		m := t.MinSize()
		right = size.Width - space2 - m.Width
		t.Move(fyne.NewPos(right, (size.Height-m.Height)/2))
		t.Resize(m)
	}
	h := r.field.MinSize().Height
	if r.in.entry.MultiLine {
		h = size.Height
	}
	r.field.Move(fyne.NewPos(x, (size.Height-h)/2))
	r.field.Resize(fyne.NewSize(right-x, h))
}

func (r *inputRenderer) Refresh() {
	r.frame.StrokeColor = tok.lineStrong
	if r.in.focused {
		r.frame.StrokeColor = tok.key
	}
	r.ring.Hidden = !r.in.focused
	r.frame.Refresh()
	r.ring.Refresh()
}

// NewIcon draws one of the mock-ups' icons at 16 px in a colour token.
func NewIcon(res fyne.Resource, c fyne.ThemeColorName) *canvas.Image {
	img := canvas.NewImageFromResource(theme.NewColoredResource(res, c))
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSquareSize(16))
	return img
}

// NewField is a label over its control, 8 px apart (op-field).
func NewField(label string, control fyne.CanvasObject, below ...fyne.CanvasObject) *fyne.Container {
	return container.New(column{gap: space2}, append([]fyne.CanvasObject{NewText(TextLabel, label), control}, below...)...)
}

// surface is a filled, bordered, rounded box with padding: a card, a well, a dialog.
type surface struct {
	fill, stroke color.Color
	radius       float32
	pad          inset
	shadow       bool
}

var (
	cardSurface      = surface{fill: tok.raised, stroke: tok.line, radius: radiusLG, pad: inset{space5, space5, space5, space5}}
	dialogSurface    = surface{fill: tok.raised, stroke: tok.lineStrong, radius: radiusLG, pad: inset{space5, space5, space5, space5}, shadow: true}
	wellSurface      = surface{fill: tok.sunken, stroke: tok.line, radius: radiusMD, pad: inset{space2, space2, space2, space3}}
	genSurface       = surface{fill: tok.ground, stroke: tok.line, radius: radiusMD, pad: inset{space4, space4, space4, space4}}
	fieldmarkSurface = surface{fill: tok.sunken, stroke: tok.lineStrong, radius: radiusMD, pad: inset{space2, 14, space2, 14}}
	toastSurface     = surface{fill: tok.raised, stroke: tok.lineStrong, radius: 999, pad: inset{space2, space4, space2, space2}, shadow: true}
)

func (s surface) around(content fyne.CanvasObject) *fyne.Container {
	bg := canvas.NewRectangle(s.fill)
	bg.StrokeColor, bg.StrokeWidth, bg.CornerRadius = s.stroke, 1, s.radius
	if s.shadow {
		bg.Shadow = canvas.Shadow{Color: tok.shadow, BlurRadius: 24, Offset: fyne.NewPos(0, 12), Variant: canvas.DropShadow}
	}
	return container.NewStack(bg, container.New(s.pad, content))
}

// NewWell is the op-well: a sunken line holding a value, with its actions on the right.
func NewWell(value fyne.CanvasObject, actions ...fyne.CanvasObject) *fyne.Container {
	acts := container.New(row{})
	for _, a := range actions {
		acts.Add(a)
	}
	return wellSurface.around(container.New(sized{height: controlH - 2*space2}, container.New(row{gap: space3, grow: value}, value, acts)))
}

// NewLockmark is the logo that marks the vault screens: the light version, drawn for dark surfaces.
func NewLockmark() fyne.CanvasObject {
	logo := canvas.NewImageFromResource(imageLogo)
	logo.FillMode = canvas.ImageFillContain
	logo.ScaleMode = canvas.ImageScaleSmooth
	logo.SetMinSize(fyne.NewSquareSize(40))
	return logo
}

// NewGround fills the window behind a screen with a token colour, such as vault behind Unlock.
func NewGround(c color.Color, content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(c), content)
}

// Monogram is the tile an entry gets instead of a favicon: its first letter in mono.
// Selected, and on the details header, it is key with on-key.
type Monogram struct {
	widget.BaseWidget
	letter          string
	large, selected bool
}

func NewMonogram(title string, large bool) *Monogram {
	m := &Monogram{large: large}
	m.ExtendBaseWidget(m)
	m.Set(title, false)
	return m
}

func (m *Monogram) Set(title string, selected bool) {
	m.letter, m.selected = "?", selected
	if r, _ := utf8.DecodeRuneInString(title); r != utf8.RuneError {
		m.letter = strings.ToUpper(string(r))
	}
	m.Refresh()
}

func (m *Monogram) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(tok.hover)
	bg.CornerRadius = radiusSM
	t := canvas.NewText("", tok.ink)
	t.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	t.Alignment = fyne.TextAlignCenter
	r := &monogramRenderer{m: m, bg: bg, letter: t}
	r.Refresh()
	return r
}

type monogramRenderer struct {
	m      *Monogram
	bg     *canvas.Rectangle
	letter *canvas.Text
}

func (r *monogramRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.letter} }
func (r *monogramRenderer) Destroy()                     {}

func (r *monogramRenderer) MinSize() fyne.Size {
	if r.m.large {
		return fyne.NewSquareSize(controlH)
	}
	return fyne.NewSquareSize(monogramSize)
}

func (r *monogramRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.letter.Resize(size)
}

func (r *monogramRenderer) Refresh() {
	r.letter.Text = r.m.letter
	r.letter.TextSize = 15
	r.bg.FillColor, r.letter.Color = tok.hover, tok.ink
	if r.m.large {
		r.letter.TextSize = 18
	}
	if r.m.large || r.m.selected {
		r.bg.FillColor, r.letter.Color = tok.key, tok.onKey
	}
	r.bg.Refresh()
	r.letter.Refresh()
}

// StrengthMeter is four bars, a hint on the left and the level on the right (op-meter, op-strength).
type StrengthMeter struct {
	Box   *fyne.Container
	segs  [4]*canvas.Rectangle
	hint  *Text
	level *Text
}

// strengthHint is the rule of thumb shown until the password is weak and needs its reason.
const strengthHint = "4 random words or 14+ characters"

func NewStrengthMeter() *StrengthMeter {
	m := &StrengthMeter{hint: NewText(TextCaption, strengthHint).Wrap(), level: NewText(TextCaption, "")}
	bars := container.NewGridWithColumns(4)
	for i := range m.segs {
		r := canvas.NewRectangle(tok.line)
		r.CornerRadius = radiusXS
		r.SetMinSize(fyne.NewSize(8, 4))
		m.segs[i] = r
		bars.Add(r)
	}
	m.Box = container.New(column{gap: space2}, bars, container.New(row{gap: space3, grow: m.hint}, m.hint, m.level))
	return m
}

// Set shows a result; an empty password shows empty bars and the hint.
func (m *StrengthMeter) Set(r strength.Result, empty bool) {
	lit, fill, word, c := 0, color.Color(tok.line), "", fyne.ThemeColorName(colorKeyText)
	hint := strengthHint
	switch {
	case empty:
	case r.Level == strength.Weak:
		lit, fill, word, c = 1, tok.danger, "Weak", colorDanger
		if r.Reason != "" {
			hint = r.Reason
		}
	case r.Level == strength.Fair:
		lit, fill, word, c = 2, tok.warn, "Fair", theme.ColorNameWarning
	case r.Level == strength.Good:
		lit, fill, word = 3, tok.key, "Good"
	default:
		lit, fill, word = 4, tok.key, "Strong"
	}
	for i, s := range m.segs {
		s.FillColor = tok.line
		if i < lit {
			s.FillColor = fill
		}
		s.Refresh()
	}
	m.hint.SetText(hint)
	if word == "" {
		m.level.SetText("")
		return
	}
	m.level.SetSpans(Span{Text: word, Style: TextCaptionStrong, Color: c})
}

// EntryRow is one entry in the list (op-entry): monogram, title and username, and Copy, which
// copies the password without opening the entry.
type EntryRow struct {
	widget.BaseWidget
	tile        *Monogram
	title, user *Text
	copy        *Button
}

func NewEntryRow() *EntryRow {
	r := &EntryRow{
		tile:  NewMonogram("", false),
		title: NewText(TextStrong, " ").Truncate(),
		user:  NewText(TextLabel, " ").Truncate(),
		copy:  NewButton("Copy", ButtonText, nil),
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *EntryRow) Set(e vault.EntrySummary, selected bool, copyPassword func()) {
	r.tile.Set(e.Title, selected)
	r.title.SetText(e.Title)
	sub := e.Username
	if sub == "" {
		sub = e.URL
	}
	r.user.SetText(sub)
	r.copy.OnTapped = copyPassword
}

func (r *EntryRow) CreateRenderer() fyne.WidgetRenderer {
	text := container.New(column{}, r.title, r.user)
	line := container.New(row{gap: space3, grow: text}, r.tile, text, r.copy)
	return widget.NewSimpleRenderer(container.New(sized{height: rowH}, container.New(inset{0, space2, 0, space3}, line)))
}

// Modal is a dialog over a scrim (op-dialog). It swallows taps and hovers outside its panel.
type Modal struct {
	widget.BaseWidget
	win   fyne.Window
	panel fyne.CanvasObject
}

func NewModal(win fyne.Window, content ...fyne.CanvasObject) *Modal {
	m := &Modal{win: win, panel: dialogSurface.around(container.New(column{gap: space3}, content...))}
	m.ExtendBaseWidget(m)
	return m
}

func (m *Modal) Open() {
	c := m.win.Canvas()
	c.Overlays().Add(m)
	m.Resize(c.Size())
}

func (m *Modal) Close() {
	m.win.Canvas().Overlays().Remove(m)
}

func (m *Modal) Tapped(*fyne.PointEvent)        {}
func (m *Modal) MouseIn(*desktop.MouseEvent)    {}
func (m *Modal) MouseMoved(*desktop.MouseEvent) {}
func (m *Modal) MouseOut()                      {}
func (m *Modal) Cursor() desktop.Cursor         { return desktop.DefaultCursor }
func (m *Modal) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(canvas.NewRectangle(tok.scrim), container.New(capped{width: dialogWidth + 2*space4, middle: true}, container.New(inset{space4, space4, space4, space4}, m.panel))))
}

// NewNotice is a modal with a message and one OK button, for what the user must read.
func NewNotice(win fyne.Window, title, message string) *Modal {
	ok := NewButton("OK", ButtonKey, nil)
	m := NewModal(win, NewText(TextDialogTitle, title).Wrap(), NewText(TextMuted, message).Wrap(), container.New(row{gap: space3}, ok))
	ok.OnTapped = m.Close
	return m
}
