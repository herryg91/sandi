package ui

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/herryg91/sandi/internal/domain/vault"
)

type formMode uint8

const (
	addItemForm formMode = iota
	editItemForm
	addCredentialForm
	editCredentialForm
)

// Form adds an item, or edits one; with several credentials the form has only what belongs to the item.
func (a *App) Form(id *vault.ID) {
	if id == nil {
		var item vault.ItemView
		if a.folder != nil {
			item.Summary.Folder = *a.folder
		}
		a.showItemForm(addItemForm, item, nil)
		return
	}
	view, err := a.cases.Safekeeping.Item(a.ctx, *id)
	if err != nil {
		a.wipe()
		a.showPane(NewText(TextError, message(err)).Wrap())
		return
	}
	if len(view.Summary.Credentials) == 1 {
		credential, err := a.cases.Safekeeping.Credential(a.ctx, view.Summary.Credentials[0].ID)
		clear(view.Notes)
		if err != nil {
			a.wipe()
			a.showPane(NewText(TextError, message(err)).Wrap())
			return
		}
		a.showItemForm(editItemForm, credential.ItemView, &credential)
		return
	}
	a.showItemForm(editItemForm, view, nil)
}

// showCredentialForm adds a credential to item, or edits its credential id.
func (a *App) showCredentialForm(item vault.ItemSummary, id *vault.ID) {
	if id == nil {
		a.showItemForm(addCredentialForm, vault.ItemView{Summary: item}, nil)
		return
	}
	v, err := a.cases.Safekeeping.Credential(a.ctx, *id)
	if err != nil {
		a.notify("Credential unavailable", message(err))
		return
	}
	a.showItemForm(editCredentialForm, v.ItemView, &v)
}

