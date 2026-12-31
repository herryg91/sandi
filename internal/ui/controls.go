package ui

import (
	"image/color"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ButtonStyle is a variant of the design system's Button (op-btn).
type ButtonStyle int

const (
	ButtonDefault ButtonStyle = iota // raised, line-strong border
	ButtonKey                        // the one key action of a screen, in key
	ButtonText                       // key-text label, no frame: Copy, Reveal, Settings
	ButtonDanger                     // a destructive confirmation
	ButtonChoice                     // op-choice: a two-line choice in the conflict dialog
	ButtonType                       // a credential type in the form: its icon over its name
	ButtonRow                        // one of a list: an icon, a name that is cut to fit, Sub and Tail at the end
	ButtonTitle                      // a page's title that leads to another page, with Tail after it
)

// Button is the design system's Button. It shows the hand cursor, a hover colour, and the focus
// ring when reached with Tab. Fyne's own Button has no border and keeps the arrow cursor.
type Button struct {
	widget.DisableableWidget
	Text     string
	Sub      string        // the second line of a ButtonChoice, or the end of a ButtonRow
	Tail     fyne.Resource // the last icon of a ButtonRow or ButtonTitle
	Icon     fyne.Resource // drawn before the text, in the text's colour; alone, a square icon button
	Style    ButtonStyle
	OnTapped func()
	// Label names an icon button for assistive tools and shows beside it on hover and focus.
	Label string
	// Selected marks the chosen one of a group, such as the credential type.
	Selected bool

	said             string // what assistive tools are told in place of a text that keeps changing
	hovered, focused bool
}

// NewIconButton is a square button with only an icon; label says what it does.
func NewIconButton(icon fyne.Resource, label string, tapped func()) *Button {
	b := NewButton("", ButtonText, tapped)
	b.Icon, b.Label = icon, label
	b.Refresh()
	return b
}

// SetIcon changes what an icon button shows and does, such as Show to Hide.
func (b *Button) SetIcon(icon fyne.Resource, label string) {
	b.Icon, b.Label = icon, label
	b.Refresh()
}

// AccessibilityLabel is the button's name. A Button is not a fyne.Accessible: describe lists it.
func (b *Button) AccessibilityLabel() string {
	if b.Label != "" {
		return b.Label
	}
	return b.Text
}

func NewButton(text string, style ButtonStyle, tapped func()) *Button {
	b := &Button{Text: text, Style: style, OnTapped: tapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *Button) SetText(s string) {
	b.Text = s
	b.Refresh()
}

func (b *Button) Tapped(*fyne.PointEvent) {
	if b.Disabled() || b.OnTapped == nil {
		return
	}
	b.OnTapped()
}

func (b *Button) Cursor() desktop.Cursor {
	if b.Disabled() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (b *Button) MouseIn(*desktop.MouseEvent) {
	b.hovered = true
	b.Refresh()
}

func (b *Button) MouseMoved(*desktop.MouseEvent) {}

func (b *Button) MouseOut() {
	b.hovered = false
	b.Refresh()
}

func (b *Button) FocusGained() {
	b.focused = true
	b.Refresh()
}

func (b *Button) FocusLost() {
	b.focused = false
	b.Refresh()
}

func (b *Button) TypedRune(rune) {}

func (b *Button) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeySpace || e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		b.Tapped(nil)
	}
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	r := &buttonRenderer{
		b:     b,
		bg:    canvas.NewRectangle(color.Transparent),
		ring:  canvas.NewRectangle(color.Transparent),
		icon:  canvas.NewImageFromResource(nil),
		label: canvas.NewText("", tok.ink),
		sub:   canvas.NewText("", tok.inkMuted),
		hint:  canvas.NewText("", tok.ink),
		tip:   canvas.NewRectangle(tok.raised),
		tail:  canvas.NewImageFromResource(nil),
	}
	r.tail.FillMode = canvas.ImageFillContain
	r.hint.TextSize = 12
	r.hint.Alignment = fyne.TextAlignCenter
	r.tip.StrokeColor, r.tip.StrokeWidth, r.tip.CornerRadius = tok.lineStrong, 1, radiusSM
	r.bg.StrokeWidth = 1
	r.ring.StrokeWidth = 2
	r.ring.StrokeColor = tok.focus
	r.icon.FillMode = canvas.ImageFillContain
	r.label.TextSize = 15
	r.label.TextStyle.Bold = true
	r.sub.TextSize = 13
	r.Refresh()
	return r
}

type buttonRenderer struct {
	b              *Button
	bg, ring       *canvas.Rectangle
	icon           *canvas.Image
	label, sub     *canvas.Text
	hint           *canvas.Text
	tip            *canvas.Rectangle
	tail           *canvas.Image
	labelW, subW   float32
	iconW, padding float32
}

func (r *buttonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.ring, r.bg, r.icon, r.label, r.sub, r.tail, r.tip, r.hint}
}

