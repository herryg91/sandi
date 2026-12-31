package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// refreshBars draws what is around the list: the folder and Select over it and Add item under it, or, while
// items are being chosen, their number and what can be done with them.
func (a *App) refreshBars() {
	defer a.bar.Refresh()
	defer a.bottom.Refresh()
	if a.selection == nil {
		choice := fyne.CanvasObject(container.New(sized{width: 1, height: 1}))
		if len(a.listing.Folders) > 0 {
			folder := a.folderRow(a.folder, a.folderMenu)
			folder.Tail = iconDown
			choice = folder
		}
		choose := NewButton("Select", ButtonText, func() {
			a.leaveForm(func() {
				a.clearPage()
				a.selection = make(map[vault.ID]bool)
				a.rebuildRows()
			})
		})
		a.bar.Objects = []fyne.CanvasObject{container.New(row{gap: space2, grow: choice}, choice, choose)}
		a.bottom.Objects = nil
		if n := a.listing.Elsewhere; n > 0 {
			a.bottom.Add(NewButton(fmt.Sprintf("%d more in All items", n), ButtonText, func() {
				a.folder = nil
				a.reload()
			}))
		}
		add := NewButton("Add item", ButtonKey, func() { a.leaveForm(func() { a.Form(nil) }) })
		add.Icon = theme.ContentAddIcon()
		a.bottom.Add(add)
		return
	}
	// What a search or another folder no longer shows is not chosen any more.
	ids := make([]vault.ID, 0, len(a.selection))
	for _, item := range a.listing.Rows {
		if a.selection[item.ID] {
			ids = append(ids, item.ID)
		}
	}
	clear(a.selection)
	for _, id := range ids {
		a.selection[id] = true
	}
	number := NewText(TextStrong, fmt.Sprintf("%d selected", len(ids)))
	all := NewButton("Select all", ButtonText, func() {
		for _, item := range a.listing.Rows {
			a.selection[item.ID] = true
		}
		a.rebuildRows()
	})
	cancel := NewButton("Cancel", ButtonText, func() {
		a.selection = nil
		a.rebuildRows()
	})
	move := NewButton("Move to folder", ButtonKey, func() { a.moveItems(ids) })
	if len(ids) == 0 {
		move.Disable()
	}
	merge := NewButton("Merge", ButtonDefault, func() { a.mergeItems(ids, ids[0]) })
	if len(ids) < 2 {
		merge.Disable()
	}
	a.bar.Objects = []fyne.CanvasObject{container.New(row{gap: space1, grow: number}, number, all, cancel)}
	a.bottom.Objects = []fyne.CanvasObject{container.New(row{gap: space2, grow: move}, move, merge)}
}

// moveItems saves as soon as the folder is chosen.
func (a *App) moveItems(ids []vault.ID) {
	a.chooseFolder("Move "+plural(len(ids), "item"), nil, func(b *Button, choice vault.FolderChoice, failed func(string)) {
		a.save(b, func() (vault.SaveOutcome, error) {
			return a.cases.Tidy.MoveItems(a.ctx, ids, choice)
		}, func(out vault.SaveOutcome) {
			a.folder = &out.Folder
			a.Main()
		}, failed)
	})
}