// showItemForm puts together the parts of all five forms; saved is the credential to edit, if any.
func (a *App) showItemForm(mode formMode, item vault.ItemView, saved *vault.CredentialView) {
	a.wipe()
	if mode == addItemForm {
		a.shown, a.shownCredential = nil, nil
		a.rebuildRows()
	}
	itemID := item.Summary.ID
	form := container.New(column{gap: space4})
	heading := [...]string{"Add item", "Edit item", "Add credential", "Edit credential"}[mode]
	if mode == editItemForm && saved != nil {
		heading = "Edit " + item.Summary.Title
	}
	form.Add(NewText(TextHeading, heading).Wrap())
	var fields *itemFields
	if mode < addCredentialForm {
		fields = a.newItemFields(item.Summary, item.Notes)
		a.secrets = append(a.secrets, fields)
		form.Add(fields.content)
	} else {
		clear(item.Notes)
		form.Add(NewText(TextMuted, item.Summary.Title).Wrap())
	}
	errText := NewText(TextError, "").Wrap()
	save := NewButton("Save", ButtonKey, nil)
	cancel := NewButton("Cancel", ButtonDefault, nil)
	saving := false
	var blocks []*credentialBlock
	var page *Page
	validate := func() {
		ready := !saving && (fields == nil || strings.TrimSpace(fields.title.Text) != "")
		for _, b := range blocks {
			ready = ready && b.ready()
		}
		if ready {
			save.Enable()
		} else {
			save.Disable()
		}
	}
	if fields != nil {
		for _, field := range []*Entry{fields.title, fields.url, fields.notes} {
			field.OnChanged = func(string) { a.cases.Access.KeepAlive(); validate() }
			field.onBack = a.goBack
		}
		fields.url.OnChanged = func(string) {
			fields.urlErr.SetText("")
			a.cases.Access.KeepAlive()
			validate()
		}
	}
	blocksArea := container.New(column{gap: space4})
	add := NewButton("Add credential", ButtonRow, nil)
	add.Icon = theme.ContentAddIcon()
	limit := NewText(TextCaption, "").Wrap()
	refreshBlocks := func() {
		for i, b := range blocks {
			b.position = 0
			if len(blocks) > 1 {
				b.position = i + 1
			}
			b.refreshNames()
		}
		if mode != addItemForm {
			return
		}
		if !saving && len(blocks) < vault.MaxCredentials {
			add.Enable()
			limit.SetText("")
		} else if len(blocks) >= vault.MaxCredentials {
			add.Disable()
			limit.SetText("An item can hold at most 20 credentials")
		}
		blocksArea.Refresh()
		validate()
	}
	if mode != editItemForm || saved != nil {
		generator := a.newFormGenerator()
		addBlock := func(v *vault.CredentialView) *credentialBlock {
			b := a.newCredentialBlock(v, generator, validate)
			b.remove.OnTapped = func() {
				if saving || len(blocks) < 2 {
					return
				}
				i := slices.Index(blocks, b)
				remove := func() {
					a.clearReadable()
					b.closed = true
					a.cases.Transfer.CloseSlot(a.fileForm, b.slot)
					b.Wipe()
					blocks = slices.Delete(blocks, i, i+1)
					blocksArea.Remove(b.content)
					refreshBlocks()
					next := blocks[min(i, len(blocks)-1)]
					next.focus()
					next.page.ScrollTo(next.content)
					a.announce(plural(len(blocks), "credential"))
				}
				if b.changed() {
					a.confirmEdit(fmt.Sprintf("Remove credential %d?", i+1), "What you entered for it is not saved yet.", "Remove", remove)
				} else {
					remove()
				}
			}
			b.page = page
			b.section.Hidden = fields == nil
			blocks = append(blocks, b)
			blocksArea.Add(b.content)
			a.secrets = append(a.secrets, b)
			refreshBlocks()
			return b
		}
		addBlock(saved)
		form.Add(blocksArea)
		if mode == addItemForm {
			add.OnTapped = func() {
				if !saving && len(blocks) < vault.MaxCredentials {
					b := addBlock(nil)
					b.page.Follow(b.text)
					b.focus()
					b.page.ScrollTo(b.content)
					a.announce(fmt.Sprintf("Credential %d of %d", len(blocks), len(blocks)))
				}
			}
			form.Add(container.New(column{gap: space1}, add, limit))
		}
	}
	originalOrder := item.Summary.Credentials
	order := slices.Clone(originalOrder)
	if mode == editItemForm && saved == nil {
		reorder := container.New(column{gap: space2})
		var moves [][2]*Button
		var draw func()
		draw = func() {
			reorder.Objects, moves = nil, nil
			for i, cred := range order {
				name := credentialName(item.Summary, cred)
				label := NewText(TextBody, cred.Name).Truncate()
				up := NewIconButton(iconUp, "Move "+name+" up", nil)
				down := NewIconButton(iconDown, "Move "+name+" down", nil)
				move := func(j int) {
					if saving {
						return
					}
					order[i], order[j] = order[j], order[i]
					draw()
					fyne.Do(func() {
						// The same direction again, or the other one at the end of the list.
						ends := moves[j]
						if j > i && !ends[1].Disabled() || ends[0].Disabled() {
							a.focusButton(ends[1])
						} else {
							a.focusButton(ends[0])
						}
						a.announce(fmt.Sprintf("%s, now %d of %d", name, j+1, len(order)))
					})
				}
				if i > 0 {
					up.OnTapped = func() { move(i - 1) }
				} else {
					up.Disable()
				}
				if i+1 < len(order) {
					down.OnTapped = func() { move(i + 1) }
				} else {
					down.Disable()
				}
				moves = append(moves, [2]*Button{up, down})
				icon := NewIcon(styleOf(cred.Kind).icon, theme.ColorNameForeground)
				reorder.Add(container.New(row{gap: space2, grow: label}, icon, label, up, down))
			}
			reorder.Refresh()
		}
		draw()
		form.Add(NewField("Order of credentials", reorder))
	}
	a.formChanged = func() bool {
		if fields != nil && fields.changed() || !slices.Equal(order, originalOrder) {
			return true
		}
		for _, b := range blocks {
			if b.changed() {
				return true
			}
		}
		return false
	}
	exit := func() {
		switch mode {
		case addItemForm:
			a.Main()
		case editCredentialForm:
			a.CredentialDetails(itemID, saved.Credential.ID)
		default:
			a.Details(itemID)
		}
	}
	cancel.OnTapped = func() { a.leaveForm(exit) }
	save.OnTapped = func() {
		if saving || save.Disabled() {
			return
		}
		errText.SetText("")
		var input vault.ItemInput
		if fields != nil {
			var ok bool
			input, ok = fields.input()
			if !ok {
				a.Win.Canvas().Focus(fields.url)
				page.ScrollTo(fields.urlField)
				a.announce(fields.urlErr.String())
				return
			}
		}
		for _, b := range blocks {
			input.Credentials = append(input.Credentials, b.input())
		}
		edit := vault.ItemEdit{Title: input.Title, URL: input.URL, Folder: input.Folder, Notes: input.Notes}
		if mode == editItemForm {
			edit.URLChanged = fields.url.Text != fields.start.URL
			if len(input.Credentials) == 1 {
				edit.Credential = &input.Credentials[0]
			} else {
				edit.Order = make([]vault.ID, 0, len(order))
				for _, c := range order {
					edit.Order = append(edit.Order, c.ID)
				}
			}
		}
		a.clearReadable()
		saving, a.formSaves = true, true
		for _, b := range blocks {
			b.enable(false)
		}
		if fields != nil {
			fields.enable(false)
		}
		add.Disable()
		a.save(save, func() (vault.SaveOutcome, error) {
			defer func() {
				clear(input.Notes)
				for _, c := range input.Credentials {
					clear(c.Password)
					clear(c.Text)
				}
			}()
			switch mode {
			case addCredentialForm:
				return a.cases.Safekeeping.AddCredential(a.ctx, itemID, input.Credentials[0])
			case editCredentialForm:
				return a.cases.Safekeeping.UpdateCredential(a.ctx, saved.Credential.ID, input.Credentials[0])
			case editItemForm:
				return a.cases.Safekeeping.UpdateItem(a.ctx, itemID, edit)
			default:
				return a.cases.Safekeeping.AddItem(a.ctx, input)
			}
		}, func(out vault.SaveOutcome) {
			if a.folder != nil && *a.folder != out.Item.Folder {
				a.folder = &out.Item.Folder
			}
			a.Main()
			if mode >= addCredentialForm && len(out.Item.Credentials) > 1 {
				a.CredentialDetails(out.Item.ID, out.Credential)
			} else {
				a.Details(out.Item.ID)
			}
		}, func(msg string) {
			saving, a.formSaves = false, false
			for _, b := range blocks {
				b.enable(true)
			}
			if fields != nil {
				fields.enable(true)
			}
			refreshBlocks()
			validate()
			errText.SetText(msg)
			if msg != "" {
				page.ScrollTo(errText)
			}
		})
	}
	form.Add(errText)
	page = a.showPane(form, bottomBar(save, cancel))
	for _, b := range blocks {
		b.page = page
		page.Follow(b.text)
	}
	if fields != nil {
		page.Follow(fields.notes)
		a.Win.Canvas().Focus(fields.title)
	} else if len(blocks) > 0 {
		blocks[0].focus()
	}
	validate()
}
