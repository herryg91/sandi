package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// itemListRow is an item, or one of its credentials when the item is open.
type itemListRow struct {
	item       vault.ItemSummary
	credential *vault.CredentialSummary
}

// Main is the list of items, with the pane beside it on desktop.
func (a *App) Main() {
	a.wipe()
	a.Win.SetTitle("Sandi — " + a.name)
	a.shown, a.shownCredential, a.selection = nil, nil, nil
	if a.expanded == nil {
		a.expanded = make(map[vault.ID]bool)
	}
	a.search = NewEntry("Search title, URL, username or credential")
	a.search.onBack = a.goBack
	a.search.OnChanged = func(string) { a.reload() }
	a.empty = NewText(TextMuted, "")
	a.rows = nil
	a.list = widget.NewList(
		func() int { return len(a.listRows) },
		func() fyne.CanvasObject {
			r := NewItemRow()
			a.rows = append(a.rows, r)
			return r
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if i >= len(a.listRows) {
				return
			}
			row, id := a.listRows[i], a.listRows[i].item.ID
			several := len(row.item.Credentials) > 1
			open := func() { a.openListRow(row) }
			var copySecret, toggle func()
			if a.selection == nil && row.credential == nil && several {
				toggle = func() {
					a.expanded[id] = !a.expanded[id]
					a.rebuildRows()
				}
			} else if a.selection == nil {
				c := row.item.Credentials[0]
				if row.credential != nil {
					c = *row.credential
				}
				if a.cases.Safekeeping.CanCopy(c) {
					copySecret = func() {
						field := safekeeping.CopyFieldPassword
						if c.Kind == vault.KindText {
							field = safekeeping.CopyFieldText
						}
						n, err := a.cases.Safekeeping.Copy(a.ctx, c.ID, field)
						if err != nil {
							a.notify("Not copied", message(err))
						} else {
							a.toast.Show(n)
						}
					}
				}
			}
			r := o.(*ItemRow)
			r.Set(row, a.isShown(row), a.expanded[id], open, copySecret, toggle)
			r.SetSelection(a.selection != nil, a.selection[id], open)
		},
	)
	a.list.HideSeparators = true
	a.list.OnSelected = func(i widget.ListItemID) {
		if !a.selecting && i < len(a.listRows) {
			a.openListRow(a.listRows[i])
		}
	}
	a.bar, a.bottom = container.New(column{}), container.New(column{gap: space2})
	a.reload()
	items := container.NewStack(a.list, container.New(column{}, container.New(inset{space3, space3, space3, space3}, a.empty)))
	side := container.New(column{gap: space3, grow: items}, NewInput(a.search, NewIcon(iconSearch, colorInkMuted), nil), a.bar, items, a.bottom)
	if a.mobile {
		a.pane = nil
		a.show(tok.ground, container.New(column{gap: 14, grow: side}, a.topBar(), side))
	} else {
		a.pane = container.NewStack()
		a.clearPage()
		// The pane's scroll reaches into the card's padding by ringRoom, as showPane insets it.
		pane := cardSurface.around(container.New(inset{-ringRoom, -ringRoom, -ringRoom, -ringRoom}, a.pane))
		body := container.New(row{gap: space4, grow: pane, stretch: true}, container.New(sized{width: paneWidth}, side), pane)
		a.show(tok.ground, container.New(column{gap: 14, grow: body}, a.topBar(), body))
	}
	if a.interrupted {
		a.interrupted, a.discarded = false, false
		a.notify("Check your last change", "The vault locked while a change was being saved. Check whether it is there.")
	}
	if a.discarded {
		a.discarded = false
		a.notify("Unsaved changes discarded", "The vault locked before your last change was saved, so that change was discarded.")
	}
}

// clearPage leaves the page or form in the pane; the list stays as it is.
func (a *App) clearPage() {
	a.wipe()
	a.shown, a.shownCredential = nil, nil
	if a.pane != nil {
		a.pane.Objects = []fyne.CanvasObject{container.New(inset{ringRoom, ringRoom, ringRoom, ringRoom}, NewText(TextMuted, "No item selected."))}
		a.pane.Refresh()
	}
}

