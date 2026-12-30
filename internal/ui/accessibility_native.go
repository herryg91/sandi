//go:build !windows

package ui

import (
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"

	"github.com/herryg91/sandi/internal/pkg/a11y"
)

// bridge hands the list to Orca, VoiceOver or TalkBack.
type bridge struct {
	tree   *a11y.Tree
	trying bool
	retry  time.Time
	last   uint64
	ids    map[Spoken]uint64
	title  string
	nodes  []a11y.Node
}

// layer is only for Windows.
func (*bridge) layer() fyne.CanvasObject { return container.NewWithoutLayout() }

// tell finds the screen reader first, then follows the focus closer than the one-second tick does.
func (b *bridge) tell(a *App) {
	if b.tree == nil {
		if !b.trying && time.Now().After(b.retry) {
			b.trying = true
			var window uintptr
			if w, ok := a.Win.(driver.NativeWindow); ok {
				w.RunNative(func(c any) {
					if m, ok := c.(driver.MacWindowContext); ok {
						window = m.NSWindow
					}
				})
			}
			// A press does what a click on the thing with this ID does, if it is still on screen.
			press := func(id uint64) {
				for s, i := range b.ids {
					if i != id {
						continue
					}
					switch t := s.target.(type) {
					case *EntryRow:
						t.open()
					case fyne.Tappable:
						t.Tapped(&fyne.PointEvent{})
					}
					a.describe()
					return
				}
			}
			go func() {
				tree, err := a11y.Join("Sandi", window, func(id uint64) { fyne.Do(func() { press(id) }) })
				fyne.Do(func() {
					b.trying, b.retry, b.tree = false, time.Now().Add(3*time.Second), tree
					if err != nil {
						return
					}
					a.describe()
					tree.Activate(true)
					if !a.mobile {
						life := fyne.CurrentApp().Lifecycle()
						life.SetOnEnteredForeground(func() { tree.Activate(true) })
						life.SetOnExitedForeground(func() { tree.Activate(false) })
					}
				})
				if err != nil {
					return
				}
				for range time.Tick(150 * time.Millisecond) {
					fyne.Do(a.describe)
				}
			}()
		}
		return
	}
	c := a.Win.Canvas()
	ids := make(map[Spoken]uint64, len(a.spoken))
	nodes := make([]a11y.Node, 0, len(a.spoken))
	for _, s := range a.spoken {
		// The same thing in another place is still the same thing.
		key := Spoken{Label: s.Label, Role: s.Role, target: s.target}
		id := b.ids[key]
		if id == 0 {
			b.last++
			id = b.last
		}
		ids[key] = id
		n := a11y.Node{ID: id, Name: s.Label}
		on := s.target
		switch in, field := on.(*Input); {
		case field && in.entry.guarded:
			on, n.Kind = in.entry, a11y.SecretField
		case field:
			on, n.Kind = in.entry, a11y.Field
		case s.Role == fyne.AccessibleRoleButton:
			n.Kind = a11y.Button
		}
		if f, ok := c.Focused().(fyne.CanvasObject); ok {
			n.Focused = f == on
		}
		x, y := c.PixelCoordinateForPosition(s.Pos)
		right, bottom := c.PixelCoordinateForPosition(s.Pos.AddXY(s.Size.Width, s.Size.Height))
		n.X, n.Y, n.W, n.H = int32(x), int32(y), int32(right-x), int32(bottom-y) // #nosec G115 -- pixels of one window
		nodes = append(nodes, n)
	}
	b.ids = ids
	title := a.Win.Title()
	if title == b.title && slices.Equal(nodes, b.nodes) {
		return
	}
	b.title, b.nodes = title, nodes
	b.tree.Show(title, nodes)
}
