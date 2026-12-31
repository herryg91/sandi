package ui

import (
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// TextStyle is one of the type styles in design-system/project/tokens.css, with its colour.
type TextStyle int

const (
	TextBody          TextStyle = iota // body: 15/22, ink
	TextStrong                         // body-strong: 15/22, 600
	TextDisplay                        // display: 34/38, 700
	TextTitle                          // title: 22/28, 600
	TextDialogTitle                    // a dialog's h3: 20/26, 600
	TextHeading                        // heading: 17/24, 600
	TextLabel                          // label: 13/18, ink-muted
	TextSmall                          // 14/20, ink: dialog text, the acknowledge box, the toast
	TextSmallStrong                    // 14/20, 600
	TextMuted                          // 14/20, ink-muted
	TextCaption                        // caption: 12/16, ink-muted
	TextCaptionStrong                  // caption, 600, key-text: the strength level
	TextKeyCaption                     // caption in key-text: a confirmation
	TextError                          // 12/16, danger
	TextMeta                           // meta-mono: 12/16, ink-muted
	TextPath                           // mono 13/18, ink: a file path
	TextMono                           // mono 14/20, ink: a URL
	TextName                           // mono 13/18, 500, ink-muted: the open vault's name
	TextSecret                         // secret: mono 16/24, 500
	TextSecretLarge                    // secret-large: mono 22/30, 500
	TextMask                           // secret-mask: mono 16/24, 500, ink-muted
)

// textStyle is a type style: font size, line height, colour and face.
type textStyle struct {
	size, line float32
	color      fyne.ThemeColorName
	face       fyne.TextStyle
}

var (
	faceBold     = fyne.TextStyle{Bold: true}
	faceMono     = fyne.TextStyle{Monospace: true}
	faceMonoBold = fyne.TextStyle{Monospace: true, Bold: true}
)

var textStyles = map[TextStyle]textStyle{
	TextBody:          {15, 22, theme.ColorNameForeground, fyne.TextStyle{}},
	TextStrong:        {15, 22, theme.ColorNameForeground, faceBold},
	TextDisplay:       {34, 38, theme.ColorNameForeground, faceBold},
	TextTitle:         {22, 28, theme.ColorNameForeground, faceBold},
	TextDialogTitle:   {20, 26, theme.ColorNameForeground, faceBold},
	TextHeading:       {17, 24, theme.ColorNameForeground, faceBold},
	TextLabel:         {13, 18, colorInkMuted, fyne.TextStyle{}},
	TextSmall:         {14, 20, theme.ColorNameForeground, fyne.TextStyle{}},
	TextSmallStrong:   {14, 20, theme.ColorNameForeground, faceBold},
	TextMuted:         {14, 20, colorInkMuted, fyne.TextStyle{}},
	TextCaption:       {12, 16, colorInkMuted, fyne.TextStyle{}},
	TextCaptionStrong: {12, 16, colorKeyText, faceBold},
	TextKeyCaption:    {12, 16, colorKeyText, fyne.TextStyle{}},
	TextError:         {12, 16, colorDanger, fyne.TextStyle{}},
	TextMeta:          {12, 16, colorInkMuted, faceMono},
	TextPath:          {13, 18, theme.ColorNameForeground, faceMono},
	TextMono:          {14, 20, theme.ColorNameForeground, faceMono},
	TextName:          {13, 18, colorInkMuted, faceMonoBold},
	TextSecret:        {16, 24, theme.ColorNameForeground, faceMonoBold},
	TextSecretLarge:   {22, 30, theme.ColorNameForeground, faceMonoBold},
	TextMask:          {16, 24, colorInkMuted, faceMonoBold},
}

// Span is a run of text in one style; Color, if set, overrides the style's colour.
type Span struct {
	Text  string
	Style TextStyle
	Color fyne.ThemeColorName
}

// textFlow is how a Text fits its width.
type textFlow int

const (
	flowLine     textFlow = iota // one line, as wide as the text
	flowWrap                     // wrap at spaces
	flowBreak                    // wrap anywhere: a password has no spaces
	flowTruncate                 // one line, ended with an ellipsis when it does not fit
)

// Text is a line or paragraph in the type styles. It draws its own canvas texts, each line as
// tall as its style's line height, so text sits exactly where the layout puts it, as in the
// mock-ups. It uses no theme override: Fyne keys its font cache by override scope, so an override
// per Text parsed the fonts again for every Text on screen. An empty Text has no size, so a
// message line takes no space until there is a message.
type Text struct {
	widget.BaseWidget
	spans  []Span
	flow   textFlow
	center bool
	lines  int
	said   string // what assistive tools are told in place of a secret, or of a text that keeps changing
}

// silent is what is said of a text that would only repeat something else.
const silent = " "

// NewText makes a Text of s in style, followed by any more spans in the same paragraph.
func NewText(style TextStyle, s string, more ...Span) *Text {
	t := &Text{spans: append([]Span{{Text: s, Style: style}}, more...)}
	t.ExtendBaseWidget(t)
	return t
}

// Wrap makes the text wrap at word boundaries.
func (t *Text) Wrap() *Text {
	t.flow = flowWrap
	return t
}

// Truncate ends a line that does not fit with an ellipsis.
func (t *Text) Truncate() *Text {
	t.flow = flowTruncate
	return t
}

// Center centres every line.
func (t *Text) Center() *Text {
	t.center = true
	return t
}

// SetText replaces the text with s in the Text's first style; empty takes no space.
func (t *Text) SetText(s string) {
	t.spans = []Span{{Text: s, Style: t.spans[0].Style}}
	t.Refresh()
}

// SetSpans replaces the text with spans, as a password is redrawn on Reveal.
func (t *Text) SetSpans(spans ...Span) {
	if len(spans) == 0 {
		spans = []Span{{Style: t.spans[0].Style}}
	}
	t.spans = spans
	t.Refresh()
}

// String is the plain text, as a test reads it.
func (t *Text) String() string {
	var b strings.Builder
	for _, s := range t.spans {
		b.WriteString(s.Text)
	}
	return b.String()
}

func (t *Text) MinSize() fyne.Size {
	if t.String() == "" {
		return fyne.Size{}
	}
	return t.BaseWidget.MinSize()
}

func (t *Text) CreateRenderer() fyne.WidgetRenderer {
	return &textRenderer{t: t}
}

// run is a piece of one line in one style, starting at x.
type run struct {
	text  string
	style textStyle
	color fyne.ThemeColorName
	x, w  float32
}

// textLine is one line of runs and its height: the tallest line height on it.
type textLine struct {
	runs []run
	h    float32
}

type textRenderer struct {
	t    *Text
	objs []fyne.CanvasObject
}

func (r *textRenderer) Destroy()                     {}
func (r *textRenderer) Objects() []fyne.CanvasObject { return r.objs }

// flow breaks the spans into lines no wider than width (0: no limit) and also returns the widest
// unbreakable piece, which a wrapping Text cannot be narrower than.
func (r *textRenderer) flow(width float32) ([]textLine, float32) {
	t := r.t
	wraps := (t.flow == flowWrap || t.flow == flowBreak) && width > 0
	lines := []textLine{{}}
	widest := float32(0)
	x := float32(0)
	for _, s := range t.spans {
		st := textStyles[s.Style]
		c := st.color
		if s.Color != "" {
			c = s.Color
		}
		for i, part := range strings.Split(s.Text, "\n") {
			if i > 0 {
				lines = append(lines, textLine{})
				x = 0
			}
			cur := &lines[len(lines)-1]
			cur.h = max(cur.h, st.line)
			var tokens []string
			switch t.flow {
			case flowWrap:
				tokens = splitWords(part)
				if width > 0 {
					tokens = breakLong(tokens, width, st)
				}
			case flowBreak:
				tokens = strings.Split(part, "")
			default:
				tokens = []string{part}
			}
			for _, tok := range tokens {
				if tok == "" {
					continue
				}
				w := fyne.MeasureText(tok, st.size, st.face).Width
				if tok != " " {
					widest = max(widest, w)
				}
				if wraps && x > 0 && x+w > width {
					lines = append(lines, textLine{h: st.line})
					cur = &lines[len(lines)-1]
					x = 0
					if tok == " " {
						continue // a line does not start with the space it broke at
					}
				}
				if n := len(cur.runs); n > 0 && cur.runs[n-1].style == st && cur.runs[n-1].color == c {
					cur.runs[n-1].text += tok
					cur.runs[n-1].w += w
				} else {
					cur.runs = append(cur.runs, run{text: tok, style: st, color: c, x: x, w: w})
				}
				x += w
			}
		}
	}
	if t.flow == flowTruncate && width > 0 && x > width {
		lines[0].runs = truncate(lines[0].runs, width)
	}
	if t.lines > 0 && len(lines) > t.lines {
		lines = lines[:t.lines]
		last := &lines[len(lines)-1]
		st := textStyles[t.spans[0].Style]
		if n := len(last.runs); n == 0 {
			last.runs = []run{{text: "…", style: st, color: st.color, w: fyne.MeasureText("…", st.size, st.face).Width}}
		} else {
			end := &last.runs[n-1]
			end.text = strings.TrimRight(end.text, " ") + "…"
			end.w = fyne.MeasureText(end.text, end.style.size, end.style.face).Width
			if width > 0 && end.x+end.w > width {
				last.runs = truncate(last.runs, width)
			}
		}
	}
	return lines, widest
}

// truncate cuts a line to width, ending it with an ellipsis in the style where it is cut.
func truncate(runs []run, width float32) []run {
	var out []run
	for _, rn := range runs {
		ell := fyne.MeasureText("…", rn.style.size, rn.style.face).Width
		if rn.x+rn.w+ell <= width {
			out = append(out, rn)
			continue
		}
		cut := []rune(rn.text)
		for len(cut) > 0 && rn.x+fyne.MeasureText(string(cut), rn.style.size, rn.style.face).Width+ell > width {
			cut = cut[:len(cut)-1]
		}
		rn.text = strings.TrimRight(string(cut), " ") + "…"
		rn.w = fyne.MeasureText(rn.text, rn.style.size, rn.style.face).Width
		return append(out, rn)
	}
	return out
}

// splitWords splits text into words and the single spaces between them, keeping both.
func splitWords(s string) []string {
	var out []string
	start := 0
	for i, c := range s {
		if c == ' ' {
			out = append(out, s[start:i], " ")
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// breakLong splits each word wider than width, so a long path, URL or address wraps inside its
// box instead of running past it. A word breaks after a path separator or a hyphen; a piece that
// is still too wide breaks between characters. Words that fit are left whole.
func breakLong(tokens []string, width float32, st textStyle) []string {
	fits := func(s string) bool { return fyne.MeasureText(s, st.size, st.face).Width <= width }
	var out []string
	for _, tok := range tokens {
		if tok == " " || fits(tok) {
			out = append(out, tok)
			continue
		}
		start := 0
		for i, c := range tok {
			if c == '/' || c == '\\' || c == '-' {
				out = appendPiece(out, tok[start:i+1], fits)
				start = i + 1
			}
		}
		out = appendPiece(out, tok[start:], fits)
	}
	return out
}

// appendPiece adds piece whole if it fits, else one character at a time.
func appendPiece(out []string, piece string, fits func(string) bool) []string {
	if piece == "" {
		return out
	}
	if fits(piece) {
		return append(out, piece)
	}
	for _, c := range piece {
		out = append(out, string(c))
	}
	return out
}

func (r *textRenderer) MinSize() fyne.Size {
	t := r.t
	width := float32(0)
	if t.flow == flowWrap || t.flow == flowBreak {
		width = t.Size().Width
	}
	lines, widest := r.flow(width)
	var w, h float32
	for _, l := range lines {
		if n := len(l.runs); n > 0 {
			w = max(w, l.runs[n-1].x+l.runs[n-1].w)
		}
		h += l.h
	}
	switch t.flow {
	case flowWrap, flowBreak:
		// As narrow as its widest word, and as tall as it wraps to at its current width.
		w = min(widest, 120)
	case flowTruncate:
		st := textStyles[t.spans[0].Style]
		w = min(w, fyne.MeasureText("…", st.size, st.face).Width)
	}
	return fyne.NewSize(w, h)
}

func (r *textRenderer) Layout(size fyne.Size) {
	limit := size.Width
	if r.t.flow == flowLine {
		limit = 0
	}
	lines, _ := r.flow(limit)
	r.objs = r.objs[:0]
	y := float32(0)
	for _, l := range lines {
		dx := float32(0)
		if n := len(l.runs); r.t.center && n > 0 {
			dx = (size.Width - l.runs[n-1].x - l.runs[n-1].w) / 2
		}
		for _, rn := range l.runs {
			c := canvas.NewText(rn.text, Theme{}.Color(rn.color, theme.VariantDark))
			c.TextSize, c.TextStyle = rn.style.size, rn.style.face
			c.Move(fyne.NewPos(dx+rn.x, y))
			c.Resize(fyne.NewSize(rn.w, l.h))
			r.objs = append(r.objs, c)
		}
		y += l.h
	}
}

func (r *textRenderer) Refresh() {
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}

// maskDots is secret-mask: always 12 dots, so the screen never shows a password's length.
const maskDots = "••••••••••••"

// NewSecretText draws a secret in mono with a colour per character class, so 0/O and 1/l are not
// confused; nil draws the mask. The caller zeroes secret; the spans hold string copies (S2, S4).
func NewSecretText(secret []byte, large bool) *Text {
	if secret == nil {
		t := NewText(TextMask, maskDots)
		t.said = "Hidden"
		return t
	}
	style := TextSecret
	if large {
		style = TextSecretLarge
	}
	var spans []Span
	for _, c := range string(secret) {
		name := fyne.ThemeColorName(theme.ColorNameForeground)
		switch {
		case unicode.IsDigit(c):
			name = colorCharDigit
		case !unicode.IsLetter(c):
			name = colorCharSymbol
		}
		if n := len(spans); n > 0 && spans[n-1].Color == name {
			spans[n-1].Text += string(c)
			continue
		}
		spans = append(spans, Span{Text: string(c), Style: style, Color: name})
	}
	t := &Text{spans: spans, flow: flowBreak, said: "Shown on screen"}
	t.ExtendBaseWidget(t)
	return t
}
