package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// itemFields is the part of a form that belongs to the item: title, URL, folder and notes.
type itemFields struct {
	content, urlField *fyne.Container
	title, url, notes *Entry
	urlErr            *Text
	pick              *Button
	folder            vault.FolderChoice
	start             vault.ItemSummary
	startNotes        []byte
}

// newItemFields keeps notes until Wipe, to know whether they were changed.
func (a *App) newItemFields(start vault.ItemSummary, notes []byte) *itemFields {
	f := &itemFields{
		title: NewEntry("Name of the app or site"), url: NewEntry("https:// (optional)"), notes: NewEntry("Optional notes"),
		urlErr: NewText(TextError, "").Wrap(), start: start, startNotes: notes,
	}
	f.notes.MultiLine = true
	f.notes.Wrapping = fyne.TextWrapWord
	f.notes.SetMinRowsVisible(3)
	f.title.SetText(start.Title)
	f.url.SetText(start.URL)
	f.notes.SetText(string(notes))
	choose := func(choice vault.FolderChoice) {
		f.folder = choice
		f.pick.Icon = iconNoFolder
		f.pick.Text = a.folderLabel(choice.ID)
		if choice.Name != "" {
			f.pick.Text = choice.Name
		}
		if f.pick.Text != vault.NoFolder {
			f.pick.Icon = iconFolder
		}
		f.pick.said = "Folder, " + f.pick.Text
		f.pick.Refresh()
	}
	f.pick = NewButton("", ButtonRow, func() {
		a.chooseFolder("Folder", &f.folder, func(_ *Button, choice vault.FolderChoice, _ func(string)) {
			a.closeDialog()
			choose(choice)
		})
	})
	f.pick.Tail = iconDown
	choose(vault.FolderChoice{ID: start.Folder})
	f.urlField = NewField("URL", NewInput(f.url, nil, nil), f.urlErr)
	f.content = container.New(column{gap: space4},
		NewField("Title", NewInput(f.title, nil, nil)),
		f.urlField,
		NewField("Folder", f.pick),
		NewField("Notes", NewInput(f.notes, nil, nil)),
	)
	return f
}

func (f *itemFields) changed() bool {
	return f.folder != vault.FolderChoice{ID: f.start.Folder} || f.title.Text != f.start.Title || f.url.Text != f.start.URL || f.notes.Text != string(f.startNotes)
}

func (f *itemFields) Wipe() {
	clear(f.startNotes)
	f.notes.Wipe()
}

// enable opens the fields, or closes them while a save of what they hold runs.
func (f *itemFields) enable(on bool) {
	setEnabled(on, f.title, f.url, f.notes)
	if on {
		f.pick.Enable()
	} else {
		f.pick.Disable()
	}
}

// input is what the fields hold, or false with the reason under the URL. A stored text that was not touched stays.
func (f *itemFields) input() (vault.ItemInput, bool) {
	url := f.url.Text
	if url != f.start.URL {
		var err error
		url, err = vault.NormalizeURL(url, false)
		if err != nil {
			f.urlErr.SetText(message(err))
			return vault.ItemInput{}, false
		}
	}
	return vault.ItemInput{Title: f.title.Text, URL: url, Folder: f.folder, Notes: []byte(f.notes.Text)}, true
}
