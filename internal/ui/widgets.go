package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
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
	// guarded keeps copy and cut off the clipboard, shown or not: only Sandi's Copy clears it again.
	guarded bool
	// masked: dots, or the cover for a long text, stand in for the text until Show.
	masked bool
	cover  *Text // what a field of many lines shows in place of a long masked text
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
	e.Password, e.guarded, e.masked = true, true, true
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

// Keyboard keeps the password keyboard for a guarded field while its text is shown, too.
func (e *Entry) Keyboard() mobile.KeyboardType {
	if e.guarded {
		return mobile.PasswordKeyboard
	}
	return e.Entry.Keyboard()
}

func (e *Entry) TypedShortcut(s fyne.Shortcut) {
	// Fyne pastes into a disabled field and undoes its edits.
	if e.Disabled() {
		return
	}
	if p, paste := s.(*fyne.ShortcutPaste); paste {
		e.insert(exactClipboard(p.Clipboard).Content())
		return
	}
	if _, cut := s.(*fyne.ShortcutCut); e.guarded && cut {
		return
	}
	if _, copied := s.(*fyne.ShortcutCopy); e.guarded && copied {
		return
	}
	e.Entry.TypedShortcut(s)
}

// TappedSecondary opens the field's menu; Fyne leaves Cut and Copy out of it for a field that shows dots.
func (e *Entry) TappedSecondary(ev *fyne.PointEvent) {
	shown := e.guarded && !e.Password
	e.Password = e.Password || e.guarded
	e.Entry.TappedSecondary(ev)
	if shown {
		e.Password = false
		e.Refresh()
	}
}

