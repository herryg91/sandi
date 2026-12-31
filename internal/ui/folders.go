package ui

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (a *App) folderLabel(id vault.ID) string {
	for _, f := range a.listing.Folders {
		if f.ID == id {
			return f.Name
		}
	}
	return vault.NoFolder
}

// folderRow is one choice in a list of folders with its number of items; id nil is All items.
func (a *App) folderRow(id *vault.ID, tapped func()) *Button {
	name, count, icon := vault.AllItems, a.listing.AllCount, fyne.Resource(iconAll)
	if id != nil {
		name, count, icon = vault.NoFolder, a.listing.UnfiledCount, iconNoFolder
		for _, f := range a.listing.Folders {
			if f.ID == *id {
				name, count, icon = f.Name, f.Count, iconFolder
			}
		}
	}
	b := NewButton(name, ButtonRow, tapped)
	b.Icon, b.Sub, b.said = icon, strconv.Itoa(count), name+", "+plural(count, "item")
	return b
}

// folderMenu chooses what the list shows, and is where folders are made, renamed and deleted.
func (a *App) folderMenu() {
	choices := container.New(column{gap: space1})
	choice := func(id *vault.ID) *Button {
		b := a.folderRow(id, func() {
			a.closeDialog()
			a.folder = id
			a.reload()
		})
		b.Selected = id == nil && a.folder == nil || id != nil && a.folder != nil && *id == *a.folder
		return b
	}
	choices.Add(choice(nil))
	for _, f := range a.listing.Folders {
		open := choice(&f.ID)
		rename := NewIconButton(theme.DocumentCreateIcon(), "Rename "+f.Name, func() { a.editFolder(&f) })
		remove := NewIconButton(theme.DeleteIcon(), "Delete "+f.Name, func() {
			a.closeDialog()
			a.leaveForm(func() {
				a.clearPage()
				a.rebuildRows()
				a.deleteFolder(f, false)
			})
		})
		choices.Add(container.New(row{grow: open}, open, rename, remove))
	}
	if len(a.listing.Folders) > 0 {
		choices.Add(choice(&vault.ID{}))
	}
	add := NewButton("New folder", ButtonRow, func() { a.editFolder(nil) })
	add.Icon = theme.ContentAddIcon()
	a.open(NewModal(a.Win, NewText(TextDialogTitle, "Folders").Wrap(), a.scrollBox(choices), add,
		dialogBar(NewButton("Close", ButtonDefault, a.closeDialog))))
}

// editFolder makes a folder and opens it, or renames one and goes back to the menu. An open form stays: this does not leave it.
func (a *App) editFolder(folder *vault.FolderSummary) {
	heading, submit, name := "New folder", "Create folder", ""
	if folder != nil {
		heading, submit, name = "Rename folder", "Rename", folder.Name
	}
	a.nameFolder(heading, submit, name, func(b *Button, name string, failed func(string)) {
		a.save(b, func() (vault.SaveOutcome, error) {
			if folder == nil {
				return a.cases.Tidy.AddFolder(a.ctx, name)
			}
			return a.cases.Tidy.RenameFolder(a.ctx, folder.ID, name)
		}, func(out vault.SaveOutcome) {
			a.closeDialog()
			if folder == nil {
				a.folder = &out.Folder
			}
			a.reload()
			if folder != nil {
				a.folderMenu()
			}
		}, failed)
	}, a.folderMenu)
}

