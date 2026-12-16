package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/onepass/internal/usecase/safekeeping"
)

// Main is the unlocked app: the top bar with the lock button, the SearchField, the EntryRow list and,
// on desktop, the detail pane beside it (design-system/project/screens.md).
func (a *App) Main() {
	a.wipe()
	a.Win.SetTitle("OnePass — " + a.name)
	a.shown = nil
	a.entries, _ = a.cases.Safekeeping.ListEntries(a.ctx, "")
	empty := NewText(TextMuted, "No entries yet")
	a.search = NewEntry("Search title, URL, username")
	a.list = widget.NewList(
		func() int { return len(a.entries) },
		func() fyne.CanvasObject { return NewEntryRow() },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			e := a.entries[i]
			o.(*EntryRow).Set(e, a.shown != nil && *a.shown == e.ID, func() {
				n, err := a.cases.Safekeeping.Copy(a.ctx, e.ID, safekeeping.CopyFieldPassword)
				if err == nil {
					a.toast.Show(n)
				}
			})
		},
	)
	a.list.HideSeparators = true
	a.list.OnSelected = func(i widget.ListItemID) {
		if i < len(a.entries) && (a.shown == nil || *a.shown != a.entries[i].ID) {
			a.Details(a.entries[i].ID)
		}
	}
	a.search.OnChanged = func(q string) {
		a.entries, _ = a.cases.Safekeeping.ListEntries(a.ctx, q)
		a.list.UnselectAll()
		a.list.Refresh()
		switch {
		case len(a.entries) > 0:
			empty.SetText("")
		case q == "":
			empty.SetText("No entries yet")
		default:
			empty.SetText("No matching entries")
		}
	}
	if len(a.entries) > 0 {
		empty.SetText("")
	}
	add := NewButton("Add entry", ButtonKey, func() { a.Form(nil) })
	entries := container.NewStack(a.list, container.New(column{}, container.New(inset{space3, space3, space3, space3}, empty)))
	side := container.New(column{gap: space3, grow: entries}, NewInput(a.search, NewIcon(iconSearch, colorInkMuted), nil), entries, add)
	if a.mobile {
		a.pane = nil
		a.show(tok.ground, container.New(column{gap: 14, grow: side}, a.topBar(), side))
	} else {
		a.pane = container.NewStack(container.New(inset{ringRoom, ringRoom, ringRoom, ringRoom}, NewText(TextMuted, "No entry selected.")))
		// The pane's scroll reaches into the card's padding by ringRoom, as showPane insets it.
		pane := cardSurface.around(container.New(inset{-ringRoom, -ringRoom, -ringRoom, -ringRoom}, a.pane))
		body := container.New(row{gap: space4, grow: pane, stretch: true}, container.New(sized{width: paneWidth}, side), pane)
		a.show(tok.ground, container.New(column{gap: 14, grow: body}, a.topBar(), body))
	}
	if a.discarded {
		a.discarded = false
		a.notify("Unsaved changes discarded", "The vault locked before your last change was saved, so that change was discarded.")
	}
}