func (r *buttonRenderer) Destroy() {}

func (r *buttonRenderer) MinSize() fyne.Size {
	if r.b.Style == ButtonChoice {
		return fyne.NewSize(2*space4+min(max(r.labelW, r.subW), cutWidth), 2*space3+22+2+18)
	}
	if r.b.Style == ButtonRow || r.b.Style == ButtonTitle {
		start, end := r.sides()
		height := controlH
		if r.b.Style == ButtonTitle && !fyne.CurrentDevice().IsMobile() {
			height = 28
		}
		return fyne.NewSize(start+min(r.labelW, cutWidth)+end, height)
	}
	if r.b.Style == ButtonType {
		return fyne.NewSize(2*space2+r.labelW, 64)
	}
	w := 2*r.padding + r.iconW + r.labelW
	if r.iconW > 0 && r.labelW > 0 {
		w += space2
	}
	return fyne.NewSize(max(w, controlH), controlH)
}

func (r *buttonRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.ring.Move(fyne.NewPos(-4, -4))
	r.ring.Resize(size.AddWidthHeight(8, 8))
	if r.b.Style == ButtonChoice {
		r.cut(size.Width - 2*space4)
		r.label.Move(fyne.NewPos(space4, space3))
		r.label.Resize(fyne.NewSize(size.Width-2*space4, 22))
		r.sub.Move(fyne.NewPos(space4, space3+22+2))
		r.sub.Resize(fyne.NewSize(size.Width-2*space4, 18))
		return
	}
	if r.b.Style == ButtonRow || r.b.Style == ButtonTitle {
		start, end := r.sides()
		shown := r.cut(size.Width - start - end)
		r.icon.Move(fyne.NewPos(space3, (size.Height-16)/2))
		r.icon.Resize(fyne.NewSquareSize(16))
		r.label.Move(fyne.NewPos(start, 0))
		r.label.Resize(fyne.NewSize(shown, size.Height))
		r.sub.Move(fyne.NewPos(size.Width-end+space2, 0))
		r.sub.Resize(fyne.NewSize(r.subW, size.Height))
		tail := size.Width - space3 - 16
		if r.b.Style == ButtonTitle {
			tail = start + shown + space1
		}
		r.tail.Move(fyne.NewPos(tail, (size.Height-16)/2))
		r.tail.Resize(fyne.NewSquareSize(16))
		return
	}
	if r.b.Style == ButtonType {
		r.icon.Move(fyne.NewPos((size.Width-20)/2, space3))
		r.icon.Resize(fyne.NewSquareSize(20))
		r.label.Move(fyne.NewPos((size.Width-r.labelW)/2, 36))
		r.label.Resize(fyne.NewSize(r.labelW, 18))
		return
	}
	// The hint sits left of the button, over what comes before it, so nothing after it hides it.
	hint := fyne.NewSize(fyne.MeasureText(r.hint.Text, r.hint.TextSize, r.hint.TextStyle).Width+2*space2, 24)
	at := fyne.NewPos(-hint.Width-space1, (size.Height-hint.Height)/2)
	r.tip.Move(at)
	r.tip.Resize(hint)
	r.hint.Move(at)
	r.hint.Resize(hint)
	content := r.iconW + r.labelW
	if r.iconW > 0 && r.labelW > 0 {
		content += space2
	}
	x := (size.Width - content) / 2
	r.icon.Move(fyne.NewPos(x, (size.Height-16)/2))
	r.icon.Resize(fyne.NewSquareSize(16))
	if r.iconW > 0 {
		x += r.iconW + space2
	}
	r.label.Move(fyne.NewPos(x, 0))
	r.label.Resize(fyne.NewSize(r.labelW, size.Height))
}