// nameFolder asks for a name and hands it to use once it is one a folder may have; current is the name it has now.
// Cancel goes back to the dialog before.
func (a *App) nameFolder(heading, submit, current string, use func(b *Button, name string, failed func(string)), back func()) {
	var used []string
	for _, f := range a.listing.Folders {
		if f.Name != current {
			used = append(used, f.Name)
		}
	}
	field, errText := NewEntry("Folder name"), NewText(TextError, "").Wrap()
	field.SetText(current)
	field.CursorColumn = len([]rune(current))
	ok := NewButton(submit, ButtonKey, nil)
	ok.OnTapped = func() {
		name, err := vault.NormalizeFolderName(field.Text, used)
		if err != nil {
			errText.SetText(message(err))
			return
		}
		use(ok, name, errText.SetText)
	}
	field.OnChanged = func(string) { errText.SetText("") }
	a.open(NewModal(a.Win, NewText(TextDialogTitle, heading).Wrap(), NewField("Folder name", NewInput(field, nil, nil), errText),
		dialogBar(ok, NewButton("Cancel", ButtonDefault, back))))
	a.Win.Canvas().Focus(field)
}

// deleteFolder asks what happens to the items: they stay unless the user chooses otherwise. Another choice opens it again.
func (a *App) deleteFolder(f vault.FolderSummary, withItems bool) {
	label, style := "Delete folder", ButtonKey
	content := []fyne.CanvasObject{NewText(TextDialogTitle, "Delete folder “"+f.Name+"”?").Wrap()}
	var chosen *Button
	run := NewButton("", ButtonKey, nil)
	if f.Count == 0 {
		content = append(content, NewText(TextMuted, "It is empty.").Wrap())
	} else {
		items, stay := "the items", "They move to No folder"
		if f.Count == 1 {
			items, stay = "the item", "It moves to No folder"
		}
		choice := func(text, sub string, with bool) *Button {
			b := NewButton(text, ButtonChoice, func() {
				if !run.Disabled() {
					a.deleteFolder(f, with)
				}
			})
			b.Sub, b.Selected = sub, with == withItems
			if b.Selected {
				chosen = b
			}
			return b
		}
		content = append(content, NewText(TextMuted, "It has "+plural(f.Count, "item")+".").Wrap(),
			choice("Keep "+items, stay, false), choice("Delete "+items+" too", "This cannot be undone", true))
		if withItems {
			label, style = label+" and "+plural(f.Count, "item"), ButtonDanger
		}
	}
	run.Text, run.Style = label, style
	errText := NewText(TextError, "").Wrap()
	run.OnTapped = func() {
		a.save(run, func() (vault.SaveOutcome, error) {
			return a.cases.Tidy.DeleteFolder(a.ctx, f.ID, withItems)
		}, func(vault.SaveOutcome) {
			if a.folder != nil && *a.folder == f.ID {
				a.folder = nil
			}
			a.Main()
		}, errText.SetText)
	}
	a.open(NewModal(a.Win, append(content, errText, dialogBar(run, NewButton("Cancel", ButtonDefault, a.folderMenu)))...))
	if chosen != nil {
		a.focusButton(chosen)
	}
}

// chooseFolder asks for a folder, a new one or none, and hands the choice to use with the button that was tapped;
// current, if not nil, is marked as chosen.
func (a *App) chooseFolder(title string, current *vault.FolderChoice, use func(b *Button, choice vault.FolderChoice, failed func(string))) {
	choices, errText := container.New(column{gap: space1}), NewText(TextError, "").Wrap()
	add := func(id vault.ID) {
		var b *Button
		b = a.folderRow(&id, func() { use(b, vault.FolderChoice{ID: id}, errText.SetText) })
		b.Selected = current != nil && current.Name == "" && current.ID == id
		choices.Add(b)
	}
	for _, f := range a.listing.Folders {
		add(f.ID)
	}
	add(vault.ID{})
	other := NewButton("New folder", ButtonRow, func() {
		a.nameFolder("New folder", "Create folder", "", func(b *Button, name string, failed func(string)) {
			use(b, vault.FolderChoice{Name: name}, failed)
		}, func() { a.chooseFolder(title, current, use) })
	})
	other.Icon = theme.ContentAddIcon()
	a.open(NewModal(a.Win, NewText(TextDialogTitle, title).Wrap(), a.scrollBox(choices), other, errText,
		dialogBar(NewButton("Cancel", ButtonDefault, a.closeDialog))))
}
