package ui

import (
	"cmp"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Fyne draws the window itself, so a screen reader sees nothing in it. Sandi keeps a flat list of what is on
// screen, one Spoken per text, field and control, and hands it to the system (spec 003 FR-008).

// Spoken is one thing on screen as assistive tools are told about it. It never holds a secret.
type Spoken struct {
	Label  string
	Role   fyne.AccessibleRole
	Pos    fyne.Position
	Size   fyne.Size
	target fyne.CanvasObject
}

// speaker is a widget of the kit that has a name; an empty label leaves it out.
type speaker interface {
	speech() (label string, role fyne.AccessibleRole)
}

func (b *Button) speech() (string, fyne.AccessibleRole) {
	label := b.AccessibilityLabel()
	if b.Sub != "" {
		label += ". " + b.Sub
	}
	if b.said != "" {
		label = b.said
	}
	if b.Selected {
		label += ", selected"
	}
	if b.Disabled() {
		label += ", unavailable"
	}
	return label, fyne.AccessibleRoleButton
}

func (c *Chip) speech() (string, fyne.AccessibleRole) {
	return c.Text + onOff(c.On, ", on", ", off"), fyne.AccessibleRoleButton
}

func (a *Acknowledge) speech() (string, fyne.AccessibleRole) {
	return strings.TrimSuffix(a.Text, ".") + onOff(a.Checked, ", checked", ", not checked"), fyne.AccessibleRoleButton
}

func (t *Text) speech() (string, fyne.AccessibleRole) {
	if t.said != "" {
		return t.said, fyne.AccessibleRoleText
	}
	return t.String(), fyne.AccessibleRoleText
}

func (l *SecretLines) speech() (string, fyne.AccessibleRole) {
	return "Secret text, shown on screen", fyne.AccessibleRoleText
}

// A field says its name and whether it is filled, and its value only if that is no secret.
func (in *Input) speech() (string, fyne.AccessibleRole) {
	name := cmp.Or(in.label, in.entry.PlaceHolder)
	switch e := in.entry; {
	case e.Text == "":
		return name + ", edit field, empty", fyne.AccessibleRoleText
	case e.guarded:
		return name + ", edit field, filled, " + onOff(e.masked, "hidden", "shown on screen"), fyne.AccessibleRoleText
	case e.MultiLine:
		return name + ", edit field, filled", fyne.AccessibleRoleText
	default:
		return name + ", edit field, " + e.Text, fyne.AccessibleRoleText
	}
}

func (r *ItemRow) speech() (string, fyne.AccessibleRole) {
	return r.name, fyne.AccessibleRoleButton
}

func (a *App) announce(label string) {
	a.describe()
	a.spoken = append(a.spoken, Spoken{Label: label, Role: fyne.AccessibleRoleText})
	a.bridge.tell(a)
}

func onOff(on bool, yes, no string) string {
	if on {
		return yes
	}
	return no
}

// describe brings the list of what is on screen up to date. Behind a dialog nothing is listed.
func (a *App) describe() {
	c := a.Win.Canvas()
	root := c.Content()
	if dialogs := c.Overlays().List(); len(dialogs) > 0 {
		root = dialogs[len(dialogs)-1]
	}
	if root == nil {
		return
	}
	now := a.spokenIn(root, root.Position(), fyne.NewPos(0, 0), c.Size())
	a.spoken = now
	a.bridge.tell(a)
}

// Spoken is what assistive tools are told now, in reading order.
func (a *App) Spoken() []Spoken {
	a.describe()
	return a.spoken
}

// spokenIn lists o, which is at the absolute position at, and what it contains, as far as it shows in the
// view from pos of the given size.
func (a *App) spokenIn(o fyne.CanvasObject, at, pos fyne.Position, view fyne.Size) []Spoken {
	if o == nil || !o.Visible() {
		return nil
	}
	var out []Spoken
	if s, ok := o.(speaker); ok {
		mid := at.AddXY(o.Size().Width/2, o.Size().Height/2)
		label, role := s.speech()
		if label != "" && label != silent && mid.X >= pos.X && mid.Y >= pos.Y && mid.X <= pos.X+view.Width && mid.Y <= pos.Y+view.Height {
			out = append(out, Spoken{Label: label, Role: role, Pos: at, Size: o.Size(), target: o})
		}
	}
	var inside []fyne.CanvasObject
	switch v := o.(type) {
	case *fyne.Container:
		inside = v.Objects
	case *Page:
		inside, pos, view = []fyne.CanvasObject{v.scroll.Content}, at, v.Size()
	case *container.Scroll:
		inside, pos, view = []fyne.CanvasObject{v.Content}, at, v.Size()
	case *Modal:
		inside = []fyne.CanvasObject{v.body}
	case *Input:
		inside = []fyne.CanvasObject{v.trail}
	case *widget.List:
		// Rows are used again for other items. The driver finds a row inside the list only while it is in use.
		d := fyne.CurrentApp().Driver()
		within := func(o fyne.CanvasObject) fyne.Position {
			return d.AbsolutePositionForObject(o).Subtract(d.AbsolutePositionForObject(v))
		}
		rows := slices.DeleteFunc(slices.Clone(a.rows), func(r *ItemRow) bool {
			return d.CanvasForObject(r) == nil || within(r).X < 0
		})
		slices.SortFunc(rows, func(x, y *ItemRow) int { return cmp.Compare(within(x).Y, within(y).Y) })
		for _, r := range rows {
			row := a.spokenIn(r, at.Add(within(r)), at, v.Size())
			if len(row) > 0 && r.pick.Visible() {
				row = append(row, a.spokenIn(r.pick, d.AbsolutePositionForObject(r.pick), at, v.Size())...)
			}
			if len(row) > 0 && r.fold.Visible() {
				row = append(row, a.spokenIn(r.fold, d.AbsolutePositionForObject(r.fold), at, v.Size())...)
			}
			if len(row) > 0 && r.copy.Visible() {
				row = append(row, a.spokenIn(r.copy, at.Add(within(r.copy)), at, v.Size())...)
			}
			out = append(out, row...)
		}
	}
	for _, i := range inside {
		if i != nil {
			out = append(out, a.spokenIn(i, at.Add(i.Position()), pos, view)...)
		}
	}
	return out
}