func (e *Entry) FocusGained() {
	e.Entry.FocusGained()
	keyboardFor(e)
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

// Edit applies what a keyboard did in one step: deletes characters before the cursor, then puts text there.
func (e *Entry) Edit(deletes int, text []byte) {
	if e.Disabled() {
		return
	}
	for range deletes {
		e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	}
	if len(text) > 0 {
		// S3
		e.insert(string(text))
	}
}

// insert puts text at the cursor. Fyne's paste is the one way in that keeps every character.
func (e *Entry) insert(text string) {
	if len(e.Text)+len(text) > maskedMax {
		e.remask(len(e.Text) + len(text))
	}
	e.Entry.TypedShortcut(&fyne.ShortcutPaste{Clipboard: typedText(text)})
	e.remask(len(e.Text))
}

func (e *Entry) TypedRune(r rune) {
	e.Entry.TypedRune(r)
	e.remask(len(e.Text))
}

func (e *Entry) TypedKey(k *fyne.KeyEvent) {
	e.Entry.TypedKey(k)
	e.remask(len(e.Text))
}

func (e *Entry) SetText(text string) {
	if len(text) > maskedMax {
		e.remask(len(text))
	}
	e.Entry.SetText(text)
	e.remask(len(text))
}

// typedText is a clipboard that holds one edit.
type typedText string

func (t typedText) Content() string { return string(t) }
func (typedText) SetContent(string) {}

// Wipe empties the field; Fyne drops its undo steps with the text.
func (e *Entry) Wipe() {
	e.SetText("")
	forgetKeyboard()
}

// NewShowButton shows what is typed in a password field until Hide; a form is rebuilt when it
// is left, so its fields always come back as dots.
func NewShowButton(e *Entry) *Button {
	b := NewIconButton(iconEye, "Show", nil)
	b.OnTapped = func() {
		e.masked = !e.masked
		e.remask(len(e.Text))
		b.SetIcon(iconEye, "Show")
		if !e.masked {
			b.SetIcon(iconHide, "Hide")
		}
		if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil && e.Visible() {
			c.Focus(e)
		}
	}
	return b
}

// Input is the op-input frame around an Entry: sunken, line-strong border, key border and the
// focus ring while typing. lead (an icon) and trail (a unit or a text button) sit inside it.
type Input struct {
	widget.BaseWidget
	entry       *Entry
	lead, trail fyne.CanvasObject
	label       string // the name NewField gives it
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
	if c := fyne.CurrentApp().Driver().CanvasForObject(in); c != nil && in.entry.Visible() {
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
	if r.in.entry.cover != nil {
		objs = append(objs, r.in.entry.cover)
	}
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
		y := (size.Height - m.Height) / 2
		if r.in.entry.MultiLine {
			y = 0
		}
		t.Move(fyne.NewPos(right, y))
		t.Resize(m)
	}
	h := r.field.MinSize().Height
	if r.in.entry.MultiLine {
		h = size.Height
	}
	r.field.Move(fyne.NewPos(x, (size.Height-h)/2))
	r.field.Resize(fyne.NewSize(right-x, h))
	if c := r.in.entry.cover; c != nil {
		c.Move(fyne.NewPos(space3, space3))
		c.Resize(fyne.NewSize(right-2*space3, h-2*space3))
	}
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
	name := NewText(TextLabel, label)
	if in, ok := control.(*Input); ok {
		in.label, name.said = label, silent
	}
	return container.New(column{gap: space2}, append([]fyne.CanvasObject{name, control}, below...)...)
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

// kindStyle is how an entry type looks and reads.
type kindStyle struct {
	kind vault.EntryKind
	name string
	icon fyne.Resource
}

// kindStyles are the entry types in the order the form offers them.
var kindStyles = []kindStyle{
	{vault.KindLogin, "Login", iconKey},
	{vault.KindText, "Secret Text", iconLines},
	{vault.KindFile, "Secret File", iconFile},
}

// styleOf is the style of kind, which every entry in an open vault has.
func styleOf(kind vault.EntryKind) kindStyle {
	for _, k := range kindStyles {
		if k.kind == kind {
			return k
		}
	}
	return kindStyle{}
}

// KindTile is the icon of an entry's type on a small square. Selected, and on the details header, it is key.
type KindTile struct {
	widget.BaseWidget
	kind            vault.EntryKind
	large, selected bool
}

func NewKindTile(kind vault.EntryKind, large bool) *KindTile {
	k := &KindTile{kind: kind, large: large}
	k.ExtendBaseWidget(k)
	return k
}

func (k *KindTile) Set(kind vault.EntryKind, selected bool) {
	k.kind, k.selected = kind, selected
	k.Refresh()
}

func (k *KindTile) CreateRenderer() fyne.WidgetRenderer {
	r := &kindTileRenderer{k: k, bg: canvas.NewRectangle(tok.hover), icon: canvas.NewImageFromResource(nil)}
	r.bg.CornerRadius = radiusSM
	r.icon.FillMode = canvas.ImageFillContain
	r.Refresh()
	return r
}

type kindTileRenderer struct {
	k    *KindTile
	bg   *canvas.Rectangle
	icon *canvas.Image
}

func (r *kindTileRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.icon} }
func (r *kindTileRenderer) Destroy()                     {}

func (r *kindTileRenderer) MinSize() fyne.Size {
	if r.k.large {
		return fyne.NewSquareSize(controlH)
	}
	return fyne.NewSquareSize(monogramSize)
}

func (r *kindTileRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	side := size.Width * 0.55
	r.icon.Resize(fyne.NewSquareSize(side))
	r.icon.Move(fyne.NewPos((size.Width-side)/2, (size.Height-side)/2))
}

func (r *kindTileRenderer) Refresh() {
	fill, ink := color.Color(tok.hover), fyne.ThemeColorName(theme.ColorNameForeground)
	if r.k.large || r.k.selected {
		fill, ink = tok.key, colorOnKey
	}
	r.bg.FillColor = fill
	r.icon.Resource = nil
	if icon := styleOf(r.k.kind).icon; icon != nil {
		r.icon.Resource = theme.NewColoredResource(icon, ink)
	}
	r.bg.Refresh()
	r.icon.Refresh()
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

// EntryRow is one entry in the list (op-entry): the icon of its type, its title, and Copy for a
// secret that can be copied without opening the entry. The type is not written out: the
// accessible name says it (spec 003 FR-008).
type EntryRow struct {
	widget.BaseWidget
	tile  *KindTile
	title *Text
	copy  *Button
	name  string
	open  func()
}

func NewEntryRow() *EntryRow {
	r := &EntryRow{
		tile:  NewKindTile(vault.KindLogin, false),
		title: NewText(TextStrong, " ").Truncate(),
		copy:  NewIconButton(iconCopy, "Copy", nil),
	}
	r.ExtendBaseWidget(r)
	return r
}

// Set binds a recycled row to e: open shows its details, and copySecret nil means the row has no Copy.
func (r *EntryRow) Set(e vault.EntrySummary, selected bool, open, copySecret func()) {
	r.open = open
	r.name = e.Title + ", " + styleOf(e.Kind).name
	r.tile.Set(e.Kind, selected)
	r.title.SetText(e.Title)
	r.copy.OnTapped = copySecret
	r.copy.hovered, r.copy.focused = false, false
	label := "Copy password"
	if e.Kind == vault.KindText {
		label = "Copy secret text"
	}
	r.copy.said = label + " of " + e.Title
	r.copy.SetIcon(iconCopy, label)
	r.copy.Hidden = copySecret == nil
	r.Refresh()
}

// AccessibilityLabel is the row's title and type.
func (r *EntryRow) AccessibilityLabel() string { return r.name }

func (r *EntryRow) CreateRenderer() fyne.WidgetRenderer {
	line := container.New(row{gap: space3, grow: r.title}, r.tile, r.title, r.copy)
	return widget.NewSimpleRenderer(container.New(sized{height: rowH}, container.New(inset{0, space2, 0, space3}, line)))
}

// Modal is a dialog over a scrim (op-dialog). It swallows taps and hovers outside its panel.
type Modal struct {
	widget.BaseWidget
	win  fyne.Window
	body fyne.CanvasObject // the scrim and the panel in its place
}

func NewModal(win fyne.Window, content ...fyne.CanvasObject) *Modal {
	panel := dialogSurface.around(container.New(column{gap: space3}, content...))
	m := &Modal{win: win, body: container.NewStack(canvas.NewRectangle(tok.scrim),
		container.New(capped{width: dialogWidth + 2*space4, middle: true}, container.New(inset{space4, space4, space4, space4}, panel)))}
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
	return widget.NewSimpleRenderer(m.body)
}

// NewNotice is a modal with a message and one OK button, for what the user must read.
func NewNotice(win fyne.Window, title, message string) *Modal {
	ok := NewButton("OK", ButtonKey, nil)
	m := NewModal(win, NewText(TextDialogTitle, title).Wrap(), NewText(TextMuted, message).Wrap(), container.New(row{gap: space3}, ok))
	ok.OnTapped = m.Close
	return m
}