// cutWidth is the least a name that can be cut asks for, so a long one does not widen its dialog or pane.
const cutWidth = 80

// sides is the room before and after the name of a ButtonRow or ButtonTitle.
func (r *buttonRenderer) sides() (start, end float32) {
	if r.b.Style == ButtonTitle {
		return 0, 16 + space1
	}
	start, end = space3, space3
	if r.b.Icon != nil {
		start += 16 + space3
	}
	if r.b.Sub != "" {
		end += r.subW + space2
	}
	if r.b.Tail != nil {
		end += 16 + space2
	}
	return start, end
}

// cut ends a name wider than width with an ellipsis and returns the width it has then.
func (r *buttonRenderer) cut(width float32) float32 {
	text, shown := r.b.Text, r.labelW
	if width > 0 && shown > width {
		letters := []rune(text)
		n := sort.Search(len(letters), func(n int) bool {
			return fyne.MeasureText(string(letters[:n+1])+"…", r.label.TextSize, r.label.TextStyle).Width > width
		})
		text = strings.TrimRight(string(letters[:n]), " ") + "…"
		shown = fyne.MeasureText(text, r.label.TextSize, r.label.TextStyle).Width
	}
	if r.label.Text != text {
		r.label.Text = text
		r.label.Refresh()
	}
	return shown
}

