//go:build windows

package ui

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// bridge hands the list to Narrator through Fyne's own bridge, which reads named objects from the window's
// containers when the build has the tag accessibility. The objects lie invisibly over the real things.
type bridge struct {
	objects *fyne.Container
	told    []Spoken
}

func (b *bridge) layer() fyne.CanvasObject {
	b.objects, b.told = container.NewWithoutLayout(), nil
	return b.objects
}

// tell leaves an unchanged list alone, because a new one makes the window draw itself again.
func (b *bridge) tell(a *App) {
	if b.objects == nil || slices.Equal(b.told, a.spoken) {
		return
	}
	b.told = a.spoken
	b.objects.Objects = nil
	for _, s := range a.spoken {
		o := &spokenObject{said: s}
		o.ExtendBaseWidget(o)
		o.Move(s.Pos)
		o.Resize(s.Size)
		b.objects.Add(o)
	}
	b.objects.Refresh()
}

// spokenObject carries one Spoken to Fyne's bridge. It draws nothing and takes no taps.
type spokenObject struct {
	widget.BaseWidget
	said Spoken
}

func (o *spokenObject) AccessibilityLabel() string             { return o.said.Label }
func (o *spokenObject) AccessibilityRole() fyne.AccessibleRole { return o.said.Role }

func (o *spokenObject) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}
