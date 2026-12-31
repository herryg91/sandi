package ui

import (
	"fmt"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// ClipboardToast says what was copied and counts down to the clear: a ring that empties and
// "Password copied. Clears in 30 s". The ring turns warn for the last 5 seconds. Layer floats it
// at the bottom centre of a screen, above the buttons there.
type ClipboardToast struct {
	Layer *fyne.Container
	track *canvas.Arc
	left  *canvas.Arc
	count *canvas.Text
	label *Text
	what  string
	until time.Time
	total float64
}

func NewClipboardToast() *ClipboardToast {
	t := &ClipboardToast{
		track: canvas.NewArc(0, 360, 0.79, tok.line),
		left:  canvas.NewArc(0, 360, 0.79, tok.key),
		count: canvas.NewText("", tok.ink),
		label: NewText(TextSmall, " "),
	}
	t.left.CornerRadius = 1.5
	t.count.TextSize = 11
	t.count.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	t.count.Alignment = fyne.TextAlignCenter
	ring := container.New(sized{width: 32, height: 32},
		container.New(inset{1.5, 1.5, 1.5, 1.5}, t.track), container.New(inset{1.5, 1.5, 1.5, 1.5}, t.left), container.NewCenter(t.count))
	pill := toastSurface.around(container.New(row{gap: space3}, ring, t.label))
	t.Layer = container.New(toastPlace{}, pill)
	t.Layer.Hide()
	return t
}

func (t *ClipboardToast) Show(n safekeeping.ClipboardNotice) {
	t.what, t.until = n.What, n.ClearsAt
	t.label.said = n.What + " copied. The clipboard is cleared soon."
	t.total = math.Ceil(time.Until(n.ClearsAt).Seconds())
	t.Layer.Show()
	t.Tick()
}

// Tick runs every second: it counts down, then hides the toast once the clipboard is cleared.
func (t *ClipboardToast) Tick() {
	if t.until.IsZero() {
		return
	}
	left := math.Ceil(time.Until(t.until).Seconds())
	if left <= 0 {
		t.Hide()
		return
	}
	t.left.EndAngle = float32(360 * left / max(t.total, 1))
	t.left.FillColor = tok.key
	if left <= 5 {
		t.left.FillColor = tok.warn
	}
	t.count.Text = fmt.Sprintf("%d", int(left))
	t.label.SetText(fmt.Sprintf("%s copied. Clears in %d s", t.what, int(left)))
	t.left.Refresh()
	t.count.Refresh()
}

func (t *ClipboardToast) Hide() {
	t.until = time.Time{}
	t.Layer.Hide()
}

// toastLift clears the bottom bar of a page and Add item, which must stay in reach while the toast counts down.
const toastLift = 92

// toastPlace puts the toast at its own size, centred, above the bottom buttons.
type toastPlace struct{}

func (toastPlace) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (toastPlace) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		m := o.MinSize()
		o.Resize(m)
		o.Move(fyne.NewPos((size.Width-m.Width)/2, size.Height-toastLift-m.Height))
	}
}