// reload reads the list again for the search and the folder. A search opens the items it found by a credential,
// and only a change of the search closes them again.
func (a *App) reload() {
	query := strings.TrimSpace(a.search.Text)
	listing, _ := a.cases.Safekeeping.ListItems(a.ctx, query, a.folder)
	if a.folder != nil {
		known := *a.folder == vault.ID{} && len(listing.Folders) > 0
		for _, f := range listing.Folders {
			known = known || f.ID == *a.folder
		}
		if !known {
			a.folder = nil
			listing, _ = a.cases.Safekeeping.ListItems(a.ctx, query, nil)
		}
	}
	if query != a.query {
		clear(a.expanded)
	}
	for _, item := range listing.Rows {
		if _, before := a.findSummary(item.ID); item.Open && (query != a.query || !before) {
			a.expanded[item.ID] = true
		}
	}
	a.query, a.listing = query, listing
	switch {
	case len(listing.Rows) > 0:
		a.empty.SetText("")
	case query != "":
		a.empty.SetText("No matching items here")
	case listing.AllCount > 0:
		a.empty.SetText("No items here")
	default:
		a.empty.SetText("No items yet")
	}
	a.rebuildRows()
}

func (a *App) findSummary(id vault.ID) (vault.ItemSummary, bool) {
	for _, item := range a.listing.Rows {
		if item.ID == id {
			return item, true
		}
	}
	return vault.ItemSummary{}, false
}

func (a *App) openListRow(row itemListRow) {
	if a.selection != nil {
		if a.selection[row.item.ID] {
			delete(a.selection, row.item.ID)
		} else {
			a.selection[row.item.ID] = true
		}
		a.rebuildRows()
		return
	}
	// Until the user agrees to leave, the row of the open form stays the marked one.
	a.highlight(false)
	a.leaveForm(func() {
		if row.credential != nil {
			a.CredentialDetails(row.item.ID, row.credential.ID)
		} else {
			a.Details(row.item.ID)
		}
	})
}

// selectItem marks the row of the page that opens, and opens its item in the list.
func (a *App) selectItem(id vault.ID, credential *vault.ID) {
	a.shown, a.shownCredential = &id, credential
	if a.expanded != nil {
		a.expanded[id] = true
	}
	a.rebuildRows()
	a.highlight(true)
}

// isShown reports whether row is the one of the open page: a credential's own row, or its item's while that is closed.
func (a *App) isShown(row itemListRow) bool {
	if a.shown == nil || row.item.ID != *a.shown {
		return false
	}
	if row.credential != nil {
		return a.shownCredential != nil && row.credential.ID == *a.shownCredential
	}
	return a.shownCredential == nil || len(row.item.Credentials) == 1 || !a.expanded[row.item.ID]
}

func (a *App) rebuildRows() {
	a.listRows = make([]itemListRow, 0, len(a.listing.Rows))
	for _, item := range a.listing.Rows {
		a.listRows = append(a.listRows, itemListRow{item: item})
		if a.selection == nil && len(item.Credentials) > 1 && a.expanded[item.ID] {
			for i := range item.Credentials {
				a.listRows = append(a.listRows, itemListRow{item: item, credential: &item.Credentials[i]})
			}
		}
	}
	if a.list == nil {
		return
	}
	a.highlight(false)
	a.refreshBars()
	a.list.Refresh()
}

// highlight marks the row of the open page, and scrolls to it if asked: the list's own Select always does.
func (a *App) highlight(scroll bool) {
	if a.list == nil {
		return
	}
	at := a.list.GetScrollOffset()
	a.selecting = true
	defer func() { a.selecting = false }()
	a.list.UnselectAll()
	for i, row := range a.listRows {
		if a.isShown(row) {
			a.list.Select(i)
			if scroll {
				a.list.ScrollTo(i)
			} else {
				a.list.ScrollToOffset(at)
			}
			return
		}
	}
}