func (r *buttonRenderer) Refresh() {
	b := r.b
	var fill, stroke, fg color.Color
	fgName := fyne.ThemeColorName(theme.ColorNameForeground)
	r.padding = space5
	switch b.Style {
	case ButtonKey:
		fill, stroke, fg, fgName = tok.key, tok.key, tok.onKey, colorOnKey
		if b.hovered {
			fill, stroke = tok.keyText, tok.keyText
		}
	case ButtonDanger:
		fill, stroke, fg, fgName = tok.danger, tok.danger, tok.onDanger, colorOnDanger
	case ButtonText:
		fill, stroke, fg, fgName = color.Transparent, color.Transparent, tok.keyText, colorKeyText
		r.padding = space2
		if b.hovered {
			fill = tok.hover
		}
	case ButtonTitle:
		fill, stroke, fg = color.Transparent, color.Transparent, tok.ink
		if b.hovered {
			fg, fgName = tok.keyText, colorKeyText
		}
	case ButtonRow:
		fill, stroke, fg = tok.ground, tok.line, tok.ink
		if b.hovered {
			fill = tok.hover
		}
	case ButtonChoice:
		fill, stroke, fg = tok.ground, tok.lineStrong, tok.ink
		if b.hovered {
			fill = tok.hover
		}
	default:
		fill, stroke, fg = tok.raised, tok.lineStrong, tok.ink
		if b.hovered {
			fill = tok.hover
		}
	}
	if b.Selected {
		fill, stroke, fg, fgName = tok.keySoft, tok.key, tok.keyText, colorKeyText
	}
	if b.Disabled() {
		fill, stroke, fg, fgName = tok.raised, tok.line, tok.inkFaint, colorInkFaint
		if b.Style == ButtonText {
			fill, stroke = color.Transparent, color.Transparent
		}
	}
	r.bg.FillColor, r.bg.StrokeColor = fill, stroke
	r.bg.CornerRadius = radiusMD
	r.ring.CornerRadius = radiusMD + 4
	r.ring.Hidden = !b.focused
	r.hint.Text = b.Label
	r.hint.Hidden = b.Label == "" || !b.focused && !b.hovered
	r.tip.Hidden = r.hint.Hidden
	r.label.Text, r.label.Color = b.Text, fg
	r.label.TextSize = 15
	if b.Style == ButtonType {
		r.label.TextSize = 13
	}
	if b.Style == ButtonTitle {
		r.label.TextSize = textStyles[TextHeading].size
	}
	r.labelW = 0
	if b.Text != "" {
		r.labelW = fyne.MeasureText(b.Text, r.label.TextSize, r.label.TextStyle).Width
	}
	r.sub.Text = b.Sub
	r.sub.Hidden = b.Style != ButtonChoice && b.Style != ButtonRow
	r.tail.Hidden = b.Tail == nil
	if b.Tail != nil {
		r.tail.Resource = theme.NewColoredResource(b.Tail, fgName)
	}
	r.subW = fyne.MeasureText(b.Sub, r.sub.TextSize, r.sub.TextStyle).Width
	r.iconW = 0
	r.icon.Hidden = b.Icon == nil
	if b.Icon != nil {
		r.icon.Resource = theme.NewColoredResource(b.Icon, fgName)
		r.iconW = 16
		if b.Text == "" {
			r.padding = (controlH - 16) / 2
		}
	}
	r.Layout(b.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

// Chip is a pill that toggles, such as a character type in the generator (op-chip).
type Chip struct {
	widget.BaseWidget
	Text      string
	On        bool
	OnChanged func(on bool)

	hovered, focused bool
}

func NewChip(text string, on bool, changed func(bool)) *Chip {
	c := &Chip{Text: text, On: on, OnChanged: changed}
	c.ExtendBaseWidget(c)
	return c
}

// SetOn turns the chip on or off and tells OnChanged, as a tap does.
func (c *Chip) SetOn(on bool) {
	if c.On == on {
		return
	}
	c.On = on
	c.Refresh()
	if c.OnChanged != nil {
		c.OnChanged(on)
	}
}

func (c *Chip) Tapped(*fyne.PointEvent) { c.SetOn(!c.On) }

func (c *Chip) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (c *Chip) MouseIn(*desktop.MouseEvent) {
	c.hovered = true
	c.Refresh()
}

func (c *Chip) MouseMoved(*desktop.MouseEvent) {}

func (c *Chip) MouseOut() {
	c.hovered = false
	c.Refresh()
}

func (c *Chip) FocusGained() {
	c.focused = true
	c.Refresh()
}

func (c *Chip) FocusLost() {
	c.focused = false
	c.Refresh()
}

func (c *Chip) TypedRune(r rune) {
	if r == ' ' {
		c.SetOn(!c.On)
	}
}

func (c *Chip) TypedKey(*fyne.KeyEvent) {}

func (c *Chip) CreateRenderer() fyne.WidgetRenderer {
	r := &chipRenderer{c: c, bg: canvas.NewRectangle(color.Transparent), ring: canvas.NewRectangle(color.Transparent), label: canvas.NewText(c.Text, tok.inkMuted)}
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = 18
	r.ring.StrokeWidth = 2
	r.ring.StrokeColor = tok.focus
	r.ring.CornerRadius = 22
	r.label.TextSize = 13
	r.Refresh()
	return r
}

type chipRenderer struct {
	c         *Chip
	bg, ring  *canvas.Rectangle
	label     *canvas.Text
	textWidth float32
}

func (r *chipRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.ring, r.bg, r.label}
}

func (r *chipRenderer) Destroy() {}

func (r *chipRenderer) MinSize() fyne.Size {
	return fyne.NewSize(2*space4+r.textWidth, 36)
}

func (r *chipRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.ring.Move(fyne.NewPos(-4, -4))
	r.ring.Resize(size.AddWidthHeight(8, 8))
	r.label.Move(fyne.NewPos(space4, 0))
	r.label.Resize(fyne.NewSize(r.textWidth, size.Height))
}

func (r *chipRenderer) Refresh() {
	r.label.Text = r.c.Text
	r.textWidth = fyne.MeasureText(r.c.Text, r.label.TextSize, r.label.TextStyle).Width
	r.bg.FillColor, r.bg.StrokeColor, r.label.Color = color.Transparent, tok.lineStrong, tok.inkMuted
	if r.c.hovered {
		r.bg.FillColor = tok.hover
	}
	if r.c.On {
		r.bg.FillColor, r.bg.StrokeColor, r.label.Color = tok.keySoft, tok.key, tok.keyText
	}
	r.ring.Hidden = !r.c.focused
	r.Layout(r.c.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

// Acknowledge is the tick box the user must check before a vault exists (op-check): a box
// around the whole sentence, which is all one target.
type Acknowledge struct {
	widget.BaseWidget
	Text      string // the whole sentence, plain
	Checked   bool
	OnChanged func(checked bool)

	sentence *Text
	focused  bool
}

// NewAcknowledge makes the sentence before + strong (in bold) + after.
func NewAcknowledge(before, strong, after string, changed func(bool)) *Acknowledge {
	a := &Acknowledge{
		Text:      before + strong + after,
		OnChanged: changed,
		sentence:  NewText(TextSmall, before, Span{Text: strong, Style: TextSmallStrong}, Span{Text: after, Style: TextSmall}).Wrap(),
	}
	a.ExtendBaseWidget(a)
	return a
}

func (a *Acknowledge) SetChecked(on bool) {
	if a.Checked == on {
		return
	}
	a.Checked = on
	a.Refresh()
	if a.OnChanged != nil {
		a.OnChanged(on)
	}
}

func (a *Acknowledge) Tapped(*fyne.PointEvent) { a.SetChecked(!a.Checked) }

func (a *Acknowledge) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (a *Acknowledge) FocusGained() {
	a.focused = true
	a.Refresh()
}

func (a *Acknowledge) FocusLost() {
	a.focused = false
	a.Refresh()
}

func (a *Acknowledge) TypedRune(r rune) {
	if r == ' ' {
		a.SetChecked(!a.Checked)
	}
}

func (a *Acknowledge) TypedKey(*fyne.KeyEvent) {}

func (a *Acknowledge) CreateRenderer() fyne.WidgetRenderer {
	r := &ackRenderer{
		a:    a,
		bg:   canvas.NewRectangle(tok.sunken),
		box:  canvas.NewRectangle(color.Transparent),
		ring: canvas.NewRectangle(color.Transparent),
		tick: canvas.NewImageFromResource(theme.NewColoredResource(theme.ConfirmIcon(), colorOnKey)),
	}
	r.bg.StrokeWidth, r.bg.CornerRadius = 1, radiusMD
	r.box.StrokeWidth, r.box.CornerRadius = 1.5, 4
	r.ring.StrokeWidth, r.ring.StrokeColor, r.ring.CornerRadius = 2, tok.focus, 7
	r.tick.FillMode = canvas.ImageFillContain
	r.Refresh()
	return r
}

type ackRenderer struct {
	a             *Acknowledge
	bg, box, ring *canvas.Rectangle
	tick          *canvas.Image
}

func (r *ackRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.ring, r.box, r.tick, r.a.sentence}
}

func (r *ackRenderer) Destroy() {}

// The sentence starts after the 20 px box and a 12 px gap, inside 12/16 px padding.
const ackTextX = space4 + 20 + space3

func (r *ackRenderer) MinSize() fyne.Size {
	m := r.a.sentence.MinSize()
	return fyne.NewSize(ackTextX+space4+m.Width, 2*space3+max(20, m.Height))
}

func (r *ackRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.box.Move(fyne.NewPos(space4, space3))
	r.box.Resize(fyne.NewSquareSize(20))
	r.ring.Move(fyne.NewPos(space4-4, space3-4))
	r.ring.Resize(fyne.NewSquareSize(28))
	r.tick.Move(fyne.NewPos(space4+2, space3+2))
	r.tick.Resize(fyne.NewSquareSize(16))
	r.a.sentence.Move(fyne.NewPos(ackTextX, space3))
	r.a.sentence.Resize(fyne.NewSize(size.Width-ackTextX-space4, size.Height-2*space3))
}

func (r *ackRenderer) Refresh() {
	r.bg.StrokeColor = tok.lineStrong
	r.box.FillColor, r.box.StrokeColor = color.Transparent, tok.lineStrong
	r.tick.Hidden = !r.a.Checked
	if r.a.Checked {
		r.bg.StrokeColor = tok.key
		r.box.FillColor, r.box.StrokeColor = tok.key, tok.key
	}
	r.ring.Hidden = !r.a.focused
	r.Layout(r.a.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}
